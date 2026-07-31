package bench

import (
	"context"
	"testing"
	"time"
)

func TestPercentiles(t *testing.T) {
	// 1..1000 ms in ns
	var s []int64
	for i := 1; i <= 1000; i++ {
		s = append(s, int64(i)*1e6)
	}
	l := Percentiles(s)
	if l.P50 < 499 || l.P50 > 502 {
		t.Fatalf("p50 = %v, want ~500", l.P50)
	}
	if l.P99 < 989 || l.P99 > 991 {
		t.Fatalf("p99 = %v, want ~990", l.P99)
	}
	if l.Max != 1000 {
		t.Fatalf("max = %v, want 1000", l.Max)
	}
	if l.Mean < 499 || l.Mean > 502 {
		t.Fatalf("mean = %v, want ~500.5", l.Mean)
	}
}

func TestPercentilesEmpty(t *testing.T) {
	if l := Percentiles(nil); l.Max != 0 || l.P50 != 0 {
		t.Fatalf("empty percentiles should be zero, got %+v", l)
	}
}

func TestClosedLoopCountsOps(t *testing.T) {
	r := NewRun(300*time.Millisecond, 4)
	r.Closed(context.Background(), func(ctx context.Context, w int) (time.Duration, error) {
		time.Sleep(5 * time.Millisecond)
		return 5 * time.Millisecond, nil
	})
	s := r.Summarize()
	if s.Ops < 100 || s.Ops > 400 {
		t.Fatalf("ops = %d, want ~4*60", s.Ops)
	}
	if s.Errors != 0 {
		t.Fatalf("errors = %d", s.Errors)
	}
	if s.LatencyMs.P50 < 4 || s.LatencyMs.P50 > 7 {
		t.Fatalf("p50 = %v, want ~5", s.LatencyMs.P50)
	}
}

func TestOpenLoopPacesRate(t *testing.T) {
	r := NewRun(500*time.Millisecond, 4)
	r.Open(context.Background(), 200, func(ctx context.Context, w int) error { return nil })
	s := r.Summarize()
	// 200/s for 0.5s = ~100 ops; allow scheduler slack
	if s.Ops < 70 || s.Ops > 110 {
		t.Fatalf("ops = %d, want ~100", s.Ops)
	}
}

func TestOpenLoopMeasuresFromScheduleTime(t *testing.T) {
	// One slow worker at a rate it cannot sustain: queueing delay must show
	// up in latency (no coordinated omission).
	r := NewRun(400*time.Millisecond, 1)
	r.Open(context.Background(), 100, func(ctx context.Context, w int) error {
		time.Sleep(50 * time.Millisecond)
		return nil
	})
	s := r.Summarize()
	if s.LatencyMs.Max < 100 {
		t.Fatalf("max latency %.1fms too low: queueing delay not captured", s.LatencyMs.Max)
	}
}
