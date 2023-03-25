package engine

import (
	"sort"
	"sync"
	"time"

	"github.com/Mustafa4ngin/QuillSearch/pkg/analyzer"
	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
	"github.com/Mustafa4ngin/QuillSearch/pkg/highlight"
	"github.com/Mustafa4ngin/QuillSearch/pkg/index"
	"github.com/Mustafa4ngin/QuillSearch/pkg/query"
	"github.com/Mustafa4ngin/QuillSearch/pkg/schema"
	"github.com/Mustafa4ngin/QuillSearch/pkg/scorer"
	"github.com/Mustafa4ngin/QuillSearch/pkg/suggest"
)

// Engine is the top-level search engine that orchestrates all subsystems:
// indexing, querying, scoring, highlighting, and autocomplete.
type Engine struct {
	mu          sync.RWMutex
	config      Config
	idx         *index.InvertedIndex
	schema      *schema.Schema
	scorer      scorer.Scorer
	parser      *query.Parser
	highlighter *highlight.Highlighter
	snippeter   *highlight.SnippetExtractor
	completer   *suggest.CompletionEngine
	analyzers   *analyzer.FieldAnalyzers
	docCount    int
	closed      bool
}

// New creates a new search engine with the given configuration.
func New(config Config) *Engine {
	fa := analyzer.NewFieldAnalyzers(analyzer.StandardAnalyzer())

	var s scorer.Scorer
	switch config.ScorerType {
	case "tfidf":
		s = scorer.NewTFIDF()
	default:
		s = scorer.NewBM25WithParams(config.BM25K1, config.BM25B)
	}

	return &Engine{
		config:      config,
		idx:         index.NewInvertedIndex(fa),
		schema:      nil,
		scorer:      s,
		parser:      query.NewParser(config.DefaultField),
		highlighter: highlight.DefaultHighlighter(),
		snippeter:   highlight.DefaultSnippetExtractor(),
		completer:   suggest.NewCompletionEngine(analyzer.StandardAnalyzer()),
		analyzers:   fa,
	}
}

// NewWithSchema creates a search engine with schema validation.
func NewWithSchema(config Config, s *schema.Schema) *Engine {
	eng := New(config)
	eng.schema = s

	for _, fc := range s.Fields() {
		if fc.Analyzer == "keyword" {
			eng.analyzers.SetFieldAnalyzer(fc.Name, analyzer.KeywordAnalyzer())
		} else if fc.Analyzer == "simple" {
			eng.analyzers.SetFieldAnalyzer(fc.Name, analyzer.SimpleAnalyzer())
		}
	}

	return eng
}

// Index adds a document to the search engine.
func (e *Engine) Index(id string, fields map[string]string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return errClosed
	}

	var doc *document.Document
	if e.schema != nil {
		var errs []error
		doc, errs = e.schema.PrepareDocument(id, fields)
		if len(errs) > 0 {
			return errs[0]
		}
	} else {
		doc = document.NewDocument(id)
		for k, v := range fields {
			doc.AddField(document.NewTextField(k, v))
		}
	}

	e.idx.IndexDocument(doc)
	e.docCount++

	for _, f := range doc.IndexableFields() {
		e.completer.AddText(f.Value)
	}

	return nil
}

// IndexDocument adds a pre-built document to the engine.
func (e *Engine) IndexDocument(doc *document.Document) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return errClosed
	}

	if e.schema != nil {
		errs := e.schema.ValidateDocument(doc)
		if len(errs) > 0 {
			return errs[0]
		}
	}

	e.idx.IndexDocument(doc)
	e.docCount++

	for _, f := range doc.IndexableFields() {
		e.completer.AddText(f.Value)
	}

	return nil
}

// Delete removes a document by ID.
func (e *Engine) Delete(id string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return false
	}

	ok := e.idx.DeleteDocument(id)
	if ok {
		e.docCount--
	}
	return ok
}

// Update performs a partial update on an existing document by merging
// new field values into the existing document. Fields not specified in
// the update are preserved from the original document.
func (e *Engine) Update(id string, fields map[string]string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return errClosed
	}

	// Look up existing document's internal ID
	internalID, ok := e.idx.ResolveDocID(id)
	if !ok {
		return &engineError{msg: "document not found: " + id}
	}

	// Get existing stored fields
	existing := e.idx.GetStoredFields(internalID)
	if existing == nil {
		existing = make(map[string]string)
	}

	// Merge: new fields overwrite, existing fields are preserved
	merged := make(map[string]string, len(existing)+len(fields))
	for k, v := range existing {
		merged[k] = v
	}
	for k, v := range fields {
		merged[k] = v
	}

	// Re-index the document with merged fields
	var doc *document.Document
	if e.schema != nil {
		var errs []error
		doc, errs = e.schema.PrepareDocument(id, merged)
		if len(errs) > 0 {
			return errs[0]
		}
	} else {
		doc = document.NewDocument(id)
		for k, v := range merged {
			doc.AddField(document.NewTextField(k, v))
		}
	}

	// IndexDocument handles re-indexing (removes old, adds new)
	e.idx.IndexDocument(doc)

	for _, f := range doc.IndexableFields() {
		e.completer.AddText(f.Value)
	}

	return nil
}

// Search executes a query string and returns results with scoring.
func (e *Engine) Search(queryStr string, maxResults int) (*document.SearchResults, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.closed {
		return nil, errClosed
	}

	startTime := time.Now()

	node, err := e.parser.Parse(queryStr)
	if err != nil {
		return nil, err
	}

	node = query.Optimize(node)

	executor := query.NewExecutor(e.idx, e.config.DefaultField)
	docScores := executor.Execute(node)

	queryTerms := node.CollectTerms()
	allDocIDs := make([]uint64, len(docScores))
	for i, ds := range docScores {
		allDocIDs[i] = ds.DocID
	}

	ranked := e.scorer.RankDocuments(e.idx, allDocIDs, e.config.DefaultField, queryTerms, node.Boost)

	if maxResults <= 0 {
		maxResults = e.config.MaxResults
	}
	ranked = scorer.TopN(ranked, maxResults)

	results := &document.SearchResults{
		Hits:    make([]document.SearchResult, 0, len(ranked)),
		Total:   len(docScores),
		QueryMS: time.Since(startTime).Milliseconds(),
	}

	for _, rd := range ranked {
		extID, ok := e.idx.ExternalID(rd.DocID)
		if !ok {
			continue
		}

		stored := e.idx.GetStoredFields(rd.DocID)
		fragments := make(map[string][]string)
		for fieldName, value := range stored {
			snippets := e.snippeter.ExtractMultiple(value, queryTerms)
			if len(snippets) > 0 {
				fragments[fieldName] = snippets
			}
		}

		hit := document.SearchResult{
			DocID:     extID,
			Score:     rd.Score,
			Fields:    stored,
			Fragments: fragments,
		}

		results.Hits = append(results.Hits, hit)
		if rd.Score > results.MaxScore {
			results.MaxScore = rd.Score
		}
	}

	return results, nil
}

// Suggest returns autocomplete suggestions for the given prefix.
func (e *Engine) Suggest(prefix string, maxResults int) []suggest.Suggestion {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if maxResults <= 0 {
		maxResults = e.config.AutocompleteMax
	}
	return e.completer.Complete(prefix, maxResults)
}

// FuzzySuggest returns typo-tolerant autocomplete suggestions.
func (e *Engine) FuzzySuggest(prefix string, maxResults int) []suggest.Suggestion {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if maxResults <= 0 {
		maxResults = e.config.AutocompleteMax
	}
	return e.completer.FuzzyComplete(prefix, maxResults)
}

// DocCount returns the number of indexed documents.
func (e *Engine) DocCount() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return int(e.idx.DocCount())
}

// Terms returns all unique terms in the index.
func (e *Engine) Terms() []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.idx.Terms()
}

// FieldTerms returns all terms for a specific field.
func (e *Engine) FieldTerms(field string) []string {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.idx.FieldTerms(field)
}

// Close shuts down the search engine.
func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.closed = true
	return nil
}

// Stats returns engine statistics.
func (e *Engine) Stats() EngineStats {
	e.mu.RLock()
	defer e.mu.RUnlock()

	terms := e.idx.Terms()
	return EngineStats{
		DocCount:       int(e.idx.DocCount()),
		TermCount:      len(terms),
		SuggestionCount: e.completer.Size(),
		ScorerType:     e.scorer.Name(),
	}
}

// EngineStats contains engine metrics.
type EngineStats struct {
	DocCount       int
	TermCount      int
	SuggestionCount int
	ScorerType     string
}

var errClosed = &engineError{"engine is closed"}

type engineError struct {
	msg string
}

func (e *engineError) Error() string { return e.msg }

// MultiFieldSearch searches across multiple fields with per-field boosting.
func (e *Engine) MultiFieldSearch(queryStr string, fieldBoosts map[string]float64, maxResults int) (*document.SearchResults, error) {
	e.mu.RLock()
	defer e.mu.RUnlock()

	if e.closed {
		return nil, errClosed
	}

	startTime := time.Now()

	node, err := e.parser.Parse(queryStr)
	if err != nil {
		return nil, err
	}
	node = query.Optimize(node)
	queryTerms := node.CollectTerms()

	docScoreMap := make(map[uint64]float64)

	for field, boost := range fieldBoosts {
		executor := query.NewExecutor(e.idx, field)
		docScores := executor.Execute(node)

		ranked := e.scorer.RankDocuments(e.idx, docIDsFromScores(docScores), field, queryTerms, boost)
		for _, rd := range ranked {
			docScoreMap[rd.DocID] += rd.Score
		}
	}

	type docScore struct {
		docID uint64
		score float64
	}
	var ranked []docScore
	for id, score := range docScoreMap {
		ranked = append(ranked, docScore{id, score})
	}
	sort.Slice(ranked, func(i, j int) bool {
		return ranked[i].score > ranked[j].score
	})

	if maxResults > 0 && len(ranked) > maxResults {
		ranked = ranked[:maxResults]
	}

	results := &document.SearchResults{
		Hits:    make([]document.SearchResult, 0, len(ranked)),
		Total:   len(docScoreMap),
		QueryMS: time.Since(startTime).Milliseconds(),
	}

	for _, rd := range ranked {
		extID, ok := e.idx.ExternalID(rd.docID)
		if !ok {
			continue
		}
		stored := e.idx.GetStoredFields(rd.docID)
		results.Hits = append(results.Hits, document.SearchResult{
			DocID:  extID,
			Score:  rd.score,
			Fields: stored,
		})
		if rd.score > results.MaxScore {
			results.MaxScore = rd.score
		}
	}

	return results, nil
}

func docIDsFromScores(scores []query.DocScore) []uint64 {
	ids := make([]uint64, len(scores))
	for i, ds := range scores {
		ids[i] = ds.DocID
	}
	return ids
}