// Package gen produces the deterministic synthetic datasets used by every
// system under test, so Postgres, Elasticsearch, and Qdrant all index
// byte-identical data. Everything is seeded; two runs generate the same bits.
package gen

import (
	"math/rand"
	"strings"
)

// Vocabulary builds n pronounceable synthetic words with a fixed seed.
// Words are pure lowercase ASCII so Postgres 'simple' config and the ES
// standard analyzer tokenize them identically (no stemming asymmetry).
func Vocabulary(n int, seed int64) []string {
	rng := rand.New(rand.NewSource(seed))
	onset := []string{"b", "br", "c", "cl", "d", "dr", "f", "fl", "g", "gr", "h", "j", "k", "kr", "l", "m", "n", "p", "pl", "pr", "r", "s", "sk", "sl", "st", "t", "tr", "v", "w", "z"}
	nucleus := []string{"a", "e", "i", "o", "u", "ai", "ea", "io", "ou"}
	coda := []string{"", "n", "r", "s", "t", "l", "x", "nd", "st", "rk"}
	seen := make(map[string]bool, n)
	words := make([]string, 0, n)
	var sb strings.Builder
	for len(words) < n {
		sb.Reset()
		syll := 2 + rng.Intn(2) // 2-3 syllables
		for s := 0; s < syll; s++ {
			sb.WriteString(onset[rng.Intn(len(onset))])
			sb.WriteString(nucleus[rng.Intn(len(nucleus))])
			if s == syll-1 {
				sb.WriteString(coda[rng.Intn(len(coda))])
			}
		}
		w := sb.String()
		if !seen[w] {
			seen[w] = true
			words = append(words, w)
		}
	}
	return words
}

// Doc is one synthetic document.
type Doc struct {
	ID    int64
	Title string
	Body  string
}

// Corpus generates docs with Zipf-distributed word frequencies (like real
// text: few common words, long tail). Deterministic for a given seed.
type Corpus struct {
	Vocab []string
	rng   *rand.Rand
	zipf  *rand.Zipf
}

func NewCorpus(vocabSize int, seed int64) *Corpus {
	rng := rand.New(rand.NewSource(seed))
	return &Corpus{
		Vocab: Vocabulary(vocabSize, seed+1),
		rng:   rng,
		// s=1.1, v=10: top word ~2% of tokens, mid-tail words usable as
		// selective query terms.
		zipf: rand.NewZipf(rng, 1.1, 10, uint64(vocabSize-1)),
	}
}

// Next produces the doc with the given id. Docs are 80-250 words.
func (c *Corpus) Next(id int64) Doc {
	n := 80 + c.rng.Intn(171)
	var sb strings.Builder
	sb.Grow(n * 8)
	for i := 0; i < n; i++ {
		if i > 0 {
			sb.WriteByte(' ')
		}
		sb.WriteString(c.Vocab[c.zipf.Uint64()])
	}
	title := c.Vocab[c.zipf.Uint64()] + " " + c.Vocab[c.zipf.Uint64()] + " " + c.Vocab[c.zipf.Uint64()]
	return Doc{ID: id, Title: title, Body: sb.String()}
}

// QueryGen samples 2-word AND queries from the mid-frequency band of the
// vocabulary (ranks [lo,hi)): selective enough to be realistic, common
// enough to return results.
type QueryGen struct {
	band []string
	rng  *rand.Rand
}

func NewQueryGen(vocab []string, seed int64) *QueryGen {
	lo, hi := len(vocab)/100, len(vocab)/10 // ranks 1%..10%
	if hi <= lo+2 {
		lo, hi = 0, len(vocab)
	}
	return &QueryGen{band: vocab[lo:hi], rng: rand.New(rand.NewSource(seed))}
}

// Next returns two distinct terms.
func (q *QueryGen) Next() (string, string) {
	a := q.band[q.rng.Intn(len(q.band))]
	b := q.band[q.rng.Intn(len(q.band))]
	for b == a {
		b = q.band[q.rng.Intn(len(q.band))]
	}
	return a, b
}
