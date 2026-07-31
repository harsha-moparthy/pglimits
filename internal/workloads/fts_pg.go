package workloads

import (
	"context"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/harsha-moparthy/pglimits/internal/bench"
	"github.com/harsha-moparthy/pglimits/internal/gen"
	"github.com/harsha-moparthy/pglimits/internal/pgstat"
)

// Top-10 ranked AND query. ts_rank must visit every matching row's tsvector
// (heap access), which is exactly the cost profile the study measures.
const ftsQuery = `
SELECT id
FROM docs, to_tsquery('simple', $1) q
WHERE tsv @@ q
ORDER BY ts_rank(tsv, q) DESC
LIMIT 10`

func pgFTSOnce(ctx context.Context, pool *pgxpool.Pool, tsq string) error {
	rows, err := pool.Query(ctx, ftsQuery, tsq)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return err
		}
	}
	return rows.Err()
}

// FTSPGBench: closed-loop ranked search against Postgres with per-second
// pg_stat sampling attached to the result.
// rate > 0 runs open-loop at that QPS (latency from intended send time);
// rate == 0 runs closed-loop for the throughput envelope.
func FTSPGBench(ctx context.Context, env Env, workers int, dur time.Duration, rate float64, vocabSize int, seed int64) (*bench.Result, error) {
	pool, err := env.Pool(ctx, int32(workers)+2)
	if err != nil {
		return nil, err
	}
	defer pool.Close()
	vocab := gen.Vocabulary(vocabSize, seed+1)
	qgs := make([]*gen.QueryGen, workers)
	for i := range qgs {
		qgs[i] = gen.NewQueryGen(vocab, seed+int64(1000+i))
	}
	sampler := pgstat.NewSampler(pool)
	sampler.Run(time.Second)
	r := bench.NewRun(dur, workers)
	if rate > 0 {
		var mu sync.Mutex
		r.Open(ctx, rate, func(ctx context.Context, w int) error {
			mu.Lock()
			a, b := qgs[0].Next()
			mu.Unlock()
			return pgFTSOnce(ctx, pool, a+" & "+b)
		})
	} else {
		r.Closed(ctx, func(ctx context.Context, w int) (time.Duration, error) {
			a, b := qgs[w].Next()
			t0 := time.Now()
			err := pgFTSOnce(ctx, pool, a+" & "+b)
			return time.Since(t0), err
		})
	}
	snaps := sampler.Stop()
	return &bench.Result{
		Bench: "fts", System: "postgres",
		Params:    map[string]any{"workers": workers, "duration_sec": dur.Seconds(), "rate_qps": rate, "top_k": 10},
		StartedAt: time.Now(), Summary: r.Summarize(),
		Extra: map[string]any{"pgstat": snaps},
	}, nil
}
