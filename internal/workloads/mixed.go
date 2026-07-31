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

// MixedBench runs the solo phase, then the contended phase with queue churn
// started 10s early so autovacuum pressure is already building. Returns
// solo result, contended result, and the background queue result.
func MixedBench(ctx context.Context, env Env, cfg MixedCfg) (solo, mixed, queue *bench.Result, err error) {
	runFG := func() (*bench.Result, error) {
		switch cfg.Target {
		case "fts":
			return FTSPGBench(ctx, env, cfg.Workers, cfg.Dur, cfg.Rate, cfg.VocabSize, cfg.Seed)
		case "vector":
			return VectorPGBench(ctx, env, cfg.Workers, cfg.Dur, cfg.Rate, cfg.Ef)
		case "pubsub":
			ps := DefaultPubSubCfg()
			ps.Rate = cfg.Rate
			ps.Dur = cfg.Dur
			return PubSubPGBench(ctx, env, ps)
		default:
			return nil, fmt.Errorf("unknown mixed target %q", cfg.Target)
		}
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
