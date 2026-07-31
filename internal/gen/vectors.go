package gen

import (
	"container/heap"
	"math/rand"
	"runtime"
	"sort"
	"sync"
)

// BaseAndQueries generates nBase+nQueries deterministic d-dim vectors from
// the same k Gaussian clusters and splits them: queries are held out but
// in-distribution (drawing them with different centers makes graph search
// pathologically hard and unrepresentative).
func BaseAndQueries(nBase, nQueries, d, k int, seed int64) (base, queries [][]float32) {
	all := Vectors(nBase+nQueries, d, k, seed)
	return all[:nBase], all[nBase:]
}

// Vectors generates n deterministic d-dim vectors drawn from k Gaussian
// clusters (realistic ANN difficulty; uniform random would be too easy).
func Vectors(n, d, k int, seed int64) [][]float32 {
	rng := rand.New(rand.NewSource(seed))
	centers := make([][]float32, k)
	for i := range centers {
		c := make([]float32, d)
		for j := range c {
			c[j] = float32(rng.NormFloat64()) * 5
		}
		centers[i] = c
	}
	out := make([][]float32, n)
	for i := range out {
		c := centers[rng.Intn(k)]
		v := make([]float32, d)
		for j := range v {
			v[j] = c[j] + float32(rng.NormFloat64())
		}
		out[i] = v
	}
	return out
}

func L2Sq(a, b []float32) float32 {
	var s float32
	for i := range a {
		d := a[i] - b[i]
		s += d * d
	}
	return s
}

type nb struct {
	id   int
	dist float32
}
type nbHeap []nb // max-heap by dist

func (h nbHeap) Len() int            { return len(h) }
func (h nbHeap) Less(i, j int) bool  { return h[i].dist > h[j].dist }
func (h nbHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *nbHeap) Push(x interface{}) { *h = append(*h, x.(nb)) }
func (h *nbHeap) Pop() interface{}   { old := *h; n := len(old); x := old[n-1]; *h = old[:n-1]; return x }

// GroundTruth computes exact top-k neighbors (L2) for each query by
// parallel brute force. IDs are indexes into base.
func GroundTruth(base, queries [][]float32, k int) [][]int {
	out := make([][]int, len(queries))
	var wg sync.WaitGroup
	nw := runtime.GOMAXPROCS(0)
	ch := make(chan int)
	for w := 0; w < nw; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for qi := range ch {
				q := queries[qi]
				h := make(nbHeap, 0, k+1)
				for id, v := range base {
					d := L2Sq(q, v)
					if len(h) < k {
						heap.Push(&h, nb{id, d})
					} else if d < h[0].dist {
						h[0] = nb{id, d}
						heap.Fix(&h, 0)
					}
				}
				sort.Slice(h, func(i, j int) bool { return h[i].dist < h[j].dist })
				ids := make([]int, len(h))
				for i, e := range h {
					ids[i] = e.id
				}
				out[qi] = ids
			}
		}()
	}
	for qi := range queries {
		ch <- qi
	}
	close(ch)
	wg.Wait()
	return out
}

// Recall computes mean recall@k of got against exact truth.
func Recall(truth, got [][]int, k int) float64 {
	if len(truth) == 0 {
		return 0
	}
	var total float64
	for i := range truth {
		t := truth[i]
		if len(t) > k {
			t = t[:k]
		}
		set := make(map[int]bool, len(t))
		for _, id := range t {
			set[id] = true
		}
		hits := 0
		g := got[i]
		if len(g) > k {
			g = g[:k]
		}
		for _, id := range g {
			if set[id] {
				hits++
			}
		}
		total += float64(hits) / float64(len(t))
	}
	return total / float64(len(truth))
}
