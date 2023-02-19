package analyzer

import (
	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
	"github.com/Mustafa4ngin/QuillSearch/pkg/tokenizer"
)

// TokenFilter transforms a stream of tokens. Filters can modify, remove,
// or add tokens to the stream.
type TokenFilter interface {
	Filter(tokens []document.Token) []document.Token
}

// Analyzer combines a tokenizer with zero or more token filters to
// produce a complete text analysis pipeline.
type Analyzer struct {
	tokenizer tokenizer.Tokenizer
	filters   []TokenFilter
}

// New creates an Analyzer with the given tokenizer and filters applied
// in order.
func New(tok tokenizer.Tokenizer, filters ...TokenFilter) *Analyzer {
	return &Analyzer{
		tokenizer: tok,
		filters:   filters,
	}
}

// Analyze tokenizes the input text and applies all filters sequentially.
func (a *Analyzer) Analyze(text string) []document.Token {
	tokens := a.tokenizer.Tokenize(text)
	for _, f := range a.filters {
		tokens = f.Filter(tokens)
		if len(tokens) == 0 {
			return tokens
		}
	}
	return tokens
}

// AnalyzeToTerms is a convenience method that returns just the term strings.
func (a *Analyzer) AnalyzeToTerms(text string) []string {
	tokens := a.Analyze(text)
	terms := make([]string, len(tokens))
	for i, t := range tokens {
		terms[i] = t.Term
	}
	return terms
}

// StandardAnalyzer creates a commonly-used analyzer with standard tokenization,
// lowercase filter, and English stop word removal.
func StandardAnalyzer() *Analyzer {
	return New(
		tokenizer.NewStandardTokenizer(),
		NewLowercaseFilter(),
		NewStopWordFilter(EnglishStopWords()),
	)
}

// KeywordAnalyzer creates an analyzer that treats the entire input as a
// single token, with only lowercasing applied.
func KeywordAnalyzer() *Analyzer {
	return New(
		&singleTokenizer{},
		NewLowercaseFilter(),
	)
}

// SimpleAnalyzer uses letter tokenization and lowercasing only.
func SimpleAnalyzer() *Analyzer {
	return New(
		tokenizer.NewLetterTokenizer(),
		NewLowercaseFilter(),
	)
}

// WhitespaceAnalyzer splits on whitespace only, no filtering.
func WhitespaceAnalyzer() *Analyzer {
	return New(tokenizer.NewWhitespaceTokenizer())
}

// singleTokenizer treats the entire input as one token.
type singleTokenizer struct{}

func (s *singleTokenizer) Tokenize(text string) []document.Token {
	if text == "" {
		return nil
	}
	return []document.Token{
		{Term: text, Position: 0, StartByte: 0, EndByte: len(text)},
	}
}