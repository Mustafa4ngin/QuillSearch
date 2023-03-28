package filter

import (
	"strconv"
	"strings"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// Filter is the interface for post-query result filters.
type Filter interface {
	Match(result document.SearchResult) bool
}

// Apply filters a slice of search results, returning only those that match.
func Apply(results []document.SearchResult, f Filter) []document.SearchResult {
	filtered := make([]document.SearchResult, 0, len(results))
	for _, r := range results {
		if f.Match(r) {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

// ApplyAll applies multiple filters (AND logic) to search results.
func ApplyAll(results []document.SearchResult, filters ...Filter) []document.SearchResult {
	for _, f := range filters {
		results = Apply(results, f)
	}
	return results
}

// TermFilter matches documents where a field contains a specific value.
type TermFilter struct {
	Field string
	Value string
}

// NewTermFilter creates a filter matching field == value.
func NewTermFilter(field, value string) *TermFilter {
	return &TermFilter{Field: field, Value: value}
}

func (f *TermFilter) Match(result document.SearchResult) bool {
	v, ok := result.Fields[f.Field]
	if !ok {
		return false
	}
	return strings.EqualFold(v, f.Value)
}

// RangeFilter matches documents where a numeric field value falls within [Min, Max].
type RangeFilter struct {
	Field        string
	Min          float64
	Max          float64
	MinInclusive bool
	MaxInclusive bool
}

// NewRangeFilter creates a filter for numeric range [min, max] (inclusive).
func NewRangeFilter(field string, min, max float64) *RangeFilter {
	return &RangeFilter{
		Field:        field,
		Min:          min,
		Max:          max,
		MinInclusive: true,
		MaxInclusive: true,
	}
}

// NewRangeFilterExclusive creates a filter for numeric range (min, max) (exclusive).
func NewRangeFilterExclusive(field string, min, max float64) *RangeFilter {
	return &RangeFilter{
		Field:        field,
		Min:          min,
		Max:          max,
		MinInclusive: false,
		MaxInclusive: false,
	}
}

func (f *RangeFilter) Match(result document.SearchResult) bool {
	v, ok := result.Fields[f.Field]
	if !ok {
		return false
	}
	val, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return false
	}

	if f.MinInclusive {
		if val < f.Min {
			return false
		}
	} else {
		if val <= f.Min {
			return false
		}
	}

	if f.MaxInclusive {
		if val > f.Max {
			return false
		}
	} else {
		if val >= f.Max {
			return false
		}
	}

	return true
}

// BoolFilter composes multiple filters with AND, OR, or NOT logic.
type BoolFilter struct {
	Must    []Filter // all must match (AND)
	Should  []Filter // at least one should match (OR)
	MustNot []Filter // none must match (NOT)
}

// NewBoolFilter creates an empty boolean filter.
func NewBoolFilter() *BoolFilter {
	return &BoolFilter{}
}

// AddMust adds a filter that must match (AND).
func (bf *BoolFilter) AddMust(f Filter) *BoolFilter {
	bf.Must = append(bf.Must, f)
	return bf
}

// AddShould adds a filter where at least one should match (OR).
func (bf *BoolFilter) AddShould(f Filter) *BoolFilter {
	bf.Should = append(bf.Should, f)
	return bf
}

// AddMustNot adds a filter that must not match (NOT).
func (bf *BoolFilter) AddMustNot(f Filter) *BoolFilter {
	bf.MustNot = append(bf.MustNot, f)
	return bf
}

func (bf *BoolFilter) Match(result document.SearchResult) bool {
	// All Must filters must match
	for _, f := range bf.Must {
		if !f.Match(result) {
			return false
		}
	}

	// At least one Should filter must match (if any are defined)
	if len(bf.Should) > 0 {
		matched := false
		for _, f := range bf.Should {
			if f.Match(result) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}

	// No MustNot filter should match
	for _, f := range bf.MustNot {
		if f.Match(result) {
			return false
		}
	}

	return true
}

// ExistsFilter matches documents where a specific field is present.
type ExistsFilter struct {
	Field string
}

// NewExistsFilter creates a filter that matches when a field exists.
func NewExistsFilter(field string) *ExistsFilter {
	return &ExistsFilter{Field: field}
}

func (f *ExistsFilter) Match(result document.SearchResult) bool {
	_, ok := result.Fields[f.Field]
	return ok
}

// PrefixFilter matches documents where a field value starts with a prefix.
type PrefixFilter struct {
	Field  string
	Prefix string
}

// NewPrefixFilter creates a filter matching field values starting with prefix.
func NewPrefixFilter(field, prefix string) *PrefixFilter {
	return &PrefixFilter{Field: field, Prefix: prefix}
}

func (f *PrefixFilter) Match(result document.SearchResult) bool {
	v, ok := result.Fields[f.Field]
	if !ok {
		return false
	}
	return strings.HasPrefix(strings.ToLower(v), strings.ToLower(f.Prefix))
}
