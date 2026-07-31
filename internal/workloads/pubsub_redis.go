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

// PubSubRedisBench mirrors the Postgres LISTEN/NOTIFY bench with Redis
// PUBLISH/SUBSCRIBE: same channel count, rate pacing, and fan-out semantics.
func PubSubRedisBench(ctx context.Context, env Env, cfg PubSubCfg) (*bench.Result, error) {
	rdb := redis.NewClient(&redis.Options{Addr: env.RedisAddr, PoolSize: cfg.Publishers + 4})
	defer rdb.Close()
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	r := bench.NewRun(cfg.Dur, cfg.Subscribers)
	var published, pubErrs atomic.Int64

	// Note: no ps.Receive() confirmation here — under RESP3 (go-redis v9
	// default) subscribe confirmations are consumed internally as push
	// notifications and Receive would block forever. Readiness is verified
	// via PubSubNumSub below.
	subs := make([]*redis.PubSub, cfg.Subscribers)
	for i := range subs {
		ps := rdb.Subscribe(ctx, "bench")
		defer ps.Close()
		subs[i] = ps
	}
	deadline := time.Now().Add(10 * time.Second)
	for {
		n, err := rdb.PubSubNumSub(ctx, "bench").Result()
		if err != nil {
			return nil, err
		}
		if n["bench"] >= int64(cfg.Subscribers) {
			break
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("only %d/%d subscribers registered", n["bench"], cfg.Subscribers)
		}
		time.Sleep(50 * time.Millisecond)
	}

	start := r.Start()
	runCtx, cancel := context.WithDeadline(ctx, start.Add(cfg.Dur))
	defer cancel()
	var wg sync.WaitGroup

	for i, ps := range subs {
		wg.Add(1)
		go func(i int, ch <-chan *redis.Message) {
			defer wg.Done()
			w := r.Worker(i)
			for {
				select {
				case m, ok := <-ch:
					if !ok {
						return
					}
					w.Record(r.SecIdx(), time.Now().UnixNano()-TextPayloadEnqueueNs(m.Payload))
				case <-runCtx.Done():
					return
				}
			}
		}(i, ps.Channel(redis.WithChannelSize(4096)))
	}

	tokens := make(chan struct{}, cfg.Publishers*2)
	go func() {
		t := time.NewTicker(time.Duration(float64(time.Second) / cfg.Rate))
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
	for p := 0; p < cfg.Publishers; p++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-tokens:
				case <-runCtx.Done():
					return
				}
				payload := EncodeTextPayload(cfg.PayloadSize, time.Now())
				if err := rdb.Publish(runCtx, "bench", payload).Err(); err != nil {
					if runCtx.Err() == nil {
						pubErrs.Add(1)
					}
				} else {
					published.Add(1)
				}
			}
		}()
	}
	wg.Wait()

	return &bench.Result{
		Bench: "pubsub", System: "redis",
		Params: map[string]any{
			"publishers": cfg.Publishers, "subscribers": cfg.Subscribers,
			"publish_rate_msgs_sec": cfg.Rate, "payload_bytes": cfg.PayloadSize,
			"duration_sec": cfg.Dur.Seconds(),
		},
		StartedAt: time.Now(), Summary: r.Summarize(),
		Extra: map[string]any{
			"published": published.Load(), "publish_errors": pubErrs.Load(),
			"expected_deliveries": published.Load() * int64(cfg.Subscribers),
		},
	}, nil
}
