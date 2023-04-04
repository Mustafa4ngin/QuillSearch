package scorer

import (
	"fmt"
	"math"
	"strings"

	"github.com/Mustafa4ngin/QuillSearch/pkg/index"
)

// Explanation provides a detailed breakdown of how a score was computed.
// It forms a tree structure where each node describes one component
// of the scoring computation.
type Explanation struct {
	Value       float64
	Description string
	Children    []*Explanation
}

// String returns a human-readable, indented representation of the explanation.
func (e *Explanation) String() string {
	var b strings.Builder
	e.format(&b, 0)
	return b.String()
}

func (e *Explanation) format(b *strings.Builder, depth int) {
	indent := strings.Repeat("  ", depth)
	b.WriteString(fmt.Sprintf("%s%.6f %s\n", indent, e.Value, e.Description))
	for _, child := range e.Children {
		child.format(b, depth+1)
	}
}

// AddChild adds a child explanation node.
func (e *Explanation) AddChild(child *Explanation) {
	e.Children = append(e.Children, child)
}

// NewExplanation creates a new explanation node.
func NewExplanation(value float64, desc string) *Explanation {
	return &Explanation{Value: value, Description: desc}
}

// ExplainBM25 produces a detailed explanation of the BM25 score for a
// document across one or more query terms.
func ExplainBM25(scorer *BM25, idx *index.InvertedIndex, docID uint64, field string, terms []string, boost float64) *Explanation {
	docCount := float64(idx.DocCount())
	avgLen := idx.AvgDocLength(field)
	docLen := float64(idx.DocLength(docID, field))
	totalScore := 0.0

	root := NewExplanation(0, fmt.Sprintf("BM25 score for document (k1=%.2f, b=%.2f)", scorer.K1, scorer.B))

	for _, term := range terms {
		pl := idx.GetPostingList(field, term)
		if pl == nil {
			child := NewExplanation(0, fmt.Sprintf("term=%q: no posting list (score=0)", term))
			root.AddChild(child)
			continue
		}

		posting := pl.Get(docID)
		if posting == nil {
			child := NewExplanation(0, fmt.Sprintf("term=%q: not in document (score=0)", term))
			root.AddChild(child)
			continue
		}

		tf := float64(posting.TermFreq)
		df := float64(pl.DocFreq)

		idf := math.Log(1 + (docCount-df+0.5)/(df+0.5))
		denominator := tf + scorer.K1*(1-scorer.B+scorer.B*(docLen/avgLen))
		var termScore float64
		if denominator > 0 {
			termScore = idf * (tf * (scorer.K1 + 1)) / denominator * boost
		}

		termExpl := NewExplanation(termScore, fmt.Sprintf("term=%q weight in field=%q", term, field))
		termExpl.AddChild(NewExplanation(idf, fmt.Sprintf("IDF: log(1 + (%.0f - %.0f + 0.5)/(%.0f + 0.5))", docCount, df, df)))
		termExpl.AddChild(NewExplanation(tf, fmt.Sprintf("TF: term frequency in document")))
		termExpl.AddChild(NewExplanation(docLen, fmt.Sprintf("field length: %.0f tokens", docLen)))
		termExpl.AddChild(NewExplanation(avgLen, fmt.Sprintf("average field length: %.2f", avgLen)))
		termExpl.AddChild(NewExplanation(boost, "query boost"))

		root.AddChild(termExpl)
		totalScore += termScore
	}

	root.Value = totalScore
	return root
}

// ExplainScore is a convenience function that explains the score for
// the default BM25 scorer.
func ExplainScore(idx *index.InvertedIndex, docID uint64, field string, terms []string) *Explanation {
	return ExplainBM25(NewBM25(), idx, docID, field, terms, 1.0)
}
