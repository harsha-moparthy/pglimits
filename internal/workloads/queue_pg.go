package workloads

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/harsha-moparthy/pglimits/internal/bench"
	"github.com/harsha-moparthy/pglimits/internal/pgstat"
)

type QueueCfg struct {
	Producers     int
	Consumers     int
	ProducerBatch int
	ConsumerBatch int
	PayloadSize   int
	// Mode "twophase": UPDATE-claim (SKIP LOCKED) then DELETE-ack — the
	// realistic worker pattern; generates 2x row versions and the vacuum
	// pressure this study is about. Mode "delete": single-statement
	// DELETE ... SKIP LOCKED RETURNING — the max-throughput pattern.
	Mode string
	// Rate > 0 paces producers at Rate jobs/sec (open loop); 0 = closed loop.
	Rate float64
	Dur  time.Duration
}

func DefaultQueueCfg() QueueCfg {
	return QueueCfg{Producers: 4, Consumers: 8, ProducerBatch: 20, ConsumerBatch: 20, PayloadSize: 200, Mode: "twophase", Dur: 60 * time.Second}
}

const claimTwoPhase = `
UPDATE jobs SET claimed_at = now()
WHERE id IN (
  SELECT id FROM jobs WHERE claimed_at IS NULL
  ORDER BY id LIMIT $1 FOR UPDATE SKIP LOCKED)
RETURNING id, payload`

const claimDelete = `
DELETE FROM jobs
WHERE id IN (
  SELECT id FROM jobs ORDER BY id LIMIT $1 FOR UPDATE SKIP LOCKED)
RETURNING id, payload`

// QueuePGBench drives producers and consumers concurrently and measures
// end-to-end job latency (enqueue timestamp embedded in payload) plus
// consumed-jobs/sec throughput, with pg_stat sampling.
func QueuePGBench(ctx context.Context, env Env, cfg QueueCfg) (*bench.Result, error) {
	pool, err := env.Pool(ctx, int32(cfg.Producers+cfg.Consumers)+2)
	if err != nil {
		return nil, err
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, `TRUNCATE jobs RESTART IDENTITY`); err != nil {
		return nil, err
	}
	// TRUNCATE resets stats-relevant state; start sampling fresh.
	sampler := pgstat.NewSampler(pool)
	sampler.Run(time.Second)

	r := bench.NewRun(cfg.Dur, cfg.Consumers)
	start := r.Start()
	runCtx, cancel := context.WithDeadline(ctx, start.Add(cfg.Dur))
	defer cancel()

	var produced, claims atomic.Int64
	var wg sync.WaitGroup

	// pacer for open-loop producers: one token = one batch
	var tokens chan struct{}
	if cfg.Rate > 0 {
		tokens = make(chan struct{}, cfg.Producers)
		interval := time.Duration(float64(time.Second) / (cfg.Rate / float64(cfg.ProducerBatch)))
		go func() {
			t := time.NewTicker(interval)
			defer t.Stop()
			for {
				select {
				case <-t.C:
					select {
					case tokens <- struct{}{}:
					default: // producers saturated; drop to keep pace honest
					}
				case <-runCtx.Done():
					return
				}
			}
		}()
	}

	for p := 0; p < cfg.Producers; p++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			batch := make([][]byte, cfg.ProducerBatch)
			for runCtx.Err() == nil {
				if tokens != nil {
					select {
					case <-tokens:
					case <-runCtx.Done():
						return
					}
				}
				now := time.Now()
				for i := range batch {
					batch[i] = EncodePayload(cfg.PayloadSize, now)
				}
				_, err := pool.Exec(runCtx,
					`INSERT INTO jobs (payload) SELECT * FROM unnest($1::bytea[])`, batch)
				if err == nil {
					produced.Add(int64(len(batch)))
				}
			}
		}()
	}

	claimSQL := claimTwoPhase
	if cfg.Mode == "delete" {
		claimSQL = claimDelete
	}
	for c := 0; c < cfg.Consumers; c++ {
		wg.Add(1)
		go func(c int) {
			defer wg.Done()
			w := r.Worker(c)
			ids := make([]int64, 0, cfg.ConsumerBatch)
			for runCtx.Err() == nil {
				rows, err := pool.Query(runCtx, claimSQL, cfg.ConsumerBatch)
				if err != nil {
					if runCtx.Err() == nil {
						w.Err()
					}
					continue
				}
				ids = ids[:0]
				now := time.Now()
				sec := r.SecIdx()
				n := 0
				for rows.Next() {
					var id int64
					var payload []byte
					if err := rows.Scan(&id, &payload); err != nil {
						break
					}
					ids = append(ids, id)
					w.Record(sec, now.UnixNano()-PayloadEnqueueNs(payload))
					n++
				}
				rows.Close()
				if n == 0 {
					time.Sleep(time.Millisecond) // idle poll backoff
					continue
				}
				claims.Add(1)
				if cfg.Mode == "twophase" {
					// ack: the second row version per job (the bloat source)
					if _, err := pool.Exec(runCtx, `DELETE FROM jobs WHERE id = ANY($1)`, ids); err != nil && runCtx.Err() == nil {
						w.Err()
					}
				}
			}
		}(c)
	}
	wg.Wait()
	snaps := sampler.Stop()
	var backlog int64
	_ = pool.QueryRow(context.Background(), `SELECT count(*) FROM jobs`).Scan(&backlog)

	return &bench.Result{
		Bench: "queue", System: "postgres",
		Params: map[string]any{
			"producers": cfg.Producers, "consumers": cfg.Consumers,
			"producer_batch": cfg.ProducerBatch, "consumer_batch": cfg.ConsumerBatch,
			"payload_bytes": cfg.PayloadSize, "mode": cfg.Mode,
			"rate_jobs_sec": cfg.Rate, "duration_sec": cfg.Dur.Seconds(),
		},
		StartedAt: time.Now(), Summary: r.Summarize(),
		Extra: map[string]any{
			"produced": produced.Load(), "backlog_at_end": backlog,
			"claim_batches": claims.Load(), "pgstat": snaps,
		},
	}, nil
}
