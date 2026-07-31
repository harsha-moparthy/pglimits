// Package report renders results/*.json into Markdown tables grouped by
// benchmark, so the study's numbers are regenerable from raw artifacts.
package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/harsha-moparthy/pglimits/internal/bench"
)

func Write(dir, out string) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return fmt.Errorf("no results in %s", dir)
	}
	var results []bench.Result
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var r bench.Result
		if err := json.Unmarshal(b, &r); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		results = append(results, r)
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Bench != results[j].Bench {
			return results[i].Bench < results[j].Bench
		}
		if results[i].System != results[j].System {
			return results[i].System < results[j].System
		}
		return results[i].StartedAt.Before(results[j].StartedAt)
	})

	var sb strings.Builder
	sb.WriteString("# pglimits results\n\nGenerated from `" + dir + "/*.json`.\n")
	cur := ""
	for _, r := range results {
		if r.Bench != cur {
			cur = r.Bench
			sb.WriteString("\n## " + cur + "\n\n")
			sb.WriteString("| system | params | ops | ops/s | p50 ms | p90 ms | p99 ms | p99.9 ms | max ms | errs | extra |\n")
			sb.WriteString("|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---|\n")
		}
		s := r.Summary
		sb.WriteString(fmt.Sprintf("| %s | %s | %d | %.0f | %.2f | %.2f | %.2f | %.2f | %.1f | %d | %s |\n",
			r.System, paramStr(r.Params), s.Ops, s.Throughput,
			s.LatencyMs.P50, s.LatencyMs.P90, s.LatencyMs.P99, s.LatencyMs.P999, s.LatencyMs.Max,
			s.Errors, extraStr(r.Extra)))
	}
	return os.WriteFile(out, []byte(sb.String()), 0o644)
}

func paramStr(m map[string]any) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		if k == "duration_sec" || k == "top_k" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%v", k, m[k]))
	}
	return strings.Join(parts, " ")
}

func extraStr(m map[string]any) string {
	if m == nil {
		return ""
	}
	var parts []string
	for _, k := range []string{"phase", "recall_at_10", "produced", "backlog_at_end", "published", "expected_deliveries"} {
		if v, ok := m[k]; ok {
			if f, isf := v.(float64); isf && k == "recall_at_10" {
				parts = append(parts, fmt.Sprintf("%s=%.3f", k, f))
			} else {
				parts = append(parts, fmt.Sprintf("%s=%v", k, v))
			}
		}
	}
	return strings.Join(parts, " ")
}
