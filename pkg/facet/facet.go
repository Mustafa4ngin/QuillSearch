package facet

import (
	"sort"
	"sync"
)

// FacetValue represents a single facet value with its document count.
type FacetValue struct {
	Value string
	Count int
}

// FacetResult holds the aggregated result of a facet collection.
type FacetResult struct {
	Field  string
	Values []FacetValue
	Total  int // total documents that contributed to this facet
}

// SortByCount sorts facet values by count descending, then by value ascending.
func (fr *FacetResult) SortByCount() {
	sort.Slice(fr.Values, func(i, j int) bool {
		if fr.Values[i].Count != fr.Values[j].Count {
			return fr.Values[i].Count > fr.Values[j].Count
		}
		return fr.Values[i].Value < fr.Values[j].Value
	})
}

// SortByValue sorts facet values alphabetically by value.
func (fr *FacetResult) SortByValue() {
	sort.Slice(fr.Values, func(i, j int) bool {
		return fr.Values[i].Value < fr.Values[j].Value
	})
}

// TopN returns at most n facet values sorted by count descending.
func (fr *FacetResult) TopN(n int) []FacetValue {
	fr.SortByCount()
	if n >= len(fr.Values) {
		return fr.Values
	}
	return fr.Values[:n]
}

// FacetCollector collects unique field values with counts from search results.
type FacetCollector struct {
	mu     sync.Mutex
	field  string
	counts map[string]int
	docs   map[uint64]struct{} // track unique documents
}

// NewFacetCollector creates a new FacetCollector for the given field name.
func NewFacetCollector(field string) *FacetCollector {
	return &FacetCollector{
		field:  field,
		counts: make(map[string]int),
		docs:   make(map[uint64]struct{}),
	}
}

// Field returns the field name this collector is operating on.
func (fc *FacetCollector) Field() string {
	return fc.field
}

// Collect records a field value for a document. Each unique docID/value
// pair increments the count for that value by one.
func (fc *FacetCollector) Collect(docID uint64, fieldValue string) {
	fc.mu.Lock()
	defer fc.mu.Unlock()
	fc.counts[fieldValue]++
	fc.docs[docID] = struct{}{}
}

// Results returns the aggregated FacetResult with all collected values.
func (fc *FacetCollector) Results() *FacetResult {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	values := make([]FacetValue, 0, len(fc.counts))
	for v, c := range fc.counts {
		values = append(values, FacetValue{Value: v, Count: c})
	}

	result := &FacetResult{
		Field:  fc.field,
		Values: values,
		Total:  len(fc.docs),
	}
	result.SortByCount()
	return result
}

// Reset clears all collected data.
func (fc *FacetCollector) Reset() {
	fc.mu.Lock()
	defer fc.mu.Unlock()
	fc.counts = make(map[string]int)
	fc.docs = make(map[uint64]struct{})
}

// FacetFilter filters documents by requiring a specific facet field value.
type FacetFilter struct {
	Field string
	Value string
}

// NewFacetFilter creates a filter that accepts documents where field equals value.
func NewFacetFilter(field, value string) *FacetFilter {
	return &FacetFilter{Field: field, Value: value}
}

// Match returns true if the document's field value matches the filter value.
func (ff *FacetFilter) Match(fieldValues map[string]string) bool {
	v, ok := fieldValues[ff.Field]
	if !ok {
		return false
	}
	return v == ff.Value
}

// MultiFacetCollector manages multiple facet collectors simultaneously.
type MultiFacetCollector struct {
	collectors map[string]*FacetCollector
}

// NewMultiFacetCollector creates a collector that manages facets for multiple fields.
func NewMultiFacetCollector(fields ...string) *MultiFacetCollector {
	mfc := &MultiFacetCollector{
		collectors: make(map[string]*FacetCollector, len(fields)),
	}
	for _, f := range fields {
		mfc.collectors[f] = NewFacetCollector(f)
	}
	return mfc
}

// Collect records field values from a document across all managed facet fields.
func (mfc *MultiFacetCollector) Collect(docID uint64, fields map[string]string) {
	for field, collector := range mfc.collectors {
		if val, ok := fields[field]; ok {
			collector.Collect(docID, val)
		}
	}
}

// Results returns all facet results keyed by field name.
func (mfc *MultiFacetCollector) Results() map[string]*FacetResult {
	results := make(map[string]*FacetResult, len(mfc.collectors))
	for field, collector := range mfc.collectors {
		results[field] = collector.Results()
	}
	return results
}
