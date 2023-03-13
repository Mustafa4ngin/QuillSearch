package tokenizer

import (
	"unicode/utf8"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

func buildNGramByteOffsets(runes []rune) []int {
	offsets := make([]int, len(runes)+1)
	bytePos := 0
	for i, r := range runes {
		offsets[i] = bytePos
		bytePos += utf8.RuneLen(r)
	}
	offsets[len(runes)] = bytePos
	return offsets
}

// NGramTokenizer produces character n-grams from the input text.
// MinGram and MaxGram control the range of n-gram sizes generated.
type NGramTokenizer struct {
	MinGram int
	MaxGram int
}

func NewNGramTokenizer(minGram, maxGram int) *NGramTokenizer {
	if minGram < 1 {
		minGram = 1
	}
	if maxGram < minGram {
		maxGram = minGram
	}
	return &NGramTokenizer{MinGram: minGram, MaxGram: maxGram}
}

func (t *NGramTokenizer) Tokenize(text string) []document.Token {
	runes := []rune(text)
	if len(runes) == 0 {
		return nil
	}

	capacity := 0
	for n := t.MinGram; n <= t.MaxGram; n++ {
		if n <= len(runes) {
			capacity += len(runes) - n + 1
		}
	}

	byteOffsets := buildNGramByteOffsets(runes)

	tokens := make([]document.Token, 0, capacity)
	pos := 0

	for n := t.MinGram; n <= t.MaxGram; n++ {
		for i := 0; i <= len(runes)-n; i++ {
			tokens = append(tokens, document.Token{
				Term:      string(runes[i : i+n]),
				Position:  pos,
				StartByte: byteOffsets[i],
				EndByte:   byteOffsets[i+n],
			})
			pos++
		}
	}

	return tokens
}

// EdgeNGramTokenizer produces n-grams that are anchored to the beginning
// of each word. Useful for prefix-based autocomplete scenarios.
type EdgeNGramTokenizer struct {
	MinGram int
	MaxGram int
	Inner   Tokenizer
}

func NewEdgeNGramTokenizer(minGram, maxGram int) *EdgeNGramTokenizer {
	if minGram < 1 {
		minGram = 1
	}
	if maxGram < minGram {
		maxGram = minGram
	}
	return &EdgeNGramTokenizer{
		MinGram: minGram,
		MaxGram: maxGram,
		Inner:   NewStandardTokenizer(),
	}
}

func (t *EdgeNGramTokenizer) Tokenize(text string) []document.Token {
	words := t.Inner.Tokenize(text)
	tokens := make([]document.Token, 0, len(words)*t.MaxGram)
	pos := 0

	for _, word := range words {
		runes := []rune(word.Term)
		maxN := t.MaxGram
		if maxN > len(runes) {
			maxN = len(runes)
		}

		for n := t.MinGram; n <= maxN; n++ {
			gram := string(runes[:n])
			tokens = append(tokens, document.Token{
				Term:      gram,
				Position:  pos,
				StartByte: word.StartByte,
				EndByte:   word.StartByte + len(gram),
			})
			pos++
		}
	}

	return tokens
}