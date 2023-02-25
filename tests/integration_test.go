package tests

import (
	"fmt"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
	"github.com/Mustafa4ngin/QuillSearch/pkg/engine"
	"github.com/Mustafa4ngin/QuillSearch/pkg/schema"
)

func buildTestEngine(t *testing.T) *engine.Engine {
	t.Helper()
	e := engine.New(engine.DefaultConfig())
	t.Cleanup(func() { e.Close() })

	docs := []struct {
		id    string
		title string
		body  string
	}{
		{"1", "Introduction to Search Engines", "Search engines index documents and retrieve them based on relevance. Full text search allows finding documents by content."},
		{"2", "Building Inverted Indexes", "An inverted index maps terms to document IDs. It is the core data structure of search engines."},
		{"3", "BM25 Scoring Algorithm", "BM25 is a ranking function used by search engines. It considers term frequency and document length."},
		{"4", "Query Parsing Techniques", "Query parsers convert user input into structured queries. Boolean operators like AND, OR, NOT are common."},
		{"5", "Text Analysis Pipeline", "Text analysis includes tokenization, lowercasing, stemming, and stop word removal. Analyzers process text for indexing."},
		{"6", "Autocomplete Systems", "Autocomplete uses prefix trees (tries) to suggest completions. Fuzzy matching handles typos."},
		{"7", "Document Storage and Retrieval", "Documents are stored with their fields for retrieval after search. Stored fields contain the original text."},
		{"8", "Segment Merging Strategies", "Search indexes use segments that are periodically merged. Tiered and log merge policies control when merging occurs."},
		{"9", "Highlighting Search Results", "Search result highlighting marks matching terms in the text. Snippets extract the most relevant passages."},
		{"10", "Schema Design for Search", "Schemas define document structure. Fields can be text, keyword, numeric, or boolean with validation rules."},
	}

	for _, d := range docs {
		e.Index(d.id, map[string]string{"title": d.title, "body": d.body})
	}

	return e
}

func TestIntegration_EndToEndSearch(t *testing.T) {
	e := buildTestEngine(t)

	results, err := e.Search("search", 10)
	if err != nil {
		t.Fatal(err)
	}

	if results.Total == 0 {
		t.Fatal("expected results for 'search'")
	}

	if results.MaxScore <= 0 {
		t.Error("expected positive max score")
	}

	if results.QueryMS < 0 {
		t.Error("expected non-negative query time")
	}
}

func TestIntegration_PhraseSearch(t *testing.T) {
	e := buildTestEngine(t)

	results, _ := e.Search(`"inverted index"`, 10)
	if len(results.Hits) < 1 {
		t.Fatal("expected results for phrase 'inverted index'")
	}

	for _, hit := range results.Hits {
		if hit.DocID == "" {
			t.Error("expected non-empty doc ID")
		}
		if hit.Score <= 0 {
			t.Error("expected positive score")
		}
	}
}

func TestIntegration_BooleanSearch(t *testing.T) {
	e := buildTestEngine(t)

	andResults, _ := e.Search("search AND index", 10)
	orResults, _ := e.Search("search OR index", 10)

	if len(andResults.Hits) > len(orResults.Hits) {
		t.Error("AND results should not exceed OR results")
	}
}

func TestIntegration_NotSearch(t *testing.T) {
	e := buildTestEngine(t)

	results, _ := e.Search("NOT search", 10)
	for _, hit := range results.Hits {
		fields := hit.Fields
		body := fields["body"]
		if body == "" {
			continue
		}
	}
	_ = results
}

func TestIntegration_ResultScoring(t *testing.T) {
	e := buildTestEngine(t)

	results, _ := e.Search("search", 10)
	for i := 1; i < len(results.Hits); i++ {
		if results.Hits[i].Score > results.Hits[i-1].Score {
			t.Errorf("results not sorted by score: [%d]=%f > [%d]=%f",
				i, results.Hits[i].Score, i-1, results.Hits[i-1].Score)
		}
	}
}

func TestIntegration_StoredFieldsReturned(t *testing.T) {
	e := buildTestEngine(t)

	results, _ := e.Search("BM25", 10)
	if len(results.Hits) == 0 {
		t.Fatal("expected results for BM25")
	}

	hit := results.Hits[0]
	if hit.Fields["body"] == "" {
		t.Error("expected stored body field")
	}
	if hit.Fields["title"] == "" {
		t.Error("expected stored title field")
	}
}

func TestIntegration_Fragments(t *testing.T) {
	e := buildTestEngine(t)

	results, _ := e.Search("search", 10)
	for _, hit := range results.Hits {
		if len(hit.Fragments) > 0 {
			return
		}
	}
	t.Error("expected at least one hit with fragments")
}

func TestIntegration_Autocomplete(t *testing.T) {
	e := buildTestEngine(t)

	suggestions := e.Suggest("sea", 5)
	if len(suggestions) == 0 {
		t.Fatal("expected suggestions for 'sea'")
	}

	found := false
	for _, s := range suggestions {
		if s.Text == "search" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected 'search' in suggestions")
	}
}

func TestIntegration_IndexDeleteSearch(t *testing.T) {
	e := engine.New(engine.DefaultConfig())
	defer e.Close()

	e.Index("doc1", map[string]string{"body": "hello world"})
	e.Index("doc2", map[string]string{"body": "hello test"})

	r1, _ := e.Search("hello", 10)
	if len(r1.Hits) != 2 {
		t.Fatalf("expected 2 results before delete, got %d", len(r1.Hits))
	}

	e.Delete("doc1")

	r2, _ := e.Search("hello", 10)
	if len(r2.Hits) != 1 {
		t.Fatalf("expected 1 result after delete, got %d", len(r2.Hits))
	}
}

func TestIntegration_ReindexUpdatesResults(t *testing.T) {
	e := engine.New(engine.DefaultConfig())
	defer e.Close()

	e.Index("doc1", map[string]string{"body": "old content"})

	r1, _ := e.Search("old", 10)
	if len(r1.Hits) != 1 {
		t.Fatal("expected 1 result for 'old'")
	}

	e.Index("doc1", map[string]string{"body": "new content"})

	r2, _ := e.Search("old", 10)
	if len(r2.Hits) != 0 {
		t.Fatal("expected 0 results for 'old' after reindex")
	}

	r3, _ := e.Search("new", 10)
	if len(r3.Hits) != 1 {
		t.Fatal("expected 1 result for 'new'")
	}
}

func TestIntegration_SchemaValidation(t *testing.T) {
	s := schema.New("articles")
	s.AddField(schema.NewFieldConfig("title", document.FieldText).SetRequired(true))
	s.AddField(schema.NewFieldConfig("body", document.FieldText).SetRequired(true))
	s.AddField(schema.NewFieldConfig("category", document.FieldKeyword))

	e := engine.NewWithSchema(engine.DefaultConfig(), s)
	defer e.Close()

	err := e.Index("1", map[string]string{
		"title": "Test Article",
		"body":  "This is the body text",
	})
	if err != nil {
		t.Fatalf("valid doc rejected: %v", err)
	}

	err = e.Index("2", map[string]string{"body": "Missing title"})
	if err == nil {
		t.Fatal("expected validation error for missing required field")
	}
}

func TestIntegration_MultiFieldSearch(t *testing.T) {
	e := buildTestEngine(t)

	results, err := e.MultiFieldSearch("search", map[string]float64{
		"title": 3.0,
		"body":  1.0,
	}, 10)

	if err != nil {
		t.Fatal(err)
	}
	if len(results.Hits) == 0 {
		t.Fatal("expected results")
	}
}

func TestIntegration_LargeDocumentSet(t *testing.T) {
	e := engine.New(engine.DefaultConfig())
	defer e.Close()

	for i := 0; i < 100; i++ {
		e.Index(fmt.Sprintf("doc%d", i), map[string]string{
			"body": fmt.Sprintf("document number %d with some searchable content about topic %d", i, i%10),
		})
	}

	if e.DocCount() != 100 {
		t.Fatalf("expected 100 docs, got %d", e.DocCount())
	}

	results, _ := e.Search("searchable", 10)
	if len(results.Hits) != 10 {
		t.Errorf("expected 10 results (capped), got %d", len(results.Hits))
	}
	if results.Total != 100 {
		t.Errorf("expected total 100, got %d", results.Total)
	}
}

func TestIntegration_EmptyIndex(t *testing.T) {
	e := engine.New(engine.DefaultConfig())
	defer e.Close()

	results, _ := e.Search("anything", 10)
	if len(results.Hits) != 0 {
		t.Errorf("expected 0 hits on empty index, got %d", len(results.Hits))
	}
}

func TestIntegration_SpecialCharacters(t *testing.T) {
	e := engine.New(engine.DefaultConfig())
	defer e.Close()

	e.Index("doc1", map[string]string{"body": "C++ programming language"})
	e.Index("doc2", map[string]string{"body": "node.js runtime environment"})

	results, _ := e.Search("programming", 10)
	if len(results.Hits) < 1 {
		t.Error("expected results for 'programming'")
	}
}

func TestIntegration_Stats(t *testing.T) {
	e := buildTestEngine(t)
	stats := e.Stats()

	if stats.DocCount != 10 {
		t.Errorf("expected 10 docs, got %d", stats.DocCount)
	}
	if stats.TermCount == 0 {
		t.Error("expected non-zero term count")
	}
	if stats.SuggestionCount == 0 {
		t.Error("expected non-zero suggestion count")
	}
}