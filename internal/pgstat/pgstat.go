// Package pgstat samples Postgres internals once per second during a run so
// latency artifacts can be attributed to a cause (autovacuum, WAL volume,
// checkpoints, buffer cache misses) instead of guessed at.
package pgstat

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Snap is one instantaneous sample. Counter fields are cumulative; the
// report layer takes deltas.
type Snap struct {
	TSec            float64 `json:"t_sec"`
	WalBytes        int64   `json:"wal_bytes"`
	CheckpointsReq  int64   `json:"checkpoints_req"`
	CheckpointsTime int64   `json:"checkpoints_timed"`
	BuffersCkpt     int64   `json:"buffers_checkpoint"`
	BlksRead        int64   `json:"blks_read"`
	BlksHit         int64   `json:"blks_hit"`
	XactCommit      int64   `json:"xact_commit"`
	JobsDeadTup     int64   `json:"jobs_dead_tup"`
	JobsLiveTup     int64   `json:"jobs_live_tup"`
	JobsAutovac     int64   `json:"jobs_autovacuum_count"`
	AutovacActive   int64   `json:"autovacuum_workers_active"`
}

// Sampler polls at the given interval until Stop.
type Sampler struct {
	pool   *pgxpool.Pool
	stop   chan struct{}
	done   chan struct{}
	start  time.Time
	Snaps  []Snap
	Errors int
}

func NewSampler(pool *pgxpool.Pool) *Sampler {
	return &Sampler{pool: pool, stop: make(chan struct{}), done: make(chan struct{})}
}

const q = `
SELECT
  (SELECT wal_bytes FROM pg_stat_wal),
  (SELECT checkpoints_req FROM pg_stat_bgwriter),
  (SELECT checkpoints_timed FROM pg_stat_bgwriter),
  (SELECT buffers_checkpoint FROM pg_stat_bgwriter),
  (SELECT blks_read FROM pg_stat_database WHERE datname = current_database()),
  (SELECT blks_hit FROM pg_stat_database WHERE datname = current_database()),
  (SELECT xact_commit FROM pg_stat_database WHERE datname = current_database()),
  COALESCE((SELECT n_dead_tup FROM pg_stat_user_tables WHERE relname = 'jobs'), 0),
  COALESCE((SELECT n_live_tup FROM pg_stat_user_tables WHERE relname = 'jobs'), 0),
  COALESCE((SELECT autovacuum_count FROM pg_stat_user_tables WHERE relname = 'jobs'), 0),
  (SELECT count(*) FROM pg_stat_activity WHERE backend_type = 'autovacuum worker')`

func (s *Sampler) sample(ctx context.Context) {
	var sn Snap
	sn.TSec = time.Since(s.start).Seconds()
	err := s.pool.QueryRow(ctx, q).Scan(
		&sn.WalBytes, &sn.CheckpointsReq, &sn.CheckpointsTime, &sn.BuffersCkpt,
		&sn.BlksRead, &sn.BlksHit, &sn.XactCommit,
		&sn.JobsDeadTup, &sn.JobsLiveTup, &sn.JobsAutovac, &sn.AutovacActive)
	if err != nil {
		s.Errors++
		return
	}
	s.Snaps = append(s.Snaps, sn)
}

func (s *Sampler) Run(interval time.Duration) {
	s.start = time.Now()
	go func() {
		defer close(s.done)
		t := time.NewTicker(interval)
		defer t.Stop()
		ctx := context.Background()
		s.sample(ctx)
		for {
			select {
			case <-t.C:
				cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
				s.sample(cctx)
				cancel()
			case <-s.stop:
				s.sample(ctx)
				return
			}
		}
	}()
}

func (s *Sampler) Stop() []Snap {
	close(s.stop)
	<-s.done
	return s.Snaps
}
