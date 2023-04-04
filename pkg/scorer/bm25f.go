package scorer

import (
	"math"
	"sort"

	"github.com/Mustafa4ngin/QuillSearch/pkg/index"
)

// BM25F implements BM25F (BM25 for structured documents with fields).
// It extends BM25 to weight fields differently, allowing title fields
// to count more than body fields, for example.
//
// The scoring formula combines field-weighted term frequencies with
// per-field length normalization:
//
//	score(q, d) = Σ_t IDF(t) * (tf_weighted(t,d) * (k1+1)) / (tf_weighted(t,d) + k1)
//
// where tf_weighted = Σ_f boost_f * tf_f / (1 - b_f + b_f * dl_f / avgdl_f)
type BM25F struct {
	K1           float64
	FieldConfigs map[string]FieldConfig
}

// FieldConfig configures how a field contributes to BM25F scoring.
type FieldConfig struct {
	Boost float64 // field-level boost (e.g., 2.0 for title)
	B     float64 // length normalization for this field (0.0 to 1.0)
}

// NewBM25F creates a BM25F scorer with default K1 and empty field configs.
func NewBM25F(k1 float64) *BM25F {
	return &BM25F{
		K1:           k1,
		FieldConfigs: make(map[string]FieldConfig),
	}
}

// AddField adds a field configuration.
func (s *BM25F) AddField(field string, boost, b float64) *BM25F {
	s.FieldConfigs[field] = FieldConfig{Boost: boost, B: b}
	return s
}

func (s *BM25F) Name() string { return "BM25F" }

// Score implements the Scorer interface for a single field. For BM25F,
// use ScoreMultiField for full multi-field scoring.
func (s *BM25F) Score(p ScoreParams) float64 {
	if p.DocCount == 0 || p.DocFreq == 0 {
		return 0
	}

	idf := math.Log(1 + (p.DocCount-p.DocFreq+0.5)/(p.DocFreq+0.5))
	tf := p.TermFreq

	denom := tf + s.K1
	if denom == 0 {
		return 0
	}

	return idf * (tf * (s.K1 + 1)) / denom * p.Boost
}

// ScoreDocument computes the BM25F score for a document across all configured
// fields and query terms.
func (s *BM25F) ScoreDocument(idx *index.InvertedIndex, docID uint64, terms []string) float64 {
	totalScore := 0.0
	docCount := float64(idx.DocCount())

	for _, term := range terms {
		// Compute weighted term frequency across all fields
		tfWeighted := 0.0
		dfTotal := 0

		for field, fc := range s.FieldConfigs {
			pl := idx.GetPostingList(field, term)
			if pl == nil {
				continue
			}
			dfTotal = pl.DocFreq

			posting := pl.Get(docID)
			if posting == nil {
				continue
			}

			tf := float64(posting.TermFreq)
			dl := float64(idx.DocLength(docID, field))
			avgdl := idx.AvgDocLength(field)
			if avgdl == 0 {
				avgdl = 1
			}

			// Field-normalized, boosted TF
			normTF := fc.Boost * tf / (1 - fc.B + fc.B*(dl/avgdl))
			tfWeighted += normTF
		}

		if dfTotal == 0 || tfWeighted == 0 {
			continue
		}

		// IDF
		idf := math.Log(1 + (docCount-float64(dfTotal)+0.5)/(float64(dfTotal)+0.5))

		// Final BM25F score for this term
		termScore := idf * (tfWeighted * (s.K1 + 1)) / (tfWeighted + s.K1)
		totalScore += termScore
	}

	return totalScore
}

// RankDocuments scores and ranks documents using BM25F across all configured fields.
func (s *BM25F) RankDocuments(idx *index.InvertedIndex, docIDs []uint64, field string, terms []string, boost float64) []ScoredDoc {
	results := make([]ScoredDoc, 0, len(docIDs))

	for _, docID := range docIDs {
		var score float64
		if len(s.FieldConfigs) > 0 {
			score = s.ScoreDocument(idx, docID, terms) * boost
		} else {
			// Fall back to single-field scoring
			bm25 := &BM25{K1: s.K1, B: 0.75}
			score = bm25.ScoreMultiTerm(idx, docID, field, terms, boost)
		}
		if score > 0 {
			results = append(results, ScoredDoc{DocID: docID, Score: score})
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	return results
}
