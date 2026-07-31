// pglimits — an evidence-based limits study of "just use Postgres for
// everything": queue, full-text search, pub/sub, and vector search on one
// tuned Postgres vs dedicated systems (Redis, Elasticsearch, Qdrant).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/harsha-moparthy/pglimits/internal/bench"
	"github.com/harsha-moparthy/pglimits/internal/report"
	"github.com/harsha-moparthy/pglimits/internal/workloads"
)

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getEnv() workloads.Env {
	return workloads.Env{
		PgURL:      envOr("PG_URL", "postgres://bench:bench@localhost:5432/bench"),
		RedisAddr:  envOr("REDIS_ADDR", "localhost:6379"),
		ESURL:      envOr("ES_URL", "http://localhost:9201"),
		QdrantURL:  envOr("QDRANT_URL", "http://localhost:6333"),
		ResultsDir: envOr("RESULTS_DIR", "results"),
		DataDir:    envOr("DATA_DIR", "data"),
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: pglimits <command> [flags]

commands:
  setup    provision schemas and load identical datasets into all systems
  queue    job-queue bench        (--system pg|redis)
  fts      full-text search bench (--system pg|es)
  pubsub   pub/sub fan-out bench  (--system pg|redis)
  vector   vector search bench    (--system pg|qdrant)
  mixed    interference: search under queue churn (--target fts|vector|pubsub)
  settle   truncate jobs, checkpoint, wait for autovacuum to go quiet
  report   render results/*.json into a Markdown report`)
	os.Exit(2)
}

func save(res *bench.Result, dir string) {
	if res.Extra == nil {
		res.Extra = map[string]any{}
	}
	res.Extra["host_load1_at_save"] = bench.HostLoad1()
	path, err := res.Save(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "save:", err)
		os.Exit(1)
	}
	s := res.Summary
	fmt.Printf("%s/%s: %d ops (%.0f/s), p50 %.2fms p99 %.2fms max %.1fms, %d errs -> %s\n",
		res.Bench, res.System, s.Ops, s.Throughput, s.LatencyMs.P50, s.LatencyMs.P99, s.LatencyMs.Max, s.Errors, path)
}

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	ctx := context.Background()
	env := getEnv()
	cmd, args := os.Args[1], os.Args[2:]

	switch cmd {
	case "setup":
		fs := flag.NewFlagSet("setup", flag.ExitOnError)
		cfg := workloads.DefaultSetup()
		fs.IntVar(&cfg.Docs, "docs", cfg.Docs, "FTS corpus size")
		fs.IntVar(&cfg.VocabSize, "vocab", cfg.VocabSize, "vocabulary size")
		fs.IntVar(&cfg.Vecs, "vecs", cfg.Vecs, "vector base size")
		fs.IntVar(&cfg.Dim, "dim", cfg.Dim, "vector dimensions")
		fs.IntVar(&cfg.Queries, "queries", cfg.Queries, "held-out vector queries")
		only := fs.String("only", "all", "all|text|vectors")
		fs.Parse(args)
		if err := workloads.Setup(ctx, env, cfg, *only); err != nil {
			fmt.Fprintln(os.Stderr, "setup:", err)
			os.Exit(1)
		}

	case "queue":
		fs := flag.NewFlagSet("queue", flag.ExitOnError)
		cfg := workloads.DefaultQueueCfg()
		system := fs.String("system", "pg", "pg|redis")
		fs.IntVar(&cfg.Producers, "producers", cfg.Producers, "")
		fs.IntVar(&cfg.Consumers, "consumers", cfg.Consumers, "")
		fs.IntVar(&cfg.ProducerBatch, "pbatch", cfg.ProducerBatch, "producer batch size")
		fs.IntVar(&cfg.ConsumerBatch, "cbatch", cfg.ConsumerBatch, "consumer claim batch size")
		fs.IntVar(&cfg.PayloadSize, "payload", cfg.PayloadSize, "payload bytes")
		fs.StringVar(&cfg.Mode, "mode", cfg.Mode, "twophase|delete (pg only)")
		fs.Float64Var(&cfg.Rate, "rate", 0, "producer jobs/sec (0 = closed loop)")
		dur := fs.Duration("dur", cfg.Dur, "")
		fs.Parse(args)
		cfg.Dur = *dur
		var res *bench.Result
		var err error
		if *system == "redis" {
			res, err = workloads.QueueRedisBench(ctx, env, cfg)
		} else {
			res, err = workloads.QueuePGBench(ctx, env, cfg)
		}
		fail(err)
		save(res, env.ResultsDir)

	case "fts":
		fs := flag.NewFlagSet("fts", flag.ExitOnError)
		system := fs.String("system", "pg", "pg|es")
		workers := fs.Int("workers", 16, "")
		rate := fs.Float64("rate", 0, "QPS (0 = closed loop)")
		dur := fs.Duration("dur", 30*time.Second, "")
		vocab := fs.Int("vocab", 50_000, "must match setup")
		fs.Parse(args)
		var res *bench.Result
		var err error
		if *system == "es" {
			res, err = workloads.FTSESBench(ctx, env, *workers, *dur, *vocab, 42)
		} else {
			res, err = workloads.FTSPGBench(ctx, env, *workers, *dur, *rate, *vocab, 42)
		}
		fail(err)
		save(res, env.ResultsDir)

	case "pubsub":
		fs := flag.NewFlagSet("pubsub", flag.ExitOnError)
		cfg := workloads.DefaultPubSubCfg()
		system := fs.String("system", "pg", "pg|redis")
		fs.IntVar(&cfg.Publishers, "pubs", cfg.Publishers, "")
		fs.IntVar(&cfg.Subscribers, "subs", cfg.Subscribers, "")
		fs.Float64Var(&cfg.Rate, "rate", cfg.Rate, "published msgs/sec")
		fs.IntVar(&cfg.PayloadSize, "payload", cfg.PayloadSize, "")
		dur := fs.Duration("dur", cfg.Dur, "")
		fs.Parse(args)
		cfg.Dur = *dur
		var res *bench.Result
		var err error
		if *system == "redis" {
			res, err = workloads.PubSubRedisBench(ctx, env, cfg)
		} else {
			res, err = workloads.PubSubPGBench(ctx, env, cfg)
		}
		fail(err)
		save(res, env.ResultsDir)

	case "vector":
		fs := flag.NewFlagSet("vector", flag.ExitOnError)
		system := fs.String("system", "pg", "pg|qdrant")
		workers := fs.Int("workers", 16, "")
		rate := fs.Float64("rate", 0, "QPS, pg only (0 = closed loop)")
		ef := fs.Int("ef", 64, "ef_search / hnsw_ef")
		dur := fs.Duration("dur", 30*time.Second, "")
		fs.Parse(args)
		var res *bench.Result
		var err error
		if *system == "qdrant" {
			res, err = workloads.VectorQdrantBench(ctx, env, *workers, *dur, *ef)
		} else {
			res, err = workloads.VectorPGBench(ctx, env, *workers, *dur, *rate, *ef)
		}
		fail(err)
		save(res, env.ResultsDir)

	case "mixed":
		fs := flag.NewFlagSet("mixed", flag.ExitOnError)
		cfg := workloads.MixedCfg{Queue: workloads.DefaultQueueCfg(), VocabSize: 50_000, Seed: 42}
		fs.StringVar(&cfg.Target, "target", "fts", "fts|vector|pubsub")
		fs.Float64Var(&cfg.Rate, "rate", 100, "foreground rate (ops/sec)")
		fs.IntVar(&cfg.Workers, "workers", 16, "")
		fs.IntVar(&cfg.Ef, "ef", 64, "")
		dur := fs.Duration("dur", 90*time.Second, "")
		fs.IntVar(&cfg.Queue.Producers, "qproducers", cfg.Queue.Producers, "")
		fs.IntVar(&cfg.Queue.Consumers, "qconsumers", cfg.Queue.Consumers, "")
		fs.StringVar(&cfg.Queue.Mode, "qmode", cfg.Queue.Mode, "")
		fs.Parse(args)
		cfg.Dur = *dur
		solo, mixed, queue, err := workloads.MixedBench(ctx, env, cfg)
		fail(err)
		save(solo, env.ResultsDir)
		save(mixed, env.ResultsDir)
		save(queue, env.ResultsDir)

	case "settle":
		fail(workloads.Settle(ctx, env))
		fmt.Println("settled: jobs truncated, checkpoint done, autovacuum quiet")

	case "report":
		fs := flag.NewFlagSet("report", flag.ExitOnError)
		dir := fs.String("dir", env.ResultsDir, "")
		out := fs.String("out", "RESULTS.md", "")
		fs.Parse(args)
		fail(report.Write(*dir, *out))
		fmt.Println("wrote", *out)

	default:
		usage()
	}
}

func fail(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
