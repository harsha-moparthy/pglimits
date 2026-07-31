package workloads

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/harsha-moparthy/pglimits/internal/bench"
	"github.com/harsha-moparthy/pglimits/internal/pgstat"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PubSubCfg struct {
	Publishers  int
	Subscribers int
	Rate        float64 // published msgs/sec (open loop)
	PayloadSize int
	Dur         time.Duration
}

func DefaultPubSubCfg() PubSubCfg {
	return PubSubCfg{Publishers: 2, Subscribers: 10, Rate: 500, PayloadSize: 64, Dur: 30 * time.Second}
}

// PubSubPGBench: publishers call pg_notify at a paced rate on one channel;
// every subscriber holds a dedicated connection with LISTEN. Latency is
// publish-timestamp to delivery per subscriber (fan-out: each message is
// delivered Subscribers times). NOTIFY payload limit is ~8000 bytes and all
// notifications share one global queue — both limits under test here.
func PubSubPGBench(ctx context.Context, env Env, cfg PubSubCfg) (*bench.Result, error) {
	// stats sampling on a small side pool
	statPool, err := env.Pool(ctx, 2)
	if err != nil {
		return nil, err
	}
	defer statPool.Close()

	r := bench.NewRun(cfg.Dur, cfg.Subscribers)
	var published, pubErrs atomic.Int64

	subs := make([]*pgx.Conn, cfg.Subscribers)
	for i := range subs {
		c, err := pgx.Connect(ctx, env.PgURL)
		if err != nil {
			return nil, err
		}
		defer c.Close(context.Background())
		if _, err := c.Exec(ctx, "LISTEN bench"); err != nil {
			return nil, err
		}
		subs[i] = c
	}
	pubs := make([]*pgxpool.Pool, 1)
	pubPool, err := env.Pool(ctx, int32(cfg.Publishers)+1)
	if err != nil {
		return nil, err
	}
	defer pubPool.Close()
	pubs[0] = pubPool

	sampler := pgstat.NewSampler(statPool)
	sampler.Run(time.Second)

	start := r.Start()
	runCtx, cancel := context.WithDeadline(ctx, start.Add(cfg.Dur))
	defer cancel()
	var wg sync.WaitGroup

	for i, c := range subs {
		wg.Add(1)
		go func(i int, c *pgx.Conn) {
			defer wg.Done()
			w := r.Worker(i)
			for {
				n, err := c.WaitForNotification(runCtx)
				if err != nil {
					return // ctx deadline
				}
				w.Record(r.SecIdx(), time.Now().UnixNano()-TextPayloadEnqueueNs(n.Payload))
			}
		}(i, c)
	}

	// paced publishers sharing a token channel
	tokens := make(chan struct{}, cfg.Publishers*2)
	go func() {
		t := time.NewTicker(time.Duration(float64(time.Second) / cfg.Rate))
		defer t.Stop()
		for {
			select {
			case <-t.C:
				select {
				case tokens <- struct{}{}:
				default: // publishers saturated; keep pace honest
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
				if _, err := pubPool.Exec(runCtx, "SELECT pg_notify('bench', $1)", payload); err != nil {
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
	snaps := sampler.Stop()

	return &bench.Result{
		Bench: "pubsub", System: "postgres",
		Params: map[string]any{
			"publishers": cfg.Publishers, "subscribers": cfg.Subscribers,
			"publish_rate_msgs_sec": cfg.Rate, "payload_bytes": cfg.PayloadSize,
			"duration_sec": cfg.Dur.Seconds(),
		},
		StartedAt: time.Now(), Summary: r.Summarize(),
		Extra: map[string]any{
			"published": published.Load(), "publish_errors": pubErrs.Load(),
			"expected_deliveries": published.Load() * int64(cfg.Subscribers),
			"pgstat":              snaps,
		},
	}, nil
}
