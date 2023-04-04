package document

import (
	"testing"
)

func TestSearchResults_Deduplicate(t *testing.T) {
	results := &SearchResults{
		Hits: []SearchResult{
			{DocID: "d1", Score: 5.0, Fields: map[string]string{"url": "http://example.com/a"}},
			{DocID: "d2", Score: 4.0, Fields: map[string]string{"url": "http://example.com/b"}},
			{DocID: "d3", Score: 3.0, Fields: map[string]string{"url": "http://example.com/a"}},
			{DocID: "d4", Score: 2.0, Fields: map[string]string{"url": "http://example.com/c"}},
			{DocID: "d5", Score: 1.0, Fields: map[string]string{"url": "http://example.com/b"}},
		},
		Total: 5,
	}

	deduped := results.Deduplicate("url")
	if len(deduped.Hits) != 3 {
		t.Fatalf("expected 3 unique URLs, got %d", len(deduped.Hits))
	}

	// d1 should be kept over d3 (higher score for same URL)
	for _, hit := range deduped.Hits {
		if hit.Fields["url"] == "http://example.com/a" && hit.DocID != "d1" {
			t.Errorf("expected d1 kept for url/a, got %s", hit.DocID)
		}
		// d2 should be kept over d5 (higher score for same URL)
		if hit.Fields["url"] == "http://example.com/b" && hit.DocID != "d2" {
			t.Errorf("expected d2 kept for url/b, got %s", hit.DocID)
		}
	}
}

func TestSearchResults_Deduplicate_NoDuplicates(t *testing.T) {
	results := &SearchResults{
		Hits: []SearchResult{
			{DocID: "d1", Score: 5.0, Fields: map[string]string{"title": "A"}},
			{DocID: "d2", Score: 4.0, Fields: map[string]string{"title": "B"}},
		},
		Total: 2,
	}

	deduped := results.Deduplicate("title")
	if len(deduped.Hits) != 2 {
		t.Errorf("expected 2 hits (no duplicates), got %d", len(deduped.Hits))
	}
}

func TestSearchResults_Deduplicate_Empty(t *testing.T) {
	results := &SearchResults{Hits: nil}
	deduped := results.Deduplicate("field")
	if len(deduped.Hits) != 0 {
		t.Errorf("expected 0 hits, got %d", len(deduped.Hits))
	}
}

func TestSearchResults_DeduplicateByDocID(t *testing.T) {
	results := &SearchResults{
		Hits: []SearchResult{
			{DocID: "d1", Score: 5.0},
			{DocID: "d2", Score: 4.0},
			{DocID: "d1", Score: 3.0},
		},
		Total: 3,
	}

	deduped := results.DeduplicateByDocID()
	if len(deduped.Hits) != 2 {
		t.Fatalf("expected 2 unique doc IDs, got %d", len(deduped.Hits))
	}
}

func TestSearchResults_Deduplicate_KeepsHigherScore(t *testing.T) {
	results := &SearchResults{
		Hits: []SearchResult{
			{DocID: "d1", Score: 1.0, Fields: map[string]string{"domain": "example.com"}},
			{DocID: "d2", Score: 10.0, Fields: map[string]string{"domain": "example.com"}},
		},
		Total: 2,
	}

	deduped := results.Deduplicate("domain")
	if len(deduped.Hits) != 1 {
		t.Fatalf("expected 1 hit, got %d", len(deduped.Hits))
	}
	if deduped.Hits[0].Score != 10.0 {
		t.Errorf("expected score 10.0 (higher), got %f", deduped.Hits[0].Score)
	}
}

func TestDocument_Basic(t *testing.T) {
	doc := NewDocument("test-1")
	doc.AddField(NewTextField("title", "Hello World"))
	doc.AddField(NewKeywordField("status", "published"))

	if doc.ID != "test-1" {
		t.Errorf("expected ID test-1, got %s", doc.ID)
	}
	if len(doc.Fields) != 2 {
		t.Errorf("expected 2 fields, got %d", len(doc.Fields))
	}

	f, ok := doc.GetField("title")
	if !ok {
		t.Fatal("expected to find title field")
	}
	if f.Value != "Hello World" {
		t.Errorf("expected 'Hello World', got %q", f.Value)
	}
}

func TestDocument_FieldNames(t *testing.T) {
	doc := NewDocument("test")
	doc.AddField(NewTextField("a", "1"))
	doc.AddField(NewTextField("b", "2"))

	names := doc.FieldNames()
	if len(names) != 2 {
		t.Fatalf("expected 2 names, got %d", len(names))
	}
}

func TestDocument_ReplaceField(t *testing.T) {
	doc := NewDocument("test")
	doc.AddField(NewTextField("body", "original"))
	doc.AddField(NewTextField("body", "replaced"))

	f, _ := doc.GetField("body")
	if f.Value != "replaced" {
		t.Errorf("expected 'replaced', got %q", f.Value)
	}
	if len(doc.Fields) != 1 {
		t.Errorf("expected 1 field after replace, got %d", len(doc.Fields))
	}
}
