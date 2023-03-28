package filter

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

func makeResults() []document.SearchResult {
	return []document.SearchResult{
		{DocID: "d1", Score: 5.0, Fields: map[string]string{"category": "electronics", "price": "100", "brand": "Acme"}},
		{DocID: "d2", Score: 4.0, Fields: map[string]string{"category": "books", "price": "20", "brand": "Penguin"}},
		{DocID: "d3", Score: 3.0, Fields: map[string]string{"category": "electronics", "price": "200", "brand": "BetaCorp"}},
		{DocID: "d4", Score: 2.0, Fields: map[string]string{"category": "clothing", "price": "50"}},
		{DocID: "d5", Score: 1.0, Fields: map[string]string{"category": "books", "price": "30", "brand": "Oxford"}},
	}
}

func TestTermFilter(t *testing.T) {
	results := makeResults()
	f := NewTermFilter("category", "electronics")
	filtered := Apply(results, f)

	if len(filtered) != 2 {
		t.Fatalf("expected 2 electronics, got %d", len(filtered))
	}
}

func TestTermFilter_CaseInsensitive(t *testing.T) {
	results := makeResults()
	f := NewTermFilter("category", "BOOKS")
	filtered := Apply(results, f)
	if len(filtered) != 2 {
		t.Errorf("expected 2 books (case-insensitive), got %d", len(filtered))
	}
}

func TestTermFilter_NoMatch(t *testing.T) {
	results := makeResults()
	f := NewTermFilter("category", "toys")
	filtered := Apply(results, f)
	if len(filtered) != 0 {
		t.Errorf("expected 0 results, got %d", len(filtered))
	}
}

func TestRangeFilter(t *testing.T) {
	results := makeResults()
	f := NewRangeFilter("price", 20, 100)
	filtered := Apply(results, f)

	if len(filtered) != 4 {
		t.Fatalf("expected 4 results for price [20, 100], got %d", len(filtered))
	}
}

func TestRangeFilter_Exclusive(t *testing.T) {
	results := makeResults()
	f := NewRangeFilterExclusive("price", 20, 100)
	filtered := Apply(results, f)

	// Only 50 and 30 are strictly between 20 and 100
	if len(filtered) != 2 {
		t.Fatalf("expected 2 results for price (20, 100), got %d", len(filtered))
	}
}

func TestRangeFilter_MissingField(t *testing.T) {
	result := document.SearchResult{DocID: "x", Fields: map[string]string{}}
	f := NewRangeFilter("price", 0, 100)
	if f.Match(result) {
		t.Error("expected no match for missing field")
	}
}

func TestBoolFilter_Must(t *testing.T) {
	results := makeResults()
	bf := NewBoolFilter().
		AddMust(NewTermFilter("category", "electronics")).
		AddMust(NewRangeFilter("price", 0, 150))

	filtered := Apply(results, bf)
	if len(filtered) != 1 {
		t.Fatalf("expected 1 result (electronics, price <= 150), got %d", len(filtered))
	}
	if filtered[0].DocID != "d1" {
		t.Errorf("expected d1, got %s", filtered[0].DocID)
	}
}

func TestBoolFilter_Should(t *testing.T) {
	results := makeResults()
	bf := NewBoolFilter().
		AddShould(NewTermFilter("category", "books")).
		AddShould(NewTermFilter("category", "clothing"))

	filtered := Apply(results, bf)
	if len(filtered) != 3 {
		t.Fatalf("expected 3 results (books or clothing), got %d", len(filtered))
	}
}

func TestBoolFilter_MustNot(t *testing.T) {
	results := makeResults()
	bf := NewBoolFilter().
		AddMustNot(NewTermFilter("category", "electronics"))

	filtered := Apply(results, bf)
	if len(filtered) != 3 {
		t.Fatalf("expected 3 results (not electronics), got %d", len(filtered))
	}
}

func TestBoolFilter_Combined(t *testing.T) {
	results := makeResults()
	bf := NewBoolFilter().
		AddMust(NewRangeFilter("price", 10, 100)).
		AddMustNot(NewTermFilter("category", "clothing"))

	filtered := Apply(results, bf)
	// price [10,100] = d1(100), d2(20), d4(50), d5(30); minus clothing(d4) = 3
	if len(filtered) != 3 {
		t.Fatalf("expected 3 results, got %d", len(filtered))
	}
}

func TestExistsFilter(t *testing.T) {
	results := makeResults()
	f := NewExistsFilter("brand")
	filtered := Apply(results, f)

	// d4 has no brand field
	if len(filtered) != 4 {
		t.Fatalf("expected 4 results with brand, got %d", len(filtered))
	}
}

func TestPrefixFilter(t *testing.T) {
	results := makeResults()
	f := NewPrefixFilter("brand", "ac")
	filtered := Apply(results, f)
	if len(filtered) != 1 || filtered[0].DocID != "d1" {
		t.Errorf("expected 1 result with brand starting with 'ac', got %d", len(filtered))
	}
}

func TestApplyAll(t *testing.T) {
	results := makeResults()
	filtered := ApplyAll(results,
		NewTermFilter("category", "books"),
		NewRangeFilter("price", 25, 100),
	)
	// books: d2(20), d5(30); price [25,100]: only d5(30)
	if len(filtered) != 1 || filtered[0].DocID != "d5" {
		t.Errorf("expected d5, got %v", filtered)
	}
}
