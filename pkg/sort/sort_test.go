package sort

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

func makeTestResults() *document.SearchResults {
	return &document.SearchResults{
		Hits: []document.SearchResult{
			{DocID: "d1", Score: 3.0, Fields: map[string]string{"title": "Banana", "price": "10"}},
			{DocID: "d2", Score: 5.0, Fields: map[string]string{"title": "Apple", "price": "30"}},
			{DocID: "d3", Score: 1.0, Fields: map[string]string{"title": "Cherry", "price": "20"}},
			{DocID: "d4", Score: 5.0, Fields: map[string]string{"title": "Date", "price": "20"}},
		},
		Total: 4,
	}
}

func TestMultiSorter_SortByScoreDesc(t *testing.T) {
	results := makeTestResults()
	ms := NewMultiSorter(ScoreDesc())
	ms.Sort(results)

	if results.Hits[0].DocID != "d2" && results.Hits[0].DocID != "d4" {
		t.Errorf("expected d2 or d4 first (score 5.0), got %s", results.Hits[0].DocID)
	}
	if results.Hits[len(results.Hits)-1].DocID != "d3" {
		t.Errorf("expected d3 last (score 1.0), got %s", results.Hits[len(results.Hits)-1].DocID)
	}
}

func TestMultiSorter_SortByFieldAsc(t *testing.T) {
	results := makeTestResults()
	ms := NewMultiSorter(Asc("title"))
	ms.Sort(results)

	if results.Hits[0].Fields["title"] != "Apple" {
		t.Errorf("expected Apple first, got %s", results.Hits[0].Fields["title"])
	}
	if results.Hits[1].Fields["title"] != "Banana" {
		t.Errorf("expected Banana second, got %s", results.Hits[1].Fields["title"])
	}
}

func TestMultiSorter_SortByFieldDesc(t *testing.T) {
	results := makeTestResults()
	ms := NewMultiSorter(Desc("title"))
	ms.Sort(results)

	if results.Hits[0].Fields["title"] != "Date" {
		t.Errorf("expected Date first, got %s", results.Hits[0].Fields["title"])
	}
}

func TestMultiSorter_SortByNumericField(t *testing.T) {
	results := makeTestResults()
	ms := NewMultiSorter(Asc("price"))
	ms.Sort(results)

	if results.Hits[0].Fields["price"] != "10" {
		t.Errorf("expected price=10 first, got %s", results.Hits[0].Fields["price"])
	}
	if results.Hits[len(results.Hits)-1].Fields["price"] != "30" {
		t.Errorf("expected price=30 last, got %s", results.Hits[len(results.Hits)-1].Fields["price"])
	}
}

func TestMultiSorter_MultipleSortFields(t *testing.T) {
	results := makeTestResults()
	// Sort by score desc, then by title asc (to break ties)
	ms := NewMultiSorter(ScoreDesc(), Asc("title"))
	ms.Sort(results)

	// d2 and d4 both have score 5.0; d2 (Apple) should come before d4 (Date)
	if results.Hits[0].DocID != "d2" {
		t.Errorf("expected d2 first (score 5.0, title Apple), got %s", results.Hits[0].DocID)
	}
	if results.Hits[1].DocID != "d4" {
		t.Errorf("expected d4 second (score 5.0, title Date), got %s", results.Hits[1].DocID)
	}
}

func TestMultiSorter_SortByDocID(t *testing.T) {
	results := makeTestResults()
	ms := NewMultiSorter(Asc("_id"))
	ms.Sort(results)

	if results.Hits[0].DocID != "d1" {
		t.Errorf("expected d1 first, got %s", results.Hits[0].DocID)
	}
}

func TestMultiSorter_EmptyResults(t *testing.T) {
	results := &document.SearchResults{Hits: nil}
	ms := NewMultiSorter(ScoreDesc())
	ms.Sort(results) // should not panic
}

func TestMultiSorter_SingleResult(t *testing.T) {
	results := &document.SearchResults{
		Hits: []document.SearchResult{
			{DocID: "d1", Score: 1.0},
		},
	}
	ms := NewMultiSorter(ScoreDesc())
	ms.Sort(results)
	if results.Hits[0].DocID != "d1" {
		t.Errorf("expected d1, got %s", results.Hits[0].DocID)
	}
}

func TestSortHits(t *testing.T) {
	hits := []document.SearchResult{
		{DocID: "b", Score: 1.0},
		{DocID: "a", Score: 2.0},
	}
	ms := NewMultiSorter(Asc("_id"))
	ms.SortHits(hits)
	if hits[0].DocID != "a" {
		t.Errorf("expected a first, got %s", hits[0].DocID)
	}
}

func TestNewSortField(t *testing.T) {
	sf := NewSortField("name", true)
	if sf.Field != "name" || !sf.Ascending {
		t.Error("NewSortField fields incorrect")
	}
}
