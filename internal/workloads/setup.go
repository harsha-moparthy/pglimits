package workloads

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/harsha-moparthy/pglimits/internal/gen"
	"github.com/jackc/pgx/v5"
)

// Dataset knobs. Fixed seeds: every system indexes byte-identical data.
type SetupCfg struct {
	Docs      int // FTS corpus size
	VocabSize int
	Vecs      int // vector base size
	Dim       int
	Clusters  int
	Queries   int // held-out vector queries with exact ground truth
	Seed      int64
}

func DefaultSetup() SetupCfg {
	return SetupCfg{Docs: 200_000, VocabSize: 50_000, Vecs: 200_000, Dim: 384, Clusters: 64, Queries: 1000, Seed: 42}
}

// Setup provisions schemas and loads identical datasets into Postgres,
// Elasticsearch, and Qdrant, then computes exact vector ground truth.
// only: "all" | "text" | "vectors" (partial reload after generator changes).
func Setup(ctx context.Context, env Env, cfg SetupCfg, only string) error {
	doText := only == "all" || only == "text"
	doVecs := only == "all" || only == "vectors"

	pool, err := env.Pool(ctx, 8)
	if err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	defer pool.Close()

	log := func(f string, a ...any) { fmt.Printf("[setup] "+f+"\n", a...) }

	// --- Postgres schema ---
	log("creating postgres schema")
	ddl := []string{`CREATE EXTENSION IF NOT EXISTS vector`}
	if doText {
		ddl = append(ddl,
			`DROP TABLE IF EXISTS jobs`,
			`CREATE TABLE jobs (
			id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			payload bytea NOT NULL,
			claimed_at timestamptz
		)`,
			`CREATE INDEX jobs_pending ON jobs (id) WHERE claimed_at IS NULL`,
			`DROP TABLE IF EXISTS docs`,
			`CREATE TABLE docs (
			id bigint PRIMARY KEY,
			title text NOT NULL,
			body text NOT NULL,
			tsv tsvector GENERATED ALWAYS AS (to_tsvector('simple', title || ' ' || body)) STORED
		)`)
	}
	if doVecs {
		ddl = append(ddl,
			`DROP TABLE IF EXISTS vecs`,
			fmt.Sprintf(`CREATE TABLE vecs (id int PRIMARY KEY, v vector(%d))`, cfg.Dim))
	}
	for _, s := range ddl {
		if _, err := pool.Exec(ctx, s); err != nil {
			return fmt.Errorf("ddl %q: %w", s[:min(40, len(s))], err)
		}
	}

	// --- FTS corpus: identical docs into Postgres (COPY) and ES (_bulk) ---
	if doText {
		log("generating corpus: %d docs, vocab %d", cfg.Docs, cfg.VocabSize)
		corpus := gen.NewCorpus(cfg.VocabSize, cfg.Seed)
		docs := make([]gen.Doc, cfg.Docs)
		for i := range docs {
			docs[i] = corpus.Next(int64(i))
		}

		log("loading corpus into postgres (COPY)")
		t0 := time.Now()
		_, err = pool.CopyFrom(ctx, pgx.Identifier{"docs"}, []string{"id", "title", "body"},
			pgx.CopyFromSlice(len(docs), func(i int) ([]any, error) {
				return []any{docs[i].ID, docs[i].Title, docs[i].Body}, nil
			}))
		if err != nil {
			return fmt.Errorf("copy docs: %w", err)
		}
		log("copy done in %s; building GIN index", time.Since(t0).Round(time.Second))
		t0 = time.Now()
		if _, err := pool.Exec(ctx, `CREATE INDEX docs_tsv_gin ON docs USING gin (tsv)`); err != nil {
			return fmt.Errorf("gin index: %w", err)
		}
		if _, err := pool.Exec(ctx, `VACUUM ANALYZE docs`); err != nil {
			return err
		}
		log("GIN index in %s", time.Since(t0).Round(time.Second))

		log("loading corpus into elasticsearch (_bulk)")
		if err := esLoad(ctx, env, docs); err != nil {
			return fmt.Errorf("elasticsearch: %w", err)
		}
	}

	if !doVecs {
		log("setup complete (text only)")
		return nil
	}

	// --- vectors: identical points into Postgres (pgvector) and Qdrant ---
	log("generating vectors: %d x %d (%d clusters)", cfg.Vecs, cfg.Dim, cfg.Clusters)
	base, queries := gen.BaseAndQueries(cfg.Vecs, cfg.Queries, cfg.Dim, cfg.Clusters, cfg.Seed+100)

	log("loading vectors into postgres")
	t0 := time.Now()
	const vb = 1000
	for lo := 0; lo < len(base); lo += vb {
		hi := min(lo+vb, len(base))
		ids := make([]int32, 0, hi-lo)
		txt := make([]string, 0, hi-lo)
		for i := lo; i < hi; i++ {
			ids = append(ids, int32(i))
			txt = append(txt, VecString(base[i]))
		}
		_, err := pool.Exec(ctx,
			`INSERT INTO vecs (id, v) SELECT i, t::vector FROM unnest($1::int[], $2::text[]) AS x(i, t)`,
			ids, txt)
		if err != nil {
			return fmt.Errorf("insert vecs @%d: %w", lo, err)
		}
	}
	log("vector load in %s; building HNSW index (m=16, ef_construction=64)", time.Since(t0).Round(time.Second))
	t0 = time.Now()
	if _, err := pool.Exec(ctx,
		`CREATE INDEX vecs_hnsw ON vecs USING hnsw (v vector_l2_ops) WITH (m = 16, ef_construction = 64)`); err != nil {
		return fmt.Errorf("hnsw index: %w", err)
	}
	if _, err := pool.Exec(ctx, `VACUUM ANALYZE vecs`); err != nil {
		return err
	}
	hnswBuild := time.Since(t0)
	log("pgvector HNSW build: %s", hnswBuild.Round(time.Second))

	log("loading vectors into qdrant (m=16, ef_construct=64)")
	if err := qdrantLoad(ctx, env, base); err != nil {
		return fmt.Errorf("qdrant: %w", err)
	}

	// --- exact ground truth for recall measurement ---
	log("computing exact ground truth (%d queries, brute force)", len(queries))
	t0 = time.Now()
	truth := gen.GroundTruth(base, queries, 10)
	log("ground truth in %s", time.Since(t0).Round(time.Second))
	if err := os.MkdirAll(env.DataDir, 0o755); err != nil {
		return err
	}
	gt := map[string]any{"cfg": cfg, "truth": truth, "pg_hnsw_build_sec": hnswBuild.Seconds()}
	b, _ := json.Marshal(gt)
	if err := os.WriteFile(filepath.Join(env.DataDir, "ground_truth.json"), b, 0o644); err != nil {
		return err
	}
	log("setup complete")
	return nil
}

// LoadGroundTruth reads the cached exact neighbors produced by Setup.
func LoadGroundTruth(env Env) (SetupCfg, [][]int, error) {
	b, err := os.ReadFile(filepath.Join(env.DataDir, "ground_truth.json"))
	if err != nil {
		return SetupCfg{}, nil, fmt.Errorf("run `pglimits setup` first: %w", err)
	}
	var gt struct {
		Cfg   SetupCfg `json:"cfg"`
		Truth [][]int  `json:"truth"`
	}
	if err := json.Unmarshal(b, &gt); err != nil {
		return SetupCfg{}, nil, err
	}
	return gt.Cfg, gt.Truth, nil
}
