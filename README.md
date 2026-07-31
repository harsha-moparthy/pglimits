# pglimits

An evidence-based limits study of "just use Postgres for everything."

A strong current in backend architecture says: skip the queue service, the
search engine, and the vector database — Postgres does queues
(`FOR UPDATE SKIP LOCKED`), full-text search (GIN + `tsvector`), pub/sub
(`LISTEN/NOTIFY`), and vectors (pgvector). The debate is loud and mostly
evidence-free. This repo measures where one tuned Postgres actually holds up,
where it breaks, and why — with dedicated systems (Redis, Elasticsearch,
Qdrant) run under equal tuning effort as the comparison points, and the
interference between workloads instrumented down to root cause
(dead tuples, autovacuum, WAL, buffer cache).

Every number in this README is reproducible: `results/` contains the raw JSON
artifacts (including per-second Postgres internals sampled during each run),
and the whole study reruns with three commands.

## Results at a glance

One tuned Postgres 16 (7 vCPU / 24GB VM, all systems on the same box), 200k-doc
corpus, 200k x 384-dim vectors, measured medians of repeated runs. Full tables
in [RESULTS.md](RESULTS.md), raw artifacts in `results/`.

| workload | Postgres | dedicated system | verdict at this scale |
|---|---|---|---|
| job queue, throughput (closed loop) | **45-47k jobs/s** two-phase claim+ack, 72k delete-mode | Redis 8-11k jobs/s (single-job BLMOVE+LREM pattern) | Postgres wins throughput via batched claims; Redis pattern pays one round trip per job |
| job queue, latency @5k jobs/s | p50 1.00ms / p99 2.46ms | p50 1.29ms / p99 2.35ms | tie — a durable SQL queue costs nothing extra at moderate rates |
| full-text search (2-term AND, ranked top-10) | **22.9k qps** @32 clients, p99 4.6ms | Elasticsearch 15.2k qps, p99 3.4ms | Postgres wins on an in-cache corpus; ES's strengths (aggregations, relevance tooling, horizontal scale) are untested here |
| vector search @ recall 0.95+ | 3.6k qps @ recall **0.949** (ef=128) — cannot reach 0.97 in this sweep | Qdrant 4.7k qps @ recall 0.968, 3.9k @ 0.994 | matched-ef comparisons flatter pgvector; at matched *recall* Qdrant wins clearly |
| pub/sub fan-out (10 subscribers) | saturates ~**11.7k msgs/s** published (117k deliveries/s), p99 2.0ms | Redis ~14.2k msgs/s (142k deliveries/s), p99 1.7ms | far closer than folklore; NOTIFY's real limits are semantic (8KB payloads, no persistence, delivery at commit) |
| search p99 under 40k jobs/s queue churn | usually +1-2ms... until autovacuum lands: one repeat hit **p99 328ms / max 796ms** | n/a (isolation by construction) | interference is episodic, not steady-state — and that is exactly why it escapes short benchmarks |

## Method

### Fairness rules

- **One tuned Postgres, not a strawman.** shared_buffers 4GB, tuned
  autovacuum (10s naptime, 2000 cost limit, 5% scale factor), lz4 WAL
  compression, 8GB max_wal_size, jit off. Config is inline in
  `docker-compose.yml`.
- **Community-best-practice implementations.** Queue: batched
  `FOR UPDATE SKIP LOCKED` claims on a partial index. FTS: stored `tsvector`
  column + GIN, ranked top-10. Pub/sub: one dedicated connection per
  subscriber. Vector: pgvector HNSW (m=16, ef_construction=64).
- **Baselines get the same care.** Redis: pipelined producers, the
  BLMOVE + LREM reliable-queue pattern. Elasticsearch: 1 shard / 0 replicas,
  bulk load with refresh disabled, force-merged to one segment. Qdrant: HNSW
  parameters matched to pgvector exactly (m=16, ef_construct=64, L2).
- **Identical data.** All systems index byte-identical, deterministic
  synthetic datasets (seeded): a 200k-doc Zipf corpus over a 50k vocabulary,
  and 200k Gaussian-clustered 384-dim vectors. Postgres uses the `simple`
  text-search config and ES the `standard` analyzer so tokenization matches
  (no stemming asymmetry).
- **No coordinated omission.** Open-loop (fixed-rate) latencies are measured
  from each operation's *intended* send time, so server stalls show up as
  latency instead of silently thinning the arrival rate.
- **Recall is exact.** Vector recall@10 is computed against brute-force
  ground truth over the full base set, for both pgvector and Qdrant, at each
  ef setting.

### Workloads

| workload | Postgres implementation | dedicated baseline |
|---|---|---|
| job queue | `UPDATE ... SKIP LOCKED` claim + `DELETE` ack (two-phase, the realistic worker pattern) and single-statement `DELETE ... RETURNING` (max-throughput pattern) | Redis 7: pipelined `LPUSH`, `BLMOVE` + `LREM` ack |
| full-text search | GIN over stored tsvector, `ts_rank` top-10, 2-term AND queries from the mid-frequency vocabulary band | Elasticsearch 8.13: `match` + `operator=and`, size 10 |
| pub/sub | `LISTEN`/`NOTIFY`, one conn per subscriber, paced publishers, fan-out x10 | Redis 7 PUBLISH/SUBSCRIBE |
| vector search | pgvector 0.7 HNSW, `<->` top-10, per-conn `ef_search` | Qdrant 1.9, same HNSW graph parameters, REST |

### Interference experiment

Each search workload is held at a fixed open-loop rate for 90s **solo**,
then again **while a two-phase queue churns** on the same instance
(closed-loop, started 10s early so dead tuples are already accumulating).
During every run a sampler polls `pg_stat_wal`, `pg_stat_database`,
`pg_stat_user_tables` (dead tuples on the jobs table), `pg_stat_bgwriter`,
and live autovacuum worker count once per second — so a p99 spike can be
lined up against the exact second autovacuum kicked in or WAL flushed.

## Reproduce

```bash
finch compose up -d        # or: docker compose up -d
go run ./cmd/pglimits setup   # load identical datasets everywhere (~15 min)
./scripts/run_all.sh          # full study (~40 min) -> results/ + RESULTS.md
```

Single benchmarks:

```bash
go run ./cmd/pglimits queue  --system pg --mode twophase --producers 8 --consumers 16
go run ./cmd/pglimits fts    --system es --workers 32
go run ./cmd/pglimits vector --system pg --ef 64 --rate 200
go run ./cmd/pglimits mixed  --target fts --rate 150
go run ./cmd/pglimits report
```

## Findings

### 1. The queue folklore is backwards at moderate scale

`FOR UPDATE SKIP LOCKED` with batched claims sustained **45-47k jobs/s**
(two-phase claim+ack) and **72k jobs/s** (single-statement delete mode) —
while the Redis reliable-queue pattern (BLMOVE + LREM ack, one job per
round trip) managed 8-11k jobs/s. That is a *pattern* asymmetry, not a Redis
weakness: Postgres amortizes 20 jobs per statement, Redis pays a round trip
per job. But it is the pattern people actually deploy. At a matched open-loop
5,000 jobs/s, end-to-end job latency was indistinguishable (p99 2.46ms vs
2.35ms) — with Postgres also giving you transactional enqueue and durability.

The caveat is the flip side: closed-loop churn left 1-2M-row backlogs, and
two-phase mode writes two row versions per job. That debt is invisible in the
queue benchmark itself and lands on *other* workloads (finding 5).

### 2. Postgres wins full-text search at the scale most apps actually have

On a 200k-doc Zipf corpus (fits in shared_buffers), ranked 2-term AND queries:
Postgres GIN hit **22.9k qps** at 32 clients (p50 1.2ms, p99 4.6ms) vs
Elasticsearch's 15.2k qps (p50 2.1ms, p99 3.4ms). ES held slightly tighter
tails at saturation; Postgres delivered ~50% more throughput and lower p50 at
every concurrency level. Neither ranking quality nor ES's real differentiators
(aggregations, faceting, horizontal scale, very large corpora) are measured
here — but for "search my app's rows", the GIN index is not the bottleneck.

### 3. Vector search: compare at matched recall, not matched ef

At the same graph parameters (m=16, ef_construction=64) and the same ef,
pgvector posts higher raw qps (6.4k vs 4.7k at ef=40). That comparison is
misleading: pgvector's recall@10 at those settings is **0.82-0.95** while
Qdrant's is **0.97-0.99** on identical data with exact ground truth. At any
recall target above ~0.95, pgvector could not get there in this sweep at all;
Qdrant delivered 0.994 at 3.9k qps with flat p99. pgvector is a fine default
when 0.9-ish recall is acceptable and the operational win of staying in
Postgres matters; it is not the tool for recall-critical retrieval.

### 4. LISTEN/NOTIFY is much better than its reputation — until you need its missing semantics

With 16 publishers and 10 subscribers, Postgres sustained ~**11.7k published
msgs/s = 117k deliveries/s** at p99 2.0ms; Redis reached ~14.2k/142k at p99
1.7ms. A 20% edge, not an order of magnitude. The real reasons to reach for a
broker are semantic: NOTIFY payloads cap at ~8KB, notifications are dropped
for absent listeners (no persistence/replay), delivery waits for commit, and
every notification funnels through one global queue.

### 5. Interference is episodic — the failure mode short benchmarks cannot see

Search held at a fixed rate while a two-phase queue churned ~40k jobs/s on
the same instance: in most repeats, p99 moved from ~3ms to ~5ms. Nothing
alarming. Then one repeat hit **p99 328ms, max 796ms** — and the per-second
`pg_stat` samples show exactly why: the spike seconds coincide with an
autovacuum cycle completing on the jobs table (dead tuples 376k -> 80k at the
spike second) while WAL ran at 1.0-1.5GB/min (run peak 1.64). The same
episode cut the background
queue's own throughput from ~40k to ~17k jobs/s.

That is the honest shape of "one Postgres for everything": steady-state
interference at these rates is small, but vacuum debt from queue churn
converts into occasional few-hundred-ms tail events for *every* co-located
workload. If your latency SLO is measured in p999s, this is the line item
that eventually forces the split — not average throughput.

## Decision guide

Evidence-based, for a single-node Postgres of roughly this size (numbers
scale with hardware, the *shapes* transfer):

| situation | recommendation |
|---|---|
| < ~20k jobs/s, jobs need transactional integrity | Postgres SKIP LOCKED queue, batched claims, delete-mode acks; tuned autovacuum is non-negotiable |
| > ~50k jobs/s sustained, or queue co-located with p99-sensitive reads | dedicated queue — not for throughput, for isolating vacuum/WAL debt |
| app search over 10^5-10^6 rows, standard ranked matching | Postgres GIN; ES buys tail latency at saturation, aggregations, and scale-out, not raw qps |
| vector search, recall <= ~0.95 acceptable | pgvector HNSW, one system, transactional upserts |
| recall-critical retrieval (>= 0.97) | dedicated vector DB; pgvector could not reach it in this sweep |
| pub/sub between app instances, fire-and-forget, small payloads | LISTEN/NOTIFY comfortably to ~10k msgs/s; know the 8KB / no-replay / commit-latency caveats |
| pub/sub needing persistence, replay, or large payloads | broker — for semantics, not speed |
| mixed workloads + strict tail SLOs | budget for episodic autovacuum-driven tail events (hundreds of ms), or isolate the churn-heavy workload first |

## Limitations

- Single-node study on one machine (Apple M-series, 7 vCPU / 24GB container
  VM); absolute numbers will differ on server hardware, but all systems share
  the same VM and disk, so *relative* comparisons and failure modes transfer.
- Synthetic datasets: Zipf text and Gaussian-clustered vectors are realistic
  in distribution shape but not real language/embeddings; rankers are not
  compared on relevance quality, only on cost.
- Redis runs without AOF (the common comparison config): it is not
  durability-equivalent to Postgres. The queue comparison is
  "fast path vs fast path", not "durable vs durable".
- Elasticsearch BM25 and Postgres `ts_rank` do different ranking work;
  both return ranked top-10 over the same matching semantics.
- Pub/sub delivery latencies are one-way timestamps on the same host clock.
