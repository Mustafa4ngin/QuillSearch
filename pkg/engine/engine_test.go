package engine

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
	"github.com/Mustafa4ngin/QuillSearch/pkg/schema"
)

func newTestEngine() *Engine {
	return New(DefaultConfig())
}

func indexTestDocs(e *Engine) {
	docs := []struct {
		id     string
		fields map[string]string
	}{
		{"doc1", map[string]string{"body": "the quick brown fox jumps over the lazy dog"}},
		{"doc2", map[string]string{"body": "the quick brown cat sits on the mat"}},
		{"doc3", map[string]string{"body": "search engine indexing is fast and efficient"}},
		{"doc4", map[string]string{"body": "full text search with inverted index"}},
		{"doc5", map[string]string{"body": "lazy dogs sleep all day long"}},
	}
	for _, d := range docs {
		e.Index(d.id, d.fields)
	}
}

func TestEngine_New(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	if e.DocCount() != 0 {
		t.Errorf("expected 0 docs, got %d", e.DocCount())
	}
}

func TestEngine_Index(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	err := e.Index("doc1", map[string]string{"body": "hello world"})
	if err != nil {
		t.Fatal(err)
	}
	if e.DocCount() != 1 {
		t.Errorf("expected 1 doc, got %d", e.DocCount())
	}
}

func TestEngine_IndexMultiple(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	indexTestDocs(e)

	if e.DocCount() != 5 {
		t.Errorf("expected 5 docs, got %d", e.DocCount())
	}
}

func TestEngine_Delete(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	e.Index("doc1", map[string]string{"body": "hello"})

	ok := e.Delete("doc1")
	if !ok {
		t.Error("expected delete to succeed")
	}
	if e.DocCount() != 0 {
		t.Errorf("expected 0 docs, got %d", e.DocCount())
	}
}

func TestEngine_Search_SimpleTerm(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	indexTestDocs(e)

	results, err := e.Search("quick", 10)
	if err != nil {
		t.Fatal(err)
	}
	if results.Total < 1 {
		t.Fatalf("expected at least 1 result for 'quick', got %d", results.Total)
	}
}

func TestEngine_Search_AND(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	indexTestDocs(e)

	results, err := e.Search("quick AND fox", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results.Hits) != 1 {
		t.Fatalf("expected 1 result for 'quick AND fox', got %d", len(results.Hits))
	}
}

func TestEngine_Search_OR(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	indexTestDocs(e)

	results, err := e.Search("fox OR cat", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results.Hits) < 2 {
		t.Fatalf("expected at least 2 results for 'fox OR cat', got %d", len(results.Hits))
	}
}

func TestEngine_Search_Phrase(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	indexTestDocs(e)

	results, err := e.Search(`"quick brown fox"`, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results.Hits) != 1 {
		t.Fatalf("expected 1 result for phrase 'quick brown fox', got %d", len(results.Hits))
	}
}

func TestEngine_Search_NoResults(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	indexTestDocs(e)

	results, err := e.Search("nonexistentterm", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results.Hits) != 0 {
		t.Fatalf("expected 0 results, got %d", len(results.Hits))
	}
}

func TestEngine_Search_ReturnsScores(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	indexTestDocs(e)

	results, err := e.Search("search", 10)
	if err != nil {
		t.Fatal(err)
	}

	for i := 1; i < len(results.Hits); i++ {
		if results.Hits[i].Score > results.Hits[i-1].Score {
			t.Errorf("results not sorted by score: [%d]=%f > [%d]=%f",
				i, results.Hits[i].Score, i-1, results.Hits[i-1].Score)
		}
	}
}

func TestEngine_Search_ReturnsFields(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	e.Index("doc1", map[string]string{"body": "hello world"})

	results, err := e.Search("hello", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results.Hits) != 1 {
		t.Fatal("expected 1 hit")
	}
	if results.Hits[0].Fields["body"] != "hello world" {
		t.Errorf("expected stored body field, got %v", results.Hits[0].Fields)
	}
}

func TestEngine_Search_ReturnsFragments(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	e.Index("doc1", map[string]string{"body": "search engine optimization is important for search"})

	results, err := e.Search("search", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results.Hits) != 1 {
		t.Fatal("expected 1 hit")
	}
	if len(results.Hits[0].Fragments) == 0 {
		t.Error("expected fragments in results")
	}
}

func TestEngine_Search_QueryMS(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	indexTestDocs(e)

	results, _ := e.Search("quick", 10)
	if results.QueryMS < 0 {
		t.Errorf("expected non-negative query time, got %d", results.QueryMS)
	}
}

func TestEngine_Search_EmptyQuery(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	_, err := e.Search("", 10)
	if err == nil {
		t.Fatal("expected error for empty query")
	}
}

func TestEngine_Suggest(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	indexTestDocs(e)

	suggestions := e.Suggest("sea", 5)
	if len(suggestions) < 1 {
		t.Error("expected at least 1 suggestion for 'sea'")
	}
}

func TestEngine_FuzzySuggest(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	indexTestDocs(e)

	suggestions := e.FuzzySuggest("serch", 5)
	_ = suggestions
}

func TestEngine_Stats(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	indexTestDocs(e)

	stats := e.Stats()
	if stats.DocCount != 5 {
		t.Errorf("expected 5 docs in stats, got %d", stats.DocCount)
	}
	if stats.TermCount == 0 {
		t.Error("expected non-zero term count")
	}
	if stats.ScorerType != "BM25" {
		t.Errorf("expected BM25 scorer, got %q", stats.ScorerType)
	}
}

func TestEngine_Terms(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	e.Index("doc1", map[string]string{"body": "hello world"})

	terms := e.Terms()
	if len(terms) < 2 {
		t.Errorf("expected at least 2 terms, got %d", len(terms))
	}
}

func TestEngine_FieldTerms(t *testing.T) {
	e := newTestEngine()
	defer e.Close()
	e.Index("doc1", map[string]string{"body": "hello world"})

	terms := e.FieldTerms("body")
	if len(terms) < 2 {
		t.Errorf("expected at least 2 field terms, got %d", len(terms))
	}
}

func TestEngine_ClosedRejectsOps(t *testing.T) {
	e := newTestEngine()
	e.Close()

	err := e.Index("doc1", map[string]string{"body": "test"})
	if err == nil {
		t.Error("expected error on closed engine")
	}

	_, err = e.Search("test", 10)
	if err == nil {
		t.Error("expected error on closed engine search")
	}
}

func TestEngine_WithSchema(t *testing.T) {
	s := schema.New("test")
	s.AddField(schema.NewFieldConfig("title", document.FieldText).SetRequired(true))
	s.AddField(schema.NewFieldConfig("body", document.FieldText))

	e := NewWithSchema(DefaultConfig(), s)
	defer e.Close()

	err := e.Index("doc1", map[string]string{"title": "Hello", "body": "World"})
	if err != nil {
		t.Fatal(err)
	}

	err = e.Index("doc2", map[string]string{"body": "Missing title"})
	if err == nil {
		t.Error("expected error for missing required field")
	}
}

func TestEngine_MultiFieldSearch(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	e.Index("doc1", map[string]string{"title": "Search Engine", "body": "A system for finding documents"})
	e.Index("doc2", map[string]string{"title": "Database Design", "body": "How to search databases"})

	results, err := e.MultiFieldSearch("search", map[string]float64{
		"title": 2.0,
		"body":  1.0,
	}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results.Hits) == 0 {
		t.Fatal("expected results for multi-field search")
	}
}

func TestBatchIndexer(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	batch := NewBatchIndexer(e)
	batch.Add("doc1", map[string]string{"body": "hello"})
	batch.Add("doc2", map[string]string{"body": "world"})
	batch.Add("doc3", map[string]string{"body": "test"})
	batch.Flush()

	if batch.Count() != 3 {
		t.Errorf("expected 3 indexed, got %d", batch.Count())
	}
	if len(batch.Errors()) != 0 {
		t.Errorf("expected no errors, got %v", batch.Errors())
	}
}

func TestEngine_IndexBatch(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	docs := []struct {
		ID     string
		Fields map[string]string
	}{
		{"d1", map[string]string{"body": "hello"}},
		{"d2", map[string]string{"body": "world"}},
	}

	count, errs := e.IndexBatch(docs)
	if count != 2 {
		t.Errorf("expected 2, got %d", count)
	}
	if len(errs) != 0 {
		t.Errorf("expected no errors, got %v", errs)
	}
}

func TestEngine_ConfigOptions(t *testing.T) {
	cfg := DefaultConfig().
		WithDataDir("/tmp/test").
		WithDefaultField("title").
		WithMaxResults(50).
		WithScorer("tfidf").
		WithBM25Params(1.5, 0.8).
		WithWAL(false)

	if cfg.DataDir != "/tmp/test" {
		t.Errorf("unexpected DataDir: %s", cfg.DataDir)
	}
	if cfg.DefaultField != "title" {
		t.Errorf("unexpected DefaultField: %s", cfg.DefaultField)
	}
	if cfg.MaxResults != 50 {
		t.Errorf("unexpected MaxResults: %d", cfg.MaxResults)
	}
	if cfg.ScorerType != "tfidf" {
		t.Errorf("unexpected ScorerType: %s", cfg.ScorerType)
	}
}

func TestEngine_IndexDocument(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	doc := document.NewDocument("doc1")
	doc.AddField(document.NewTextField("body", "hello world"))

	err := e.IndexDocument(doc)
	if err != nil {
		t.Fatal(err)
	}
	if e.DocCount() != 1 {
		t.Errorf("expected 1 doc, got %d", e.DocCount())
	}
}

func TestEngine_Update(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	// Index a document
	err := e.Index("doc1", map[string]string{"body": "hello world", "title": "greeting"})
	if err != nil {
		t.Fatal(err)
	}

	// Update only the body field
	err = e.Update("doc1", map[string]string{"body": "hello universe"})
	if err != nil {
		t.Fatal(err)
	}

	// Doc count should remain 1 (updated, not added)
	if e.DocCount() != 1 {
		t.Errorf("expected 1 doc after update, got %d", e.DocCount())
	}

	// Search for the new content
	results, err := e.Search("universe", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results.Hits) != 1 {
		t.Fatalf("expected 1 result for 'universe', got %d", len(results.Hits))
	}

	// Verify the title field was preserved
	if results.Hits[0].Fields["title"] != "greeting" {
		t.Errorf("expected title 'greeting' preserved, got %q", results.Hits[0].Fields["title"])
	}
}

func TestEngine_Update_NonExistent(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	err := e.Update("nonexistent", map[string]string{"body": "test"})
	if err == nil {
		t.Error("expected error for updating non-existent document")
	}
}

func TestEngine_Update_AddNewField(t *testing.T) {
	e := newTestEngine()
	defer e.Close()

	e.Index("doc1", map[string]string{"body": "original content"})

	// Add a new field via update
	err := e.Update("doc1", map[string]string{"category": "test"})
	if err != nil {
		t.Fatal(err)
	}

	results, err := e.Search("original", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(results.Hits) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results.Hits))
	}
	if results.Hits[0].Fields["category"] != "test" {
		t.Errorf("expected category 'test', got %q", results.Hits[0].Fields["category"])
	}
}

func TestEngine_Update_Closed(t *testing.T) {
	e := newTestEngine()
	e.Index("doc1", map[string]string{"body": "test"})
	e.Close()

	err := e.Update("doc1", map[string]string{"body": "new"})
	if err == nil {
		t.Error("expected error on closed engine")
	}
}

func TestEngine_TFIDFScorer(t *testing.T) {
	e := New(DefaultConfig().WithScorer("tfidf"))
	defer e.Close()
	indexTestDocs(e)

	stats := e.Stats()
	if stats.ScorerType != "TF-IDF" {
		t.Errorf("expected TF-IDF scorer, got %q", stats.ScorerType)
	}
}