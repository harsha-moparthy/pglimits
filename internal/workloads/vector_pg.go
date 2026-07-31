package workloads

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/harsha-moparthy/pglimits/internal/bench"
	"github.com/harsha-moparthy/pglimits/internal/gen"
	"github.com/harsha-moparthy/pglimits/internal/pgstat"
)

func pgVecSearch(ctx context.Context, pool *pgxpool.Pool, q string, k int) ([]int, error) {
	rows, err := pool.Query(ctx, `SELECT id FROM vecs ORDER BY v <-> $1::vector LIMIT `+fmt.Sprint(k), q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// VectorPGBench measures recall@10 at the given ef_search, then a
// closed-loop throughput/latency run. ef_search is set per connection.
// rate > 0 runs open-loop at that QPS; 0 = closed loop.
func VectorPGBench(ctx context.Context, env Env, workers int, dur time.Duration, rate float64, ef int) (*bench.Result, error) {
	cfg, truth, err := LoadGroundTruth(env)
	if err != nil {
		return nil, err
	}
	pcfg, err := pgxpool.ParseConfig(env.PgURL)
	if err != nil {
		return nil, err
	}
	pcfg.MaxConns = int32(workers) + 2
	pcfg.MinConns = pcfg.MaxConns
	pcfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		_, err := c.Exec(ctx, fmt.Sprintf("SET hnsw.ef_search = %d", ef))
		return err
	}
	pool, err := pgxpool.NewWithConfig(ctx, pcfg)
	if err != nil {
		return nil, err
	}
	defer pool.Close()

	_, queries := gen.BaseAndQueries(cfg.Vecs, cfg.Queries, cfg.Dim, cfg.Clusters, cfg.Seed+100)
	qstr := make([]string, len(queries))
	for i, q := range queries {
		qstr[i] = VecString(q)
	}

	got := make([][]int, len(queries))
	for i := range queries {
		ids, err := pgVecSearch(ctx, pool, qstr[i], 10)
		if err != nil {
			return nil, fmt.Errorf("recall pass: %w", err)
		}
		got[i] = ids
	}
	recall := gen.Recall(truth, got, 10)

	sampler := pgstat.NewSampler(pool)
	sampler.Run(time.Second)
	r := bench.NewRun(dur, workers)
	rngs := make([]*rand.Rand, workers)
	for i := range rngs {
		rngs[i] = rand.New(rand.NewSource(int64(7000 + i)))
	}
	if rate > 0 {
		var mu sync.Mutex
		r.Open(ctx, rate, func(ctx context.Context, w int) error {
			mu.Lock()
			q := qstr[rngs[0].Intn(len(qstr))]
			mu.Unlock()
			_, err := pgVecSearch(ctx, pool, q, 10)
			return err
		})
	} else {
		r.Closed(ctx, func(ctx context.Context, w int) (time.Duration, error) {
			q := qstr[rngs[w].Intn(len(qstr))]
			t0 := time.Now()
			_, err := pgVecSearch(ctx, pool, q, 10)
			return time.Since(t0), err
		})
	}
	snaps := sampler.Stop()
	return &bench.Result{
		Bench: "vector", System: "postgres",
		Params:    map[string]any{"workers": workers, "duration_sec": dur.Seconds(), "rate_qps": rate, "ef_search": ef, "top_k": 10},
		StartedAt: time.Now(), Summary: r.Summarize(),
		Extra: map[string]any{"recall_at_10": recall, "pgstat": snaps},
	}, nil
}
