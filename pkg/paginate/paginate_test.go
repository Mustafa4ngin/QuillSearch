package paginate

import (
	"fmt"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

func makeTestResults(n int) *document.SearchResults {
	hits := make([]document.SearchResult, n)
	for i := 0; i < n; i++ {
		hits[i] = document.SearchResult{
			DocID:  fmt.Sprintf("doc%d", i+1),
			Score:  float64(n - i),
			Fields: map[string]string{"body": fmt.Sprintf("content %d", i+1)},
		}
	}
	return &document.SearchResults{Hits: hits, Total: n}
}

func TestPaginator_FirstPage(t *testing.T) {
	results := makeTestResults(25)
	p := NewPaginator(10, 1)
	page := p.Apply(results)

	if len(page.Hits) != 10 {
		t.Errorf("expected 10 hits, got %d", len(page.Hits))
	}
	if page.Page != 1 {
		t.Errorf("expected page 1, got %d", page.Page)
	}
	if page.TotalPages != 3 {
		t.Errorf("expected 3 total pages, got %d", page.TotalPages)
	}
	if !page.HasNext {
		t.Error("expected HasNext true")
	}
	if page.HasPrev {
		t.Error("expected HasPrev false")
	}
}

func TestPaginator_MiddlePage(t *testing.T) {
	results := makeTestResults(25)
	p := NewPaginator(10, 2)
	page := p.Apply(results)

	if len(page.Hits) != 10 {
		t.Errorf("expected 10 hits, got %d", len(page.Hits))
	}
	if page.Hits[0].DocID != "doc11" {
		t.Errorf("expected doc11 first on page 2, got %s", page.Hits[0].DocID)
	}
	if !page.HasNext {
		t.Error("expected HasNext true")
	}
	if !page.HasPrev {
		t.Error("expected HasPrev true")
	}
}

func TestPaginator_LastPage(t *testing.T) {
	results := makeTestResults(25)
	p := NewPaginator(10, 3)
	page := p.Apply(results)

	if len(page.Hits) != 5 {
		t.Errorf("expected 5 hits on last page, got %d", len(page.Hits))
	}
	if page.HasNext {
		t.Error("expected HasNext false")
	}
	if !page.HasPrev {
		t.Error("expected HasPrev true")
	}
}

func TestPaginator_PageBeyondTotal(t *testing.T) {
	results := makeTestResults(5)
	p := NewPaginator(10, 99)
	page := p.Apply(results)

	if len(page.Hits) != 5 {
		t.Errorf("expected 5 hits, got %d", len(page.Hits))
	}
	if page.Page != 1 {
		t.Errorf("expected page clamped to 1, got %d", page.Page)
	}
}

func TestPaginator_EmptyResults(t *testing.T) {
	results := makeTestResults(0)
	p := NewPaginator(10, 1)
	page := p.Apply(results)

	if len(page.Hits) != 0 {
		t.Errorf("expected 0 hits, got %d", len(page.Hits))
	}
	if page.TotalPages != 1 {
		t.Errorf("expected 1 total page, got %d", page.TotalPages)
	}
}

func TestPaginator_Defaults(t *testing.T) {
	p := NewPaginator(0, 0)
	if p.PageSize != 10 {
		t.Errorf("expected default page size 10, got %d", p.PageSize)
	}
	if p.Page != 1 {
		t.Errorf("expected default page 1, got %d", p.Page)
	}
}

func TestSearchCursor_FirstPage(t *testing.T) {
	results := makeTestResults(25)
	sc := NewSearchCursor(10)
	page := sc.FirstPage(results)

	if len(page.Hits) != 10 {
		t.Errorf("expected 10 hits, got %d", len(page.Hits))
	}
	if !page.HasMore {
		t.Error("expected HasMore true")
	}
	if page.NextCursor == "" {
		t.Error("expected non-empty NextCursor")
	}
	if page.PrevCursor != "" {
		t.Error("expected empty PrevCursor on first page")
	}
}

func TestSearchCursor_Navigation(t *testing.T) {
	results := makeTestResults(25)
	sc := NewSearchCursor(10)

	// First page
	page1 := sc.FirstPage(results)
	if len(page1.Hits) != 10 {
		t.Fatalf("expected 10 hits on page 1, got %d", len(page1.Hits))
	}

	// Second page
	page2, err := sc.NextPage(results, page1.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	if len(page2.Hits) != 10 {
		t.Errorf("expected 10 hits on page 2, got %d", len(page2.Hits))
	}
	if page2.Hits[0].DocID != "doc11" {
		t.Errorf("expected doc11 first on page 2, got %s", page2.Hits[0].DocID)
	}
	if page2.PrevCursor == "" {
		t.Error("expected non-empty PrevCursor")
	}

	// Third page (last)
	page3, err := sc.NextPage(results, page2.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	if len(page3.Hits) != 5 {
		t.Errorf("expected 5 hits on page 3, got %d", len(page3.Hits))
	}
	if page3.HasMore {
		t.Error("expected HasMore false on last page")
	}

	// Navigate back
	pagePrev, err := sc.PrevPage(results, page2.PrevCursor)
	if err != nil {
		t.Fatal(err)
	}
	if pagePrev.Hits[0].DocID != "doc1" {
		t.Errorf("expected doc1 on prev page, got %s", pagePrev.Hits[0].DocID)
	}
}

func TestSearchCursor_InvalidCursor(t *testing.T) {
	results := makeTestResults(10)
	sc := NewSearchCursor(5)

	_, err := sc.NextPage(results, "invalid-cursor")
	if err == nil {
		t.Error("expected error for invalid cursor")
	}
}

func TestSearchCursor_DefaultPageSize(t *testing.T) {
	sc := NewSearchCursor(0)
	if sc.pageSize != 10 {
		t.Errorf("expected default page size 10, got %d", sc.pageSize)
	}
}
