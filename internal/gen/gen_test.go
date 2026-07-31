package gen

import (
	"sort"
	"testing"
)

func TestVocabularyDeterministicAndUnique(t *testing.T) {
	a := Vocabulary(5000, 7)
	b := Vocabulary(5000, 7)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("vocab not deterministic at %d: %s vs %s", i, a[i], b[i])
		}
	}
	seen := map[string]bool{}
	for _, w := range a {
		if seen[w] {
			t.Fatalf("duplicate word %s", w)
		}
		seen[w] = true
	}
}

func TestCorpusDeterministic(t *testing.T) {
	c1 := NewCorpus(1000, 42)
	c2 := NewCorpus(1000, 42)
	for i := int64(0); i < 50; i++ {
		d1, d2 := c1.Next(i), c2.Next(i)
		if d1.Body != d2.Body || d1.Title != d2.Title {
			t.Fatalf("corpus not deterministic at doc %d", i)
		}
	}
}

func TestQueryGenDistinctTerms(t *testing.T) {
	qg := NewQueryGen(Vocabulary(1000, 1), 5)
	for i := 0; i < 1000; i++ {
		a, b := qg.Next()
		if a == b {
			t.Fatal("query terms must be distinct")
		}
	}
}

func TestVectorsDeterministic(t *testing.T) {
	a := Vectors(100, 16, 4, 9)
	b := Vectors(100, 16, 4, 9)
	for i := range a {
		for j := range a[i] {
			if a[i][j] != b[i][j] {
				t.Fatalf("vectors not deterministic at %d,%d", i, j)
			}
		}
	}
}

func TestGroundTruthMatchesNaive(t *testing.T) {
	base := Vectors(500, 8, 4, 3)
	queries := Vectors(20, 8, 4, 4)
	got := GroundTruth(base, queries, 5)
	for qi, q := range queries {
		type pair struct {
			id int
			d  float32
		}
		var all []pair
		for id, v := range base {
			all = append(all, pair{id, L2Sq(q, v)})
		}
		sort.Slice(all, func(i, j int) bool { return all[i].d < all[j].d })
		for k := 0; k < 5; k++ {
			// compare by distance (ties may reorder ids)
			if L2Sq(q, base[got[qi][k]]) != all[k].d {
				t.Fatalf("q%d rank %d: got id %d dist %v, want dist %v",
					qi, k, got[qi][k], L2Sq(q, base[got[qi][k]]), all[k].d)
			}
		}
	}
}

func TestRecall(t *testing.T) {
	truth := [][]int{{1, 2, 3}, {4, 5, 6}}
	got := [][]int{{1, 2, 9}, {4, 5, 6}}
	if r := Recall(truth, got, 3); r < 0.83 || r > 0.84 {
		t.Fatalf("recall = %v, want 5/6", r)
	}
}

func TestZipfSkew(t *testing.T) {
	// sanity: corpus word frequencies should be heavily skewed
	c := NewCorpus(10_000, 11)
	counts := map[string]int{}
	total := 0
	for i := int64(0); i < 200; i++ {
		d := c.Next(i)
		for _, w := range splitWords(d.Body) {
			counts[w]++
			total++
		}
	}
	max := 0
	for _, n := range counts {
		if n > max {
			max = n
		}
	}
	if float64(max)/float64(total) < 0.005 {
		t.Fatalf("top word freq %.4f: distribution not skewed enough", float64(max)/float64(total))
	}
}

func splitWords(s string) []string {
	var out []string
	start := -1
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == ' ' {
			if start >= 0 {
				out = append(out, s[start:i])
				start = -1
			}
		} else if start < 0 {
			start = i
		}
	}
	return out
}
