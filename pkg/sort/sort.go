package sort

import (
	gosort "sort"
	"strconv"
	"strings"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// SortField defines a field to sort by and its direction.
type SortField struct {
	Field     string
	Ascending bool
}

// NewSortField creates a sort field with the given name and direction.
func NewSortField(field string, ascending bool) SortField {
	return SortField{Field: field, Ascending: ascending}
}

// Asc creates an ascending sort field.
func Asc(field string) SortField {
	return SortField{Field: field, Ascending: true}
}

// Desc creates a descending sort field.
func Desc(field string) SortField {
	return SortField{Field: field, Ascending: false}
}

// ScoreDesc sorts by relevance score descending (default search order).
func ScoreDesc() SortField {
	return SortField{Field: "_score", Ascending: false}
}

// MultiSorter sorts SearchResults by multiple fields in priority order.
type MultiSorter struct {
	fields []SortField
}

// NewMultiSorter creates a new MultiSorter with the given sort fields.
// Fields are applied in priority order: first field is the primary sort,
// second field breaks ties, etc.
func NewMultiSorter(fields ...SortField) *MultiSorter {
	return &MultiSorter{fields: fields}
}

// Sort sorts the given search results in place.
func (ms *MultiSorter) Sort(results *document.SearchResults) {
	if results == nil || len(results.Hits) <= 1 {
		return
	}

	gosort.SliceStable(results.Hits, func(i, j int) bool {
		return ms.less(results.Hits[i], results.Hits[j])
	})
}

// SortHits sorts a slice of search results in place.
func (ms *MultiSorter) SortHits(hits []document.SearchResult) {
	if len(hits) <= 1 {
		return
	}

	gosort.SliceStable(hits, func(i, j int) bool {
		return ms.less(hits[i], hits[j])
	})
}

func (ms *MultiSorter) less(a, b document.SearchResult) bool {
	for _, sf := range ms.fields {
		cmp := compareByField(a, b, sf.Field)
		if cmp == 0 {
			continue
		}
		if sf.Ascending {
			return cmp < 0
		}
		return cmp > 0
	}
	return false
}

// compareByField compares two search results by a specific field.
// Returns -1 if a < b, 0 if equal, 1 if a > b.
func compareByField(a, b document.SearchResult, field string) int {
	if field == "_score" {
		return compareFloat(a.Score, b.Score)
	}
	if field == "_id" {
		return compareString(a.DocID, b.DocID)
	}

	va := a.Fields[field]
	vb := b.Fields[field]

	// Try numeric comparison first
	na, errA := strconv.ParseFloat(va, 64)
	nb, errB := strconv.ParseFloat(vb, 64)
	if errA == nil && errB == nil {
		return compareFloat(na, nb)
	}

	// Fall back to string comparison
	return compareString(va, vb)
}

func compareFloat(a, b float64) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func compareString(a, b string) int {
	return strings.Compare(a, b)
}
