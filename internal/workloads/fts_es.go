package workloads

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/harsha-moparthy/pglimits/internal/bench"
	"github.com/harsha-moparthy/pglimits/internal/gen"
)

// esLoad creates the index and bulk-loads the corpus. Tuning follows the
// standard static-corpus playbook: 1 shard / 0 replicas, refresh disabled
// during load, then refresh + force-merge to one segment.
func esLoad(ctx context.Context, env Env, docs []gen.Doc) error {
	_ = DoJSON(ctx, "DELETE", env.ESURL+"/docs", nil, nil) // ignore 404
	mapping := map[string]any{
		"settings": map[string]any{
			"number_of_shards":   1,
			"number_of_replicas": 0,
			"refresh_interval":   "-1",
		},
		"mappings": map[string]any{
			"properties": map[string]any{
				// One field mirroring Postgres tsv over (title || ' ' || body).
				"text": map[string]any{"type": "text", "analyzer": "standard"},
			},
		},
	}
	if err := DoJSON(ctx, "PUT", env.ESURL+"/docs", mapping, nil); err != nil {
		return err
	}
	const batch = 2000
	var buf bytes.Buffer
	flush := func() error {
		if buf.Len() == 0 {
			return nil
		}
		var out struct {
			Errors bool `json:"errors"`
		}
		if err := DoNDJSON(ctx, env.ESURL+"/_bulk", buf.Bytes(), &out); err != nil {
			return err
		}
		if out.Errors {
			return fmt.Errorf("bulk load reported item errors")
		}
		buf.Reset()
		return nil
	}
	for i, d := range docs {
		meta, _ := json.Marshal(map[string]any{"index": map[string]any{"_index": "docs", "_id": d.ID}})
		src, _ := json.Marshal(map[string]any{"text": d.Title + " " + d.Body})
		buf.Write(meta)
		buf.WriteByte('\n')
		buf.Write(src)
		buf.WriteByte('\n')
		if (i+1)%batch == 0 {
			if err := flush(); err != nil {
				return err
			}
		}
	}
	if err := flush(); err != nil {
		return err
	}
	if err := DoJSON(ctx, "POST", env.ESURL+"/docs/_refresh", nil, nil); err != nil {
		return err
	}
	if err := DoJSON(ctx, "POST", env.ESURL+"/docs/_forcemerge?max_num_segments=1", nil, nil); err != nil {
		return err
	}
	// settle refresh back to default so the index behaves normally
	return DoJSON(ctx, "PUT", env.ESURL+"/docs/_settings",
		map[string]any{"index": map[string]any{"refresh_interval": "1s"}}, nil)
}

type esSearchResp struct {
	Hits struct {
		Total struct {
			Value int `json:"value"`
		} `json:"total"`
	} `json:"hits"`
}

func esQueryOnce(ctx context.Context, env Env, a, b string) error {
	body := map[string]any{
		"size":    10,
		"_source": false,
		"query": map[string]any{
			"match": map[string]any{
				"text": map[string]any{"query": a + " " + b, "operator": "and"},
			},
		},
	}
	var out esSearchResp
	return DoJSON(ctx, "POST", env.ESURL+"/docs/_search", body, &out)
}

// FTSESBench: closed-loop top-10 ranked AND queries against Elasticsearch,
// same query stream generator as the Postgres bench.
func FTSESBench(ctx context.Context, env Env, workers int, dur time.Duration, vocabSize int, seed int64) (*bench.Result, error) {
	vocab := gen.Vocabulary(vocabSize, seed+1)
	r := bench.NewRun(dur, workers)
	qgs := make([]*gen.QueryGen, workers)
	for i := range qgs {
		qgs[i] = gen.NewQueryGen(vocab, seed+int64(1000+i))
	}
	r.Closed(ctx, func(ctx context.Context, w int) (time.Duration, error) {
		a, b := qgs[w].Next()
		t0 := time.Now()
		err := esQueryOnce(ctx, env, a, b)
		return time.Since(t0), err
	})
	return &bench.Result{
		Bench: "fts", System: "elasticsearch",
		Params:    map[string]any{"workers": workers, "duration_sec": dur.Seconds(), "top_k": 10},
		StartedAt: time.Now(), Summary: r.Summarize(),
	}, nil
}
