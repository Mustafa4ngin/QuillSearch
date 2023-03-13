package scorer

import (
	"math"
	"sort"

	"github.com/Mustafa4ngin/QuillSearch/pkg/index"
)

// TFIDF implements the classic TF-IDF scoring algorithm.
// TF-IDF(t,d) = TF(t,d) * IDF(t)
type TFIDF struct {
	TFScheme  TFScheme
	IDFScheme IDFScheme
}

// TFScheme controls how term frequency is computed.
type TFScheme int

const (
	TFRaw        TFScheme = iota // raw count
	TFLog                        // 1 + log(tf)
	TFBoolean                    // 1 if present, 0 if not
	TFNormalized                 // tf / max_tf
)

// IDFScheme controls how inverse document frequency is computed.
type IDFScheme int

const (
	IDFStandard IDFScheme = iota // log(N/df)
	IDFSmooth                    // log(1 + N/df)
	IDFMax                       // log(1 + max_df/df)
	IDFProb                      // log((N-df)/df)
)

// NewTFIDF creates a TFIDF scorer with logarithmic TF and smooth IDF.
func NewTFIDF() *TFIDF {
	return &TFIDF{TFScheme: TFLog, IDFScheme: IDFSmooth}
}

// NewTFIDFCustom creates a TFIDF scorer with custom schemes.
func NewTFIDFCustom(tf TFScheme, idf IDFScheme) *TFIDF {
	return &TFIDF{TFScheme: tf, IDFScheme: idf}
}

func (s *TFIDF) Name() string { return "TF-IDF" }

// Score computes the TF-IDF score.
func (s *TFIDF) Score(p ScoreParams) float64 {
	tf := s.computeTF(p.TermFreq)
	idf := s.computeIDF(p.DocCount, p.DocFreq)
	return tf * idf * p.Boost
}

func (s *TFIDF) computeTF(rawTF float64) float64 {
	switch s.TFScheme {
	case TFRaw:
		return rawTF
	case TFLog:
		if rawTF <= 0 {
			return 0
		}
		return 1 + math.Log(rawTF)
	case TFBoolean:
		if rawTF > 0 {
			return 1
		}
		return 0
	case TFNormalized:
		return 0.5 + 0.5*rawTF
	default:
		return rawTF
	}
}

func (s *TFIDF) computeIDF(docCount, docFreq float64) float64 {
	if docFreq == 0 {
		return 0
	}
	switch s.IDFScheme {
	case IDFStandard:
		return math.Log(docCount / docFreq)
	case IDFSmooth:
		return math.Log(1 + docCount/docFreq)
	case IDFMax:
		return math.Log(1 + docCount/docFreq)
	case IDFProb:
		if docCount <= docFreq {
			return 0
		}
		return math.Log((docCount - docFreq) / docFreq)
	default:
		return math.Log(docCount / docFreq)
	}
}

// ScoreMultiTerm computes the TF-IDF score for a document across terms.
func (s *TFIDF) ScoreMultiTerm(idx *index.InvertedIndex, docID uint64, field string, terms []string, boost float64) float64 {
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

// RankDocuments scores and ranks documents using TF-IDF.
func (s *TFIDF) RankDocuments(idx *index.InvertedIndex, docIDs []uint64, field string, terms []string, boost float64) []ScoredDoc {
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