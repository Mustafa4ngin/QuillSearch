package engine

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

func makeGroupTestResults() *document.SearchResults {
	return &document.SearchResults{
		Hits: []document.SearchResult{
			{DocID: "d1", Score: 5.0, Fields: map[string]string{"category": "electronics", "brand": "Acme"}},
			{DocID: "d2", Score: 4.5, Fields: map[string]string{"category": "electronics", "brand": "Beta"}},
			{DocID: "d3", Score: 4.0, Fields: map[string]string{"category": "books", "brand": "Oxford"}},
			{DocID: "d4", Score: 3.5, Fields: map[string]string{"category": "electronics", "brand": "Gamma"}},
			{DocID: "d5", Score: 3.0, Fields: map[string]string{"category": "books", "brand": "Penguin"}},
			{DocID: "d6", Score: 2.5, Fields: map[string]string{"category": "clothing", "brand": "Delta"}},
			{DocID: "d7", Score: 2.0, Fields: map[string]string{"category": "electronics", "brand": "Epsilon"}},
		},
		Total: 7,
	}
}

func TestGroupBy_Basic(t *testing.T) {
	results := makeGroupTestResults()
	g := NewGroupBy("category", 2)
	grouped := g.Apply(results)

	if grouped.GroupCount() != 3 {
		t.Fatalf("expected 3 groups, got %d", grouped.GroupCount())
	}
	if grouped.Total != 7 {
		t.Errorf("expected total 7, got %d", grouped.Total)
	}
}

func TestGroupBy_MaxPerGroup(t *testing.T) {
	results := makeGroupTestResults()
	g := NewGroupBy("category", 2)
	grouped := g.Apply(results)

	for _, group := range grouped.Groups {
		if len(group.Hits) > 2 {
			t.Errorf("group %q has %d hits, expected max 2", group.Key, len(group.Hits))
		}
	}

	// Electronics group should have total 4 but only 2 returned
	for _, group := range grouped.Groups {
		if group.Key == "electronics" {
			if group.Total != 4 {
				t.Errorf("expected electronics total 4, got %d", group.Total)
			}
			if len(group.Hits) != 2 {
				t.Errorf("expected 2 hits for electronics, got %d", len(group.Hits))
			}
		}
	}
}

func TestGroupBy_SortedByScore(t *testing.T) {
	results := makeGroupTestResults()
	g := NewGroupBy("category", 10)
	grouped := g.Apply(results)

	for _, group := range grouped.Groups {
		for i := 1; i < len(group.Hits); i++ {
			if group.Hits[i].Score > group.Hits[i-1].Score {
				t.Errorf("group %q not sorted by score", group.Key)
			}
		}
	}
}

func TestGroupBy_SortGroupsBySize(t *testing.T) {
	results := makeGroupTestResults()
	g := NewGroupBy("category", 10)
	grouped := g.Apply(results)
	grouped.SortGroupsBySize()

	if grouped.Groups[0].Key != "electronics" {
		t.Errorf("expected electronics first (most docs), got %q", grouped.Groups[0].Key)
	}
}

func TestGroupBy_SortGroupsByKey(t *testing.T) {
	results := makeGroupTestResults()
	g := NewGroupBy("category", 10)
	grouped := g.Apply(results)
	grouped.SortGroupsByKey()

	if grouped.Groups[0].Key != "books" {
		t.Errorf("expected books first (alphabetically), got %q", grouped.Groups[0].Key)
	}
}

func TestGroupBy_EmptyResults(t *testing.T) {
	results := &document.SearchResults{Hits: nil}
	g := NewGroupBy("category", 3)
	grouped := g.Apply(results)

	if grouped.GroupCount() != 0 {
		t.Errorf("expected 0 groups, got %d", grouped.GroupCount())
	}
}

func TestGroupBy_NilResults(t *testing.T) {
	g := NewGroupBy("category", 3)
	grouped := g.Apply(nil)
	if grouped.GroupCount() != 0 {
		t.Errorf("expected 0 groups, got %d", grouped.GroupCount())
	}
}

func TestGroupBy_DefaultMaxPerGroup(t *testing.T) {
	g := NewGroupBy("category", 0)
	if g.MaxPerGroup != 3 {
		t.Errorf("expected default max 3, got %d", g.MaxPerGroup)
	}
}

func TestGroupBy_SingleGroup(t *testing.T) {
	results := &document.SearchResults{
		Hits: []document.SearchResult{
			{DocID: "d1", Score: 5.0, Fields: map[string]string{"type": "article"}},
			{DocID: "d2", Score: 3.0, Fields: map[string]string{"type": "article"}},
		},
		Total: 2,
	}
	g := NewGroupBy("type", 10)
	grouped := g.Apply(results)

	if grouped.GroupCount() != 1 {
		t.Errorf("expected 1 group, got %d", grouped.GroupCount())
	}
	if grouped.Groups[0].Total != 2 {
		t.Errorf("expected 2 total in group, got %d", grouped.Groups[0].Total)
	}
}
