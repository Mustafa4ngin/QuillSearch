package tests

import (
	"fmt"
	"strings"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/engine"
)

// categoryWords maps topic IDs to distinctive category words.
var categoryWords = []string{
	"programming", "database", "networking", "security", "algorithms",
	"architecture", "testing", "deployment", "monitoring", "performance",
}

// generateDoc creates a realistic document with category-specific content.
func generateDoc(i int) (string, map[string]string) {
	id := fmt.Sprintf("doc_%05d", i)
	cat := i % len(categoryWords)
	catWord := categoryWords[cat]

	title := fmt.Sprintf("Article about %s number %d", catWord, i)
	body := fmt.Sprintf(
		"This is document %d covering %s topics. The content discusses various aspects "+
			"of %s including best practices and common patterns. Document %d is part of "+
			"category %d which focuses on %s related subjects for search engine testing.",
		i, catWord, catWord, i, cat, catWord,
	)

	return id, map[string]string{
		"title":    title,
		"body":     body,
		"category": catWord,
	}
}

func TestLargeScale_Index10KDocuments(t *testing.T) {
	e := engine.New(engine.DefaultConfig().WithMaxResults(100))
	defer e.Close()

	const docCount = 10000

	for i := 0; i < docCount; i++ {
		id, fields := generateDoc(i)
		if err := e.Index(id, fields); err != nil {
			t.Fatalf("failed to index doc %d: %v", i, err)
		}
	}

	if e.DocCount() != docCount {
		t.Fatalf("expected %d docs, got %d", docCount, e.DocCount())
	}
}

func TestLargeScale_SearchAccuracy(t *testing.T) {
	e := engine.New(engine.DefaultConfig().WithMaxResults(100))
	defer e.Close()

	const docCount = 10000
	for i := 0; i < docCount; i++ {
		id, fields := generateDoc(i)
		e.Index(id, fields)
	}

	// Each category word should appear in ~1000 documents
	for _, word := range categoryWords {
		results, err := e.Search(word, 100)
		if err != nil {
			t.Fatalf("search for %q failed: %v", word, err)
		}
		if results.Total < 500 {
			t.Errorf("expected at least 500 results for %q, got %d", word, results.Total)
		}
	}
}

func TestLargeScale_PhraseSearch(t *testing.T) {
	e := engine.New(engine.DefaultConfig().WithMaxResults(100))
	defer e.Close()

	const docCount = 10000
	for i := 0; i < docCount; i++ {
		id, fields := generateDoc(i)
		e.Index(id, fields)
	}

	results, err := e.Search(`"best practices"`, 100)
	if err != nil {
		t.Fatal(err)
	}
	if results.Total == 0 {
		t.Error("expected results for phrase 'best practices'")
	}
}

func TestLargeScale_BooleanSearch(t *testing.T) {
	e := engine.New(engine.DefaultConfig().WithMaxResults(100))
	defer e.Close()

	const docCount = 10000
	for i := 0; i < docCount; i++ {
		id, fields := generateDoc(i)
		e.Index(id, fields)
	}

	andResults, err := e.Search("programming AND testing", 100)
	if err != nil {
		t.Fatal(err)
	}

	orResults, err := e.Search("programming OR testing", 100)
	if err != nil {
		t.Fatal(err)
	}

	if andResults.Total > orResults.Total {
		t.Errorf("AND results (%d) should not exceed OR results (%d)",
			andResults.Total, orResults.Total)
	}
}

func TestLargeScale_ResultOrdering(t *testing.T) {
	e := engine.New(engine.DefaultConfig().WithMaxResults(100))
	defer e.Close()

	const docCount = 10000
	for i := 0; i < docCount; i++ {
		id, fields := generateDoc(i)
		e.Index(id, fields)
	}

	results, _ := e.Search("search", 50)
	for i := 1; i < len(results.Hits); i++ {
		if results.Hits[i].Score > results.Hits[i-1].Score {
			t.Errorf("results not sorted by score at position %d: %f > %f",
				i, results.Hits[i].Score, results.Hits[i-1].Score)
		}
	}
}

func TestLargeScale_DeleteAndSearch(t *testing.T) {
	e := engine.New(engine.DefaultConfig().WithMaxResults(100))
	defer e.Close()

	const docCount = 10000
	for i := 0; i < docCount; i++ {
		id, fields := generateDoc(i)
		e.Index(id, fields)
	}

	// Delete first 1000 documents
	for i := 0; i < 1000; i++ {
		e.Delete(fmt.Sprintf("doc_%05d", i))
	}

	if e.DocCount() != 9000 {
		t.Errorf("expected 9000 docs after delete, got %d", e.DocCount())
	}

	// Search should still work
	results, err := e.Search("programming", 100)
	if err != nil {
		t.Fatal(err)
	}
	if results.Total == 0 {
		t.Error("expected results after partial delete")
	}
}

func TestLargeScale_Suggestions(t *testing.T) {
	e := engine.New(engine.DefaultConfig().WithMaxResults(100))
	defer e.Close()

	const docCount = 10000
	for i := 0; i < docCount; i++ {
		id, fields := generateDoc(i)
		e.Index(id, fields)
	}

	suggestions := e.Suggest("prog", 10)
	if len(suggestions) == 0 {
		t.Error("expected suggestions for 'prog'")
	}

	found := false
	for _, s := range suggestions {
		if strings.HasPrefix(s.Text, "prog") {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected a suggestion starting with 'prog'")
	}
}

func TestLargeScale_Stats(t *testing.T) {
	e := engine.New(engine.DefaultConfig())
	defer e.Close()

	const docCount = 10000
	for i := 0; i < docCount; i++ {
		id, fields := generateDoc(i)
		e.Index(id, fields)
	}

	stats := e.Stats()
	if stats.DocCount != docCount {
		t.Errorf("expected %d docs in stats, got %d", docCount, stats.DocCount)
	}
	if stats.TermCount == 0 {
		t.Error("expected non-zero term count")
	}
	if stats.SuggestionCount == 0 {
		t.Error("expected non-zero suggestion count")
	}
}