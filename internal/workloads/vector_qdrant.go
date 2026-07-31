package workloads

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/harsha-moparthy/pglimits/internal/bench"
	"github.com/harsha-moparthy/pglimits/internal/gen"
)

// qdrantLoad creates the collection with HNSW parameters matched to the
// pgvector index (m=16, ef_construct=64, L2) and upserts identical points.
func qdrantLoad(ctx context.Context, env Env, base [][]float32) error {
	_ = DoJSON(ctx, "DELETE", env.QdrantURL+"/collections/vecs", nil, nil)
	col := map[string]any{
		"vectors":     map[string]any{"size": len(base[0]), "distance": "Euclid"},
		"hnsw_config": map[string]any{"m": 16, "ef_construct": 64},
	}
	if err := DoJSON(ctx, "PUT", env.QdrantURL+"/collections/vecs", col, nil); err != nil {
		return err
	}
	const batch = 1000
	for lo := 0; lo < len(base); lo += batch {
		hi := min(lo+batch, len(base))
		points := make([]map[string]any, 0, hi-lo)
		for i := lo; i < hi; i++ {
			points = append(points, map[string]any{"id": i, "vector": base[i]})
		}
		if err := DoJSON(ctx, "PUT", env.QdrantURL+"/collections/vecs/points?wait=true",
			map[string]any{"points": points}, nil); err != nil {
			return fmt.Errorf("upsert @%d: %w", lo, err)
		}
	}
	// wait for background HNSW indexing to finish so search uses the graph
	deadline := time.Now().Add(15 * time.Minute)
	for {
		var st struct {
			Result struct {
				Status        string `json:"status"`
				IndexedVecs   int64  `json:"indexed_vectors_count"`
				PointsCount   int64  `json:"points_count"`
			} `json:"result"`
		}
		if err := DoJSON(ctx, "GET", env.QdrantURL+"/collections/vecs", nil, &st); err != nil {
			return err
		}
		if st.Result.Status == "green" {
			fmt.Printf("[setup] qdrant indexed %d/%d points\n", st.Result.IndexedVecs, st.Result.PointsCount)
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("qdrant indexing timeout (status %s)", st.Result.Status)
		}
		time.Sleep(2 * time.Second)
	}
}

type qdrantSearchResp struct {
	Result []struct {
		ID int `json:"id"`
	} `json:"result"`
}

func qdrantSearch(ctx context.Context, env Env, q []float32, k, ef int) ([]int, error) {
	body := map[string]any{
		"vector": q, "limit": k,
		"params": map[string]any{"hnsw_ef": ef},
	}
	var out qdrantSearchResp
	if err := DoJSON(ctx, "POST", env.QdrantURL+"/collections/vecs/points/search", body, &out); err != nil {
		return nil, err
	}
	ids := make([]int, len(out.Result))
	for i, r := range out.Result {
		ids[i] = r.ID
	}
	return ids, nil
}

// VectorQdrantBench measures recall@10 on the held-out query set, then runs a
// closed-loop throughput/latency test at the given hnsw_ef.
func VectorQdrantBench(ctx context.Context, env Env, workers int, dur time.Duration, ef int) (*bench.Result, error) {
	cfg, truth, err := LoadGroundTruth(env)
	if err != nil {
		return nil, err
	}
	_, queries := gen.BaseAndQueries(cfg.Vecs, cfg.Queries, cfg.Dim, cfg.Clusters, cfg.Seed+100)

	got := make([][]int, len(queries))
	for i, q := range queries {
		ids, err := qdrantSearch(ctx, env, q, 10, ef)
		if err != nil {
			return nil, fmt.Errorf("recall pass: %w", err)
		}
		got[i] = ids
	}
	recall := gen.Recall(truth, got, 10)

	r := bench.NewRun(dur, workers)
	rngs := make([]*rand.Rand, workers)
	for i := range rngs {
		rngs[i] = rand.New(rand.NewSource(int64(8000 + i)))
	}
	r.Closed(ctx, func(ctx context.Context, w int) (time.Duration, error) {
		q := queries[rngs[w].Intn(len(queries))]
		t0 := time.Now()
		_, err := qdrantSearch(ctx, env, q, 10, ef)
		return time.Since(t0), err
	})
	return &bench.Result{
		Bench: "vector", System: "qdrant",
		Params:    map[string]any{"workers": workers, "duration_sec": dur.Seconds(), "hnsw_ef": ef, "top_k": 10},
		StartedAt: time.Now(), Summary: r.Summarize(),
		Extra: map[string]any{"recall_at_10": recall},
	}, nil
}
