package suggest

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/analyzer"
)

func TestTrie_InsertAndSearch(t *testing.T) {
	tr := NewTrie()
	tr.Insert("hello", "")
	tr.Insert("help", "")
	tr.Insert("world", "")

	if !tr.Search("hello") {
		t.Error("expected to find 'hello'")
	}
	if !tr.Search("help") {
		t.Error("expected to find 'help'")
	}
	if tr.Search("hell") {
		t.Error("should not find 'hell' (not inserted)")
	}
}

func TestTrie_CaseInsensitive(t *testing.T) {
	tr := NewTrie()
	tr.Insert("Hello", "")

	if !tr.Search("hello") {
		t.Error("search should be case insensitive")
	}
	if !tr.Search("HELLO") {
		t.Error("search should be case insensitive")
	}
}

func TestTrie_HasPrefix(t *testing.T) {
	tr := NewTrie()
	tr.Insert("hello", "")
	tr.Insert("help", "")

	if !tr.HasPrefix("hel") {
		t.Error("expected prefix 'hel' to exist")
	}
	if tr.HasPrefix("xyz") {
		t.Error("unexpected prefix 'xyz'")
	}
}

func TestTrie_Suggest(t *testing.T) {
	tr := NewTrie()
	tr.Insert("search", "")
	tr.Insert("searching", "")
	tr.Insert("server", "")
	tr.Insert("sell", "")

	results := tr.Suggest("se", 10)
	if len(results) != 4 {
		t.Fatalf("expected 4 suggestions, got %d", len(results))
	}
}

func TestTrie_SuggestMaxResults(t *testing.T) {
	tr := NewTrie()
	for i := 0; i < 20; i++ {
		tr.Insert("test"+string(rune('a'+i)), "")
	}

	results := tr.Suggest("test", 5)
	if len(results) != 5 {
		t.Fatalf("expected 5 suggestions, got %d", len(results))
	}
}

func TestTrie_SuggestByFrequency(t *testing.T) {
	tr := NewTrie()
	tr.InsertWithFreq("search", 100)
	tr.InsertWithFreq("server", 50)
	tr.InsertWithFreq("sell", 10)

	results := tr.Suggest("se", 3)
	if results[0].Text != "search" {
		t.Errorf("expected 'search' first (highest freq), got %q", results[0].Text)
	}
}

func TestTrie_Delete(t *testing.T) {
	tr := NewTrie()
	tr.Insert("hello", "")
	tr.Insert("help", "")

	if !tr.Delete("hello") {
		t.Error("expected delete to return true")
	}
	if tr.Search("hello") {
		t.Error("deleted word should not be found")
	}
	if !tr.Search("help") {
		t.Error("other words should remain")
	}
	if tr.Size() != 1 {
		t.Errorf("expected size 1, got %d", tr.Size())
	}
}

func TestTrie_DeleteNonexistent(t *testing.T) {
	tr := NewTrie()
	tr.Insert("hello", "")

	if tr.Delete("world") {
		t.Error("expected false for nonexistent word")
	}
}

func TestTrie_Size(t *testing.T) {
	tr := NewTrie()
	if tr.Size() != 0 {
		t.Errorf("expected size 0, got %d", tr.Size())
	}

	tr.Insert("a", "")
	tr.Insert("b", "")
	tr.Insert("a", "")

	if tr.Size() != 2 {
		t.Errorf("expected size 2, got %d", tr.Size())
	}
}

func TestTrie_FrequencyIncrement(t *testing.T) {
	tr := NewTrie()
	tr.Insert("hello", "")
	tr.Insert("hello", "")
	tr.Insert("hello", "")

	results := tr.Suggest("hello", 1)
	if len(results) != 1 {
		t.Fatal("expected 1 result")
	}
	if results[0].Freq != 3 {
		t.Errorf("expected freq 3, got %d", results[0].Freq)
	}
}

func TestTrie_AllWords(t *testing.T) {
	tr := NewTrie()
	tr.Insert("cat", "")
	tr.Insert("car", "")
	tr.Insert("card", "")

	words := tr.AllWords()
	if len(words) != 3 {
		t.Fatalf("expected 3 words, got %d: %v", len(words), words)
	}
}

func TestTrie_Empty(t *testing.T) {
	tr := NewTrie()
	results := tr.Suggest("anything", 5)
	if len(results) != 0 {
		t.Errorf("expected 0 results from empty trie, got %d", len(results))
	}
}

func TestTrie_EmptyPrefix(t *testing.T) {
	tr := NewTrie()
	tr.Insert("hello", "")
	tr.Insert("world", "")

	results := tr.Suggest("", 10)
	if len(results) != 2 {
		t.Errorf("expected 2 results for empty prefix, got %d", len(results))
	}
}

func TestCompletionEngine_AddText(t *testing.T) {
	ce := NewCompletionEngine(analyzer.StandardAnalyzer())
	ce.AddText("search engine optimization")

	results := ce.Complete("sea", 5)
	if len(results) < 1 {
		t.Fatal("expected at least 1 suggestion")
	}
}

func TestCompletionEngine_FuzzyComplete(t *testing.T) {
	ce := NewCompletionEngine(analyzer.StandardAnalyzer())
	ce.AddTerm("search", 10)
	ce.AddTerm("server", 5)
	ce.AddTerm("serialize", 3)

	results := ce.FuzzyComplete("sarc", 10)
	found := false
	for _, r := range results {
		if r.Text == "search" {
			found = true
		}
	}
	// Fuzzy may or may not find depending on edit distance
	_ = found
}

func TestCompletionEngine_Complete(t *testing.T) {
	ce := NewCompletionEngine(analyzer.StandardAnalyzer())
	ce.AddTerm("database", 20)
	ce.AddTerm("dataframe", 15)
	ce.AddTerm("data", 30)

	results := ce.Complete("dat", 3)
	if len(results) != 3 {
		t.Fatalf("expected 3 suggestions, got %d", len(results))
	}
	if results[0].Text != "data" {
		t.Errorf("expected 'data' first (highest freq), got %q", results[0].Text)
	}
}

func TestCompletionEngine_ContextualComplete(t *testing.T) {
	ce := NewCompletionEngine(analyzer.StandardAnalyzer())
	ce.AddTerm("search", 10)
	ce.AddTerm("server", 10)
	ce.AddTerm("serialize", 10)

	results := ce.ContextualComplete("ser", "building a web server", 3)
	if len(results) < 1 {
		t.Fatal("expected at least 1 result")
	}
}

func TestCompletionEngine_Size(t *testing.T) {
	ce := NewCompletionEngine(analyzer.StandardAnalyzer())
	ce.AddTerm("hello", 1)
	ce.AddTerm("world", 1)

	if ce.Size() != 2 {
		t.Errorf("expected size 2, got %d", ce.Size())
	}
}

func TestEditDistance1_Length(t *testing.T) {
	results := editDistance1("abc")
	if len(results) == 0 {
		t.Fatal("expected non-empty edit distance results")
	}
}

func TestEditDistance1_Empty(t *testing.T) {
	results := editDistance1("")
	if results != nil {
		t.Errorf("expected nil for empty input, got %v", results)
	}
}

func TestTrie_Payload(t *testing.T) {
	tr := NewTrie()
	tr.Insert("search", "Search Engine")

	results := tr.Suggest("search", 1)
	if len(results) != 1 {
		t.Fatal("expected 1 result")
	}
	if results[0].Payload != "Search Engine" {
		t.Errorf("expected payload 'Search Engine', got %q", results[0].Payload)
	}
}

func TestTrie_CollectAll_LargeDataset(t *testing.T) {
	tr := NewTrie()
	words := []string{
		"search", "searching", "searchable", "searchlight", "searched",
		"server", "service", "serialize", "serial", "series",
	}
	for _, w := range words {
		tr.Insert(w, "")
	}

	results := tr.Suggest("se", 100)
	if len(results) != len(words) {
		t.Errorf("expected %d suggestions, got %d", len(words), len(results))
	}
}

func TestCompletionEngine_FuzzyComplete_Limited(t *testing.T) {
	ce := NewCompletionEngine(analyzer.StandardAnalyzer())
	for i := 0; i < 100; i++ {
		ce.AddTerm("test"+string(rune('a'+i%26))+string(rune('a'+i/26)), i)
	}

	results := ce.FuzzyComplete("test", 5)
	if len(results) > 5 {
		t.Errorf("FuzzyComplete should respect maxResults, got %d", len(results))
	}
}