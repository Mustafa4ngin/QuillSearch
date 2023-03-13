package scorer

import (
	"math"
	"sort"

	"github.com/Mustafa4ngin/QuillSearch/pkg/index"
)

// Scorer computes relevance scores for documents given query terms.
type Scorer interface {
	Score(params ScoreParams) float64
	Name() string
	RankDocuments(idx *index.InvertedIndex, docIDs []uint64, field string, terms []string, boost float64) []ScoredDoc
}

// ScoreParams contains the inputs needed for scoring a single
// term-document pair.
type ScoreParams struct {
	TermFreq    float64 // how many times the term appears in the doc
	DocFreq     float64 // how many documents contain the term
	DocCount    float64 // total documents in the index
	FieldLength float64 // number of tokens in this doc's field
	AvgFieldLen float64 // average field length across all docs
	Boost       float64 // query-time boost factor
}

// ScoredDoc holds a document ID with its computed relevance score.
type ScoredDoc struct {
	DocID uint64
	Score float64
}

// BM25 implements the Okapi BM25 ranking function. It is the default
// scoring algorithm, balancing term frequency, inverse document frequency,
// and document length normalization.
type BM25 struct {
	K1 float64 // term frequency saturation parameter (default 1.2)
	B  float64 // length normalization parameter (default 0.75)
}

// NewBM25 creates a BM25 scorer with default parameters.
func NewBM25() *BM25 {
	return &BM25{K1: 1.2, B: 0.75}
}

// NewBM25WithParams creates a BM25 scorer with custom k1 and b.
func NewBM25WithParams(k1, b float64) *BM25 {
	return &BM25{K1: k1, B: b}
}

func (s *BM25) Name() string { return "BM25" }

// Score computes the BM25 score for a term-document pair.
// BM25(q,d) = IDF(q) * (tf * (k1 + 1)) / (tf + k1 * (1 - b + b * dl/avgdl))
func (s *BM25) Score(p ScoreParams) float64 {
	if p.DocCount == 0 || p.DocFreq == 0 {
		return 0
	}

	idf := s.idf(p.DocCount, p.DocFreq)
	tf := p.TermFreq

	denominator := tf + s.K1*(1-s.B+s.B*(p.FieldLength/p.AvgFieldLen))
	if denominator == 0 {
		return 0
	}

	score := idf * (tf * (s.K1 + 1)) / denominator
	return score * p.Boost
}

func (s *BM25) idf(docCount, docFreq float64) float64 {
	return math.Log(1 + (docCount-docFreq+0.5)/(docFreq+0.5))
}

// ScoreMultiTerm computes the BM25 score for a document across multiple
// query terms, summing individual term scores.
func (s *BM25) ScoreMultiTerm(idx *index.InvertedIndex, docID uint64, field string, terms []string, boost float64) float64 {
	totalScore := 0.0
	docCount := float64(idx.DocCount())
	avgLen := idx.AvgDocLength(field)
	docLen := float64(idx.DocLength(docID, field))

	for _, term := range terms {
		pl := idx.GetPostingList(field, term)
		if pl == nil {
			continue
		}

		posting := pl.Get(docID)
		if posting == nil {
			continue
		}

		params := ScoreParams{
			TermFreq:    float64(posting.TermFreq),
			DocFreq:     float64(pl.DocFreq),
			DocCount:    docCount,
			FieldLength: docLen,
			AvgFieldLen: avgLen,
			Boost:       boost,
		}

		totalScore += s.Score(params)
	}

	return totalScore
}

// RankDocuments scores and ranks a set of candidate documents.
func (s *BM25) RankDocuments(idx *index.InvertedIndex, docIDs []uint64, field string, terms []string, boost float64) []ScoredDoc {
	results := make([]ScoredDoc, 0, len(docIDs))

	for _, docID := range docIDs {
		score := s.ScoreMultiTerm(idx, docID, field, terms, boost)
		if score > 0 {
			results = append(results, ScoredDoc{DocID: docID, Score: score})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results
}

// TopN returns only the top N results.
func TopN(docs []ScoredDoc, n int) []ScoredDoc {
	if n >= len(docs) {
		return docs
	}
	return docs[:n]
}