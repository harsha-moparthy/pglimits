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

<!-- RESULTS_SUMMARY -->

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

<!-- FINDINGS -->

## Decision guide

<!-- DECISION_GUIDE -->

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
