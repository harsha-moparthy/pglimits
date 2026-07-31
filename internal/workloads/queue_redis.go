package workloads

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/harsha-moparthy/pglimits/internal/bench"
)

// QueueRedisBench mirrors the Postgres queue bench with the standard Redis
// reliable-queue pattern: pipelined LPUSH producers; consumers BLMOVE into a
// per-worker processing list and LREM to ack. AOF is off (the usual config
// people benchmark) — durability asymmetry vs Postgres is documented.
func QueueRedisBench(ctx context.Context, env Env, cfg QueueCfg) (*bench.Result, error) {
	rdb := redis.NewClient(&redis.Options{Addr: env.RedisAddr, PoolSize: cfg.Producers + cfg.Consumers + 4})
	defer rdb.Close()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	keys := []string{"q"}
	for c := 0; c < cfg.Consumers; c++ {
		keys = append(keys, fmt.Sprintf("proc:%d", c))
	}
	if err := rdb.Del(ctx, keys...).Err(); err != nil {
		return nil, err
	}

	r := bench.NewRun(cfg.Dur, cfg.Consumers)
	start := r.Start()
	runCtx, cancel := context.WithDeadline(ctx, start.Add(cfg.Dur))
	defer cancel()

	var produced atomic.Int64
	var wg sync.WaitGroup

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
					default:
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
			vals := make([]any, cfg.ProducerBatch)
			for runCtx.Err() == nil {
				if tokens != nil {
					select {
					case <-tokens:
					case <-runCtx.Done():
						return
					}
				}
				now := time.Now()
				for i := range vals {
					vals[i] = EncodeTextPayload(cfg.PayloadSize, now)
				}
				if err := rdb.LPush(runCtx, "q", vals...).Err(); err == nil {
					produced.Add(int64(len(vals)))
				}
			}
		}()
	}

	for c := 0; c < cfg.Consumers; c++ {
		wg.Add(1)
		go func(c int) {
			defer wg.Done()
			w := r.Worker(c)
			proc := fmt.Sprintf("proc:%d", c)
			for runCtx.Err() == nil {
				val, err := rdb.BLMove(runCtx, "q", proc, "RIGHT", "LEFT", 250*time.Millisecond).Result()
				if err != nil {
					if err != redis.Nil && runCtx.Err() == nil {
						w.Err()
					}
					continue
				}
				w.Record(r.SecIdx(), time.Now().UnixNano()-TextPayloadEnqueueNs(val))
				if err := rdb.LRem(runCtx, proc, 1, val).Err(); err != nil && runCtx.Err() == nil {
					w.Err()
				}
			}
		}(c)
	}
	wg.Wait()
	backlog, _ := rdb.LLen(context.Background(), "q").Result()

	return &bench.Result{
		Bench: "queue", System: "redis",
		Params: map[string]any{
			"producers": cfg.Producers, "consumers": cfg.Consumers,
			"producer_batch": cfg.ProducerBatch, "payload_bytes": cfg.PayloadSize,
			"rate_jobs_sec": cfg.Rate, "duration_sec": cfg.Dur.Seconds(),
			"pattern": "BLMOVE+LREM ack",
		},
		StartedAt: time.Now(), Summary: r.Summarize(),
		Extra: map[string]any{"produced": produced.Load(), "backlog_at_end": backlog},
	}, nil
}
