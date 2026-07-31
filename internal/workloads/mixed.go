package workloads

import (
	"context"
	"fmt"
	"time"

	"github.com/harsha-moparthy/pglimits/internal/bench"
)

// MixedCfg drives the interference experiment: a foreground search workload
// held at a fixed open-loop rate, measured solo and then again while queue
// churn hammers the same Postgres instance.
type MixedCfg struct {
	Target    string  // "fts" | "vector" | "pubsub"
	Rate      float64 // foreground open-loop rate
	Workers   int
	Dur       time.Duration
	Ef        int // vector ef_search
	VocabSize int
	Seed      int64
	Queue     QueueCfg // background churn (closed loop)
}

// Settle clears queue-table debt from earlier experiments, forces a
// checkpoint, and waits for autovacuum to go quiet, so each experiment
// starts from a quiet instance instead of paying for its predecessor.
func Settle(ctx context.Context, env Env) error {
	pool, err := env.Pool(ctx, 2)
	if err != nil {
		return err
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, `TRUNCATE jobs RESTART IDENTITY`); err != nil {
		return err
	}
	if _, err := pool.Exec(ctx, `CHECKPOINT`); err != nil {
		return err
	}
	deadline := time.Now().Add(2 * time.Minute)
	for {
		var n int
		if err := pool.QueryRow(ctx,
			`SELECT count(*) FROM pg_stat_activity WHERE backend_type = 'autovacuum worker'`).Scan(&n); err != nil {
			return err
		}
		if n == 0 {
			time.Sleep(3 * time.Second) // grace so a just-finished worker's effects flush
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("autovacuum still active after 2m")
		}
		time.Sleep(2 * time.Second)
	}
}

// MixedBench runs the solo phase, then the contended phase with queue churn
// started 10s early so autovacuum pressure is already building. Returns
// solo result, contended result, and the background queue result.
// Each measured phase is preceded by a 10s unrecorded warmup at the same
// rate (connection establishment and plan caching otherwise pollute p99).
func MixedBench(ctx context.Context, env Env, cfg MixedCfg) (solo, mixed, queue *bench.Result, err error) {
	runFGDur := func(d time.Duration) (*bench.Result, error) {
		switch cfg.Target {
		case "fts":
			return FTSPGBench(ctx, env, cfg.Workers, d, cfg.Rate, cfg.VocabSize, cfg.Seed)
		case "vector":
			return VectorPGBench(ctx, env, cfg.Workers, d, cfg.Rate, cfg.Ef)
		case "pubsub":
			ps := DefaultPubSubCfg()
			ps.Rate = cfg.Rate
			ps.Dur = d
			return PubSubPGBench(ctx, env, ps)
		default:
			return nil, fmt.Errorf("unknown mixed target %q", cfg.Target)
		}
	}
	runFG := func() (*bench.Result, error) {
		if _, err := runFGDur(10 * time.Second); err != nil { // warmup, discarded
			return nil, err
		}
		return runFGDur(cfg.Dur)
	}

	fmt.Printf("[mixed:%s] settling (truncate jobs, wait for autovacuum)\n", cfg.Target)
	if err := Settle(ctx, env); err != nil {
		return nil, nil, nil, err
	}
	fmt.Printf("[mixed:%s] solo phase (%.0f ops/s for %s)\n", cfg.Target, cfg.Rate, cfg.Dur)
	solo, err = runFG()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("solo phase: %w", err)
	}
	solo.Extra["phase"] = "solo"

	// background churn: lead-in + foreground duration + tail
	qcfg := cfg.Queue
	qcfg.Dur = cfg.Dur + 15*time.Second
	fmt.Printf("[mixed:%s] starting queue churn (%s, %d producers/%d consumers)\n",
		cfg.Target, qcfg.Mode, qcfg.Producers, qcfg.Consumers)
	type qres struct {
		r *bench.Result
		e error
	}
	qc := make(chan qres, 1)
	go func() {
		r, e := QueuePGBench(ctx, env, qcfg)
		qc <- qres{r, e}
	}()
	time.Sleep(10 * time.Second) // let churn and dead-tuple accumulation ramp

	fmt.Printf("[mixed:%s] contended phase\n", cfg.Target)
	mixed, err = runFG()
	if err != nil {
		return nil, nil, nil, fmt.Errorf("contended phase: %w", err)
	}
	mixed.Extra["phase"] = "under_queue_churn"

	q := <-qc
	if q.e != nil {
		return nil, nil, nil, fmt.Errorf("background queue: %w", q.e)
	}
	queue = q.r
	queue.Extra["phase"] = "background_churn_during_" + cfg.Target

	solo.Bench, mixed.Bench = "mixed_"+cfg.Target, "mixed_"+cfg.Target
	queue.Bench = "mixed_" + cfg.Target + "_bgqueue"
	return solo, mixed, queue, nil
}
