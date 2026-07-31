// Package bench is the measurement core: open/closed-loop runners,
// per-second throughput, and latency percentiles.
//
// Open-loop latency is measured from the *intended* schedule time of each
// operation, not the moment a worker got around to sending it. This avoids
// coordinated omission: if the system stalls, queued operations correctly
// accumulate latency instead of silently thinning the arrival rate.
package bench

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// W is a per-worker recorder. No locks on the hot path; merged at the end.
type W struct {
	lat  []int64 // latency in ns
	sec  []int32 // second index of completion, parallel to lat
	errs int64
}

func (w *W) Record(sec int32, ns int64) {
	w.lat = append(w.lat, ns)
	w.sec = append(w.sec, sec)
}

func (w *W) Err() { w.errs++ }

// Run coordinates a timed benchmark across workers.
type Run struct {
	start   time.Time
	dur     time.Duration
	workers []*W
	done    atomic.Int64 // completed ops (approximate live counter)
}

func NewRun(dur time.Duration, workers int) *Run {
	r := &Run{dur: dur, workers: make([]*W, workers)}
	for i := range r.workers {
		r.workers[i] = &W{lat: make([]int64, 0, 1<<16), sec: make([]int32, 0, 1<<16)}
	}
	return r
}

func (r *Run) Worker(i int) *W       { return r.workers[i] }
func (r *Run) Start() time.Time      { r.start = time.Now(); return r.start }
func (r *Run) SecIdx() int32         { return int32(time.Since(r.start) / time.Second) }
func (r *Run) Deadline() time.Time   { return r.start.Add(r.dur) }

// Closed runs fn concurrently in a closed loop (each worker issues the next
// op as soon as the previous completes) until the duration elapses.
// fn returns the measured latency and an error.
func (r *Run) Closed(ctx context.Context, fn func(ctx context.Context, worker int) (time.Duration, error)) {
	ctx, cancel := context.WithDeadline(ctx, r.Start().Add(r.dur))
	defer cancel()
	var wg sync.WaitGroup
	for i := range r.workers {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			w := r.workers[i]
			for ctx.Err() == nil {
				d, err := fn(ctx, i)
				if ctx.Err() != nil {
					return // don't count ops cut off by the deadline
				}
				if err != nil {
					w.Err()
					continue
				}
				w.Record(r.SecIdx(), d.Nanoseconds())
				r.done.Add(1)
			}
		}(i)
	}
	wg.Wait()
}

// Open runs fn at a fixed target rate (ops/sec) spread across workers.
// Latency for each op is measured from its intended schedule time.
// fn must perform one operation; the runner supplies the schedule time.
func (r *Run) Open(ctx context.Context, rate float64, fn func(ctx context.Context, worker int) error) {
	ctx, cancel := context.WithDeadline(ctx, r.Start().Add(r.dur))
	defer cancel()
	type token struct{ at time.Time }
	ch := make(chan token, 4*len(r.workers))
	// pacer
	go func() {
		defer close(ch)
		interval := time.Duration(float64(time.Second) / rate)
		next := r.start
		for {
			next = next.Add(interval)
			if next.After(r.Deadline()) {
				return
			}
			now := time.Now()
			if d := next.Sub(now); d > 0 {
				select {
				case <-time.After(d):
				case <-ctx.Done():
					return
				}
			}
			select {
			case ch <- token{at: next}:
			case <-ctx.Done():
				return
			}
		}
	}()
	var wg sync.WaitGroup
	for i := range r.workers {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			w := r.workers[i]
			for t := range ch {
				err := fn(ctx, i)
				if ctx.Err() != nil {
					return
				}
				if err != nil {
					w.Err()
					continue
				}
				w.Record(r.SecIdx(), time.Since(t.at).Nanoseconds())
				r.done.Add(1)
			}
		}(i)
	}
	wg.Wait()
}

// Summary aggregates a finished Run.
type Summary struct {
	Ops         int64     `json:"ops"`
	Errors      int64     `json:"errors"`
	DurationSec float64   `json:"duration_sec"`
	Throughput  float64   `json:"throughput_ops_sec"`
	LatencyMs   Latency   `json:"latency_ms"`
	PerSecOps   []int64   `json:"per_sec_ops"`
	PerSecP99Ms []float64 `json:"per_sec_p99_ms"`
}

type Latency struct {
	Mean float64 `json:"mean"`
	P50  float64 `json:"p50"`
	P90  float64 `json:"p90"`
	P99  float64 `json:"p99"`
	P999 float64 `json:"p999"`
	Max  float64 `json:"max"`
}

func (r *Run) Summarize() Summary {
	nsec := int(r.dur/time.Second) + 1
	perSec := make([]int64, nsec)
	bySec := make([][]int64, nsec)
	var all []int64
	var errs int64
	var sum float64
	for _, w := range r.workers {
		errs += w.errs
		for j, ns := range w.lat {
			all = append(all, ns)
			sum += float64(ns)
			s := int(w.sec[j])
			if s >= 0 && s < nsec {
				perSec[s]++
				bySec[s] = append(bySec[s], ns)
			}
		}
	}
	sort.Slice(all, func(i, j int) bool { return all[i] < all[j] })
	perSecP99 := make([]float64, nsec)
	for s, v := range bySec {
		if len(v) > 0 {
			sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
			perSecP99[s] = ms(pct(v, 0.99))
		}
	}
	sm := Summary{
		Ops: int64(len(all)), Errors: errs,
		DurationSec: r.dur.Seconds(),
		PerSecOps:   perSec, PerSecP99Ms: perSecP99,
	}
	if len(all) > 0 {
		sm.Throughput = float64(len(all)) / r.dur.Seconds()
		sm.LatencyMs = Latency{
			Mean: ms(int64(sum / float64(len(all)))),
			P50:  ms(pct(all, 0.50)), P90: ms(pct(all, 0.90)),
			P99: ms(pct(all, 0.99)), P999: ms(pct(all, 0.999)),
			Max: ms(all[len(all)-1]),
		}
	}
	return sm
}

// Percentiles computes latency percentiles for an external sample set (ns).
func Percentiles(all []int64) Latency {
	if len(all) == 0 {
		return Latency{}
	}
	s := append([]int64(nil), all...)
	sort.Slice(s, func(i, j int) bool { return s[i] < s[j] })
	var sum float64
	for _, v := range s {
		sum += float64(v)
	}
	return Latency{
		Mean: ms(int64(sum / float64(len(s)))),
		P50:  ms(pct(s, 0.50)), P90: ms(pct(s, 0.90)),
		P99: ms(pct(s, 0.99)), P999: ms(pct(s, 0.999)),
		Max: ms(s[len(s)-1]),
	}
}

func pct(sorted []int64, q float64) int64 {
	if len(sorted) == 0 {
		return 0
	}
	i := int(q * float64(len(sorted)-1))
	return sorted[i]
}

func ms(ns int64) float64 { return float64(ns) / 1e6 }

// Result is the persisted output of one benchmark run.
type Result struct {
	Bench     string         `json:"bench"`
	System    string         `json:"system"`
	Params    map[string]any `json:"params"`
	StartedAt time.Time      `json:"started_at"`
	Summary   Summary        `json:"summary"`
	Extra     map[string]any `json:"extra,omitempty"`
}

// Save writes the result as JSON under dir with a stable, sortable name.
func (res *Result) Save(dir string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	name := fmt.Sprintf("%s_%s_%s.json", res.Bench, res.System, res.StartedAt.Format("20060102T150405"))
	path := filepath.Join(dir, name)
	b, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		return "", err
	}
	return path, os.WriteFile(path, b, 0o644)
}
