// Package workloads implements the four workloads (queue, full-text search,
// pub/sub, vector search) on Postgres and on the dedicated baseline systems
// (Redis, Elasticsearch, Qdrant), plus the concurrent-interference runner.
package workloads

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Env holds endpoints for all systems under test.
type Env struct {
	PgURL      string
	RedisAddr  string
	ESURL      string
	QdrantURL  string
	ResultsDir string
	DataDir    string
}

func (e Env) Pool(ctx context.Context, maxConns int32) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(e.PgURL)
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = maxConns
	cfg.MinConns = maxConns // pre-warm: benchmarks should not measure dialing
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

// Job payloads carry their enqueue time in the first 8 bytes so consumers
// can measure true end-to-end latency; the rest is filler to a fixed size.
func EncodePayload(size int, now time.Time) []byte {
	if size < 8 {
		size = 8
	}
	b := make([]byte, size)
	binary.BigEndian.PutUint64(b, uint64(now.UnixNano()))
	return b
}

func PayloadEnqueueNs(b []byte) int64 {
	if len(b) < 8 {
		return 0
	}
	return int64(binary.BigEndian.Uint64(b))
}

// String payload variant for Redis/NOTIFY (text protocols): "<ns>|<filler>".
func EncodeTextPayload(size int, now time.Time) string {
	ts := strconv.FormatInt(now.UnixNano(), 10)
	if pad := size - len(ts) - 1; pad > 0 {
		return ts + "|" + strings.Repeat("x", pad)
	}
	return ts + "|"
}

func TextPayloadEnqueueNs(s string) int64 {
	i := strings.IndexByte(s, '|')
	if i < 0 {
		i = len(s)
	}
	ns, _ := strconv.ParseInt(s[:i], 10, 64)
	return ns
}

// --- minimal JSON-over-HTTP client for Elasticsearch and Qdrant ---

var httpClient = &http.Client{
	Transport: &http.Transport{
		MaxIdleConns:        512,
		MaxIdleConnsPerHost: 512,
		IdleConnTimeout:     90 * time.Second,
	},
	Timeout: 60 * time.Second,
}

// DoJSON sends body (marshalled unless []byte/string) and decodes into out.
func DoJSON(ctx context.Context, method, url string, body any, out any) error {
	var rd io.Reader
	ct := "application/json"
	switch b := body.(type) {
	case nil:
	case []byte:
		rd = bytes.NewReader(b)
	case string:
		rd = strings.NewReader(b)
	default:
		buf, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(buf)
	}
	req, err := http.NewRequestWithContext(ctx, method, url, rd)
	if err != nil {
		return err
	}
	if rd != nil {
		req.Header.Set("Content-Type", ct)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s: HTTP %d: %s", method, url, resp.StatusCode, truncate(string(data), 400))
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

// DoNDJSON posts newline-delimited JSON (Elasticsearch _bulk).
func DoNDJSON(ctx context.Context, url string, body []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-ndjson")
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("POST %s: HTTP %d: %s", url, resp.StatusCode, truncate(string(data), 400))
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// VecString renders a vector in pgvector/JSON text form: [0.1,0.2,...]
func VecString(v []float32) string {
	var sb strings.Builder
	sb.Grow(len(v) * 10)
	sb.WriteByte('[')
	for i, x := range v {
		if i > 0 {
			sb.WriteByte(',')
		}
		sb.WriteString(strconv.FormatFloat(float64(x), 'f', -1, 32))
	}
	sb.WriteByte(']')
	return sb.String()
}
