package analyzer

import (
	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// EdgeNGramFilter generates edge n-grams from each token. Edge n-grams
// are substrings starting from the beginning of the token, useful for
// autocomplete/type-ahead functionality.
//
// For example, with minGram=1 and maxGram=4, the token "search" generates:
// "s", "se", "sea", "sear"
type EdgeNGramFilter struct {
	MinGram int
	MaxGram int
	side    edgeSide
}

type edgeSide int

const (
	edgeFront edgeSide = iota
	edgeBack
)

// NewEdgeNGramFilter creates a front-edge n-gram filter with the given
// min and max gram sizes.
func NewEdgeNGramFilter(minGram, maxGram int) *EdgeNGramFilter {
	if minGram < 1 {
		minGram = 1
	}
	if maxGram < minGram {
		maxGram = minGram
	}
	return &EdgeNGramFilter{
		MinGram: minGram,
		MaxGram: maxGram,
		side:    edgeFront,
	}
}

// NewBackEdgeNGramFilter creates a back-edge n-gram filter that generates
// n-grams from the end of each token.
func NewBackEdgeNGramFilter(minGram, maxGram int) *EdgeNGramFilter {
	if minGram < 1 {
		minGram = 1
	}
	if maxGram < minGram {
		maxGram = minGram
	}
	return &EdgeNGramFilter{
		MinGram: minGram,
		MaxGram: maxGram,
		side:    edgeBack,
	}
}

func (f *EdgeNGramFilter) Filter(tokens []document.Token) []document.Token {
	result := make([]document.Token, 0, len(tokens)*f.MaxGram)

	for _, tok := range tokens {
		runes := []rune(tok.Term)
		termLen := len(runes)

		maxG := f.MaxGram
		if maxG > termLen {
			maxG = termLen
		}

		for n := f.MinGram; n <= maxG; n++ {
			var ngram string
			if f.side == edgeFront {
				ngram = string(runes[:n])
			} else {
				ngram = string(runes[termLen-n:])
			}

			result = append(result, document.Token{
				Term:      ngram,
				Position:  tok.Position,
				StartByte: tok.StartByte,
				EndByte:   tok.EndByte,
			})
		}
	}

	return result
}

// EdgeNGrams generates edge n-grams from a string directly.
// Useful for standalone autocomplete without the full filter pipeline.
func EdgeNGrams(s string, minGram, maxGram int) []string {
	runes := []rune(s)
	termLen := len(runes)
	if termLen == 0 {
		return nil
	}

	if minGram < 1 {
		minGram = 1
	}
	if maxGram > termLen {
		maxGram = termLen
	}

	result := make([]string, 0, maxGram-minGram+1)
	for n := minGram; n <= maxGram; n++ {
		result = append(result, string(runes[:n]))
	}
	return result
}
