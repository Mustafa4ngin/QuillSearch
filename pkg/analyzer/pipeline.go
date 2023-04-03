package analyzer

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
	"github.com/Mustafa4ngin/QuillSearch/pkg/tokenizer"
)

// AnalyzerType identifies a built-in analyzer configuration.
type AnalyzerType string

const (
	TypeStandard   AnalyzerType = "standard"
	TypeSimple     AnalyzerType = "simple"
	TypeWhitespace AnalyzerType = "whitespace"
	TypeKeyword    AnalyzerType = "keyword"
	TypeStemming   AnalyzerType = "stemming"
	TypeNGram      AnalyzerType = "ngram"
)

// Registry manages named analyzers so different fields can use different
// analysis strategies. It is safe for concurrent use.
type Registry struct {
	mu        sync.RWMutex
	analyzers map[string]*Analyzer
}

// NewRegistry creates an empty analyzer registry.
func NewRegistry() *Registry {
	r := &Registry{
		analyzers: make(map[string]*Analyzer),
	}
	r.RegisterDefaults()
	return r
}

// RegisterDefaults adds the built-in analyzer types to the registry.
func (r *Registry) RegisterDefaults() {
	r.Register("standard", StandardAnalyzer())
	r.Register("simple", SimpleAnalyzer())
	r.Register("whitespace", WhitespaceAnalyzer())
	r.Register("keyword", KeywordAnalyzer())
	r.Register("stemming", NewStemmingAnalyzer())
	r.Register("ngram", NewNGramAnalyzer(2, 4))
}

// Register adds or replaces an analyzer under the given name.
func (r *Registry) Register(name string, a *Analyzer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.analyzers[name] = a
}

// Get returns the analyzer registered under the given name, or an error.
func (r *Registry) Get(name string) (*Analyzer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.analyzers[name]
	if !ok {
		return nil, fmt.Errorf("analyzer %q not found", name)
	}
	return a, nil
}

// MustGet returns the analyzer or panics if not found.
func (r *Registry) MustGet(name string) *Analyzer {
	a, err := r.Get(name)
	if err != nil {
		panic(err)
	}
	return a
}

// Names returns all registered analyzer names.
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.analyzers))
	for name := range r.analyzers {
		names = append(names, name)
	}
	return names
}

// NewStemmingAnalyzer creates an analyzer with stemming support.
func NewStemmingAnalyzer() *Analyzer {
	return New(
		tokenizer.NewStandardTokenizer(),
		NewLowercaseFilter(),
		NewStopWordFilter(EnglishStopWords()),
		NewStemFilter(),
	)
}

// NewNGramAnalyzer creates an analyzer that produces character n-grams.
func NewNGramAnalyzer(minGram, maxGram int) *Analyzer {
	return New(
		tokenizer.NewNGramTokenizer(minGram, maxGram),
		NewLowercaseFilter(),
	)
}

// AnalyzerBuilder provides a fluent API for constructing custom analyzers.
type AnalyzerBuilder struct {
	tok     tokenizer.Tokenizer
	filters []TokenFilter
}

// Build creates a new AnalyzerBuilder.
func Build() *AnalyzerBuilder {
	return &AnalyzerBuilder{
		tok: tokenizer.NewStandardTokenizer(),
	}
}

// WithTokenizer sets the tokenizer.
func (b *AnalyzerBuilder) WithTokenizer(tok tokenizer.Tokenizer) *AnalyzerBuilder {
	b.tok = tok
	return b
}

// AddFilter adds a token filter to the pipeline.
func (b *AnalyzerBuilder) AddFilter(f TokenFilter) *AnalyzerBuilder {
	b.filters = append(b.filters, f)
	return b
}

// WithLowercase adds a lowercase filter.
func (b *AnalyzerBuilder) WithLowercase() *AnalyzerBuilder {
	return b.AddFilter(NewLowercaseFilter())
}

// WithStopWords adds a stop word filter with the given words.
func (b *AnalyzerBuilder) WithStopWords(words []string) *AnalyzerBuilder {
	return b.AddFilter(NewStopWordFilter(words))
}

// WithStemming adds a Porter stemming filter.
func (b *AnalyzerBuilder) WithStemming() *AnalyzerBuilder {
	return b.AddFilter(NewStemFilter())
}

// WithLengthFilter adds a length filter.
func (b *AnalyzerBuilder) WithLengthFilter(min, max int) *AnalyzerBuilder {
	return b.AddFilter(NewLengthFilter(min, max))
}

// Done builds and returns the configured Analyzer.
func (b *AnalyzerBuilder) Done() *Analyzer {
	return New(b.tok, b.filters...)
}

// BuildFromJSON constructs an Analyzer from a JSON configuration string.
// Supported JSON format:
//
//	{
//	  "tokenizer": "standard",
//	  "filters": ["lowercase", "stopwords", "stemming"]
//	}
//
// Supported tokenizers: "standard", "whitespace", "letter", "keyword"
// Supported filters: "lowercase", "stopwords", "stemming", "trim",
// "unique", "ascii_folding", "htmlstrip"
func BuildFromJSON(jsonData []byte) (*Analyzer, error) {
	var config analyzerConfig
	if err := json.Unmarshal(jsonData, &config); err != nil {
		return nil, fmt.Errorf("invalid analyzer JSON: %w", err)
	}

	builder := Build()

	// Set tokenizer
	switch config.Tokenizer {
	case "standard", "":
		builder.WithTokenizer(tokenizer.NewStandardTokenizer())
	case "whitespace":
		builder.WithTokenizer(tokenizer.NewWhitespaceTokenizer())
	case "letter":
		builder.WithTokenizer(tokenizer.NewLetterTokenizer())
	case "keyword":
		builder.WithTokenizer(&singleTokenizer{})
	default:
		return nil, fmt.Errorf("unknown tokenizer: %q", config.Tokenizer)
	}

	// Add filters in order
	for _, filterName := range config.Filters {
		f, err := resolveFilter(filterName)
		if err != nil {
			return nil, err
		}
		builder.AddFilter(f)
	}

	return builder.Done(), nil
}

type analyzerConfig struct {
	Tokenizer string   `json:"tokenizer"`
	Filters   []string `json:"filters"`
}

func resolveFilter(name string) (TokenFilter, error) {
	switch name {
	case "lowercase":
		return NewLowercaseFilter(), nil
	case "stopwords":
		return NewStopWordFilter(EnglishStopWords()), nil
	case "stemming":
		return NewStemFilter(), nil
	case "trim":
		return NewTrimFilter(), nil
	case "unique":
		return NewUniqueFilter(), nil
	case "ascii_folding":
		return NewASCIIFoldingFilter(), nil
	case "htmlstrip":
		return NewHTMLStripFilter(), nil
	default:
		return nil, fmt.Errorf("unknown filter: %q", name)
	}
}

// FieldAnalyzers maps field names to their analyzer instances.
// This is used by the indexer and query engine to apply per-field analysis.
type FieldAnalyzers struct {
	mu            sync.RWMutex
	mapping       map[string]*Analyzer
	defaultAnalyzer *Analyzer
}

// NewFieldAnalyzers creates a new FieldAnalyzers with a default analyzer.
func NewFieldAnalyzers(defaultAnalyzer *Analyzer) *FieldAnalyzers {
	return &FieldAnalyzers{
		mapping:         make(map[string]*Analyzer),
		defaultAnalyzer: defaultAnalyzer,
	}
}

// SetFieldAnalyzer sets the analyzer for a specific field.
func (fa *FieldAnalyzers) SetFieldAnalyzer(field string, a *Analyzer) {
	fa.mu.Lock()
	defer fa.mu.Unlock()
	fa.mapping[field] = a
}

// AnalyzeField analyzes text using the field-specific analyzer, falling
// back to the default analyzer.
func (fa *FieldAnalyzers) AnalyzeField(field, text string) []document.Token {
	fa.mu.RLock()
	a, ok := fa.mapping[field]
	fa.mu.RUnlock()
	if ok {
		return a.Analyze(text)
	}
	return fa.defaultAnalyzer.Analyze(text)
}

// GetAnalyzer returns the analyzer for a field or the default.
func (fa *FieldAnalyzers) GetAnalyzer(field string) *Analyzer {
	fa.mu.RLock()
	defer fa.mu.RUnlock()
	if a, ok := fa.mapping[field]; ok {
		return a
	}
	return fa.defaultAnalyzer
}