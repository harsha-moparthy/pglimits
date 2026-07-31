package workloads

import (
	"testing"
	"time"
)

func TestPayloadRoundtrip(t *testing.T) {
	now := time.Now()
	b := EncodePayload(200, now)
	if len(b) != 200 {
		t.Fatalf("len = %d", len(b))
	}
	if PayloadEnqueueNs(b) != now.UnixNano() {
		t.Fatal("binary payload timestamp mismatch")
	}
	s := EncodeTextPayload(64, now)
	if len(s) != 64 {
		t.Fatalf("text len = %d", len(s))
	}
	if TextPayloadEnqueueNs(s) != now.UnixNano() {
		t.Fatal("text payload timestamp mismatch")
	}
}

func TestVecString(t *testing.T) {
	if got := VecString([]float32{1, -2.5, 0.25}); got != "[1,-2.5,0.25]" {
		t.Fatalf("got %q", got)
	}
}
