package engine

import (
	"math"
	"strconv"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// Aggregation defines the interface for aggregation functions over search results.
type Aggregation interface {
	// Name returns the aggregation name.
	Name() string
	// Compute processes the search results and returns the aggregated value.
	Compute(results []document.SearchResult) float64
}

// AggregationResult holds the result of an aggregation computation.
type AggregationResult struct {
	Name  string
	Value float64
}

// RunAggregations executes multiple aggregations over search results.
func RunAggregations(results []document.SearchResult, aggs ...Aggregation) []AggregationResult {
	out := make([]AggregationResult, len(aggs))
	for i, agg := range aggs {
		out[i] = AggregationResult{
			Name:  agg.Name(),
			Value: agg.Compute(results),
		}
	}
	return out
}

// CountAgg counts the number of results.
type CountAgg struct {
	label string
}

// NewCountAgg creates a count aggregation.
func NewCountAgg(name string) *CountAgg {
	return &CountAgg{label: name}
}

func (a *CountAgg) Name() string { return a.label }

func (a *CountAgg) Compute(results []document.SearchResult) float64 {
	return float64(len(results))
}

// SumAgg computes the sum of a numeric field across results.
type SumAgg struct {
	label string
	field string
}

// NewSumAgg creates a sum aggregation for the given field.
func NewSumAgg(name, field string) *SumAgg {
	return &SumAgg{label: name, field: field}
}

func (a *SumAgg) Name() string { return a.label }

func (a *SumAgg) Compute(results []document.SearchResult) float64 {
	sum := 0.0
	for _, r := range results {
		val, err := strconv.ParseFloat(r.Fields[a.field], 64)
		if err == nil {
			sum += val
		}
	}
	return sum
}

// AvgAgg computes the average of a numeric field across results.
type AvgAgg struct {
	label string
	field string
}

// NewAvgAgg creates an average aggregation for the given field.
func NewAvgAgg(name, field string) *AvgAgg {
	return &AvgAgg{label: name, field: field}
}

func (a *AvgAgg) Name() string { return a.label }

func (a *AvgAgg) Compute(results []document.SearchResult) float64 {
	sum := 0.0
	count := 0
	for _, r := range results {
		val, err := strconv.ParseFloat(r.Fields[a.field], 64)
		if err == nil {
			sum += val
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

// MinAgg computes the minimum value of a numeric field.
type MinAgg struct {
	label string
	field string
}

// NewMinAgg creates a min aggregation for the given field.
func NewMinAgg(name, field string) *MinAgg {
	return &MinAgg{label: name, field: field}
}

func (a *MinAgg) Name() string { return a.label }

func (a *MinAgg) Compute(results []document.SearchResult) float64 {
	minVal := math.Inf(1)
	found := false
	for _, r := range results {
		val, err := strconv.ParseFloat(r.Fields[a.field], 64)
		if err == nil {
			if val < minVal {
				minVal = val
			}
			found = true
		}
	}
	if !found {
		return 0
	}
	return minVal
}

// MaxAgg computes the maximum value of a numeric field.
type MaxAgg struct {
	label string
	field string
}

// NewMaxAgg creates a max aggregation for the given field.
func NewMaxAgg(name, field string) *MaxAgg {
	return &MaxAgg{label: name, field: field}
}

func (a *MaxAgg) Name() string { return a.label }

func (a *MaxAgg) Compute(results []document.SearchResult) float64 {
	maxVal := math.Inf(-1)
	found := false
	for _, r := range results {
		val, err := strconv.ParseFloat(r.Fields[a.field], 64)
		if err == nil {
			if val > maxVal {
				maxVal = val
			}
			found = true
		}
	}
	if !found {
		return 0
	}
	return maxVal
}

// ValueCountAgg counts the number of results that have a non-empty value
// for the specified field.
type ValueCountAgg struct {
	label string
	field string
}

// NewValueCountAgg creates a value count aggregation.
func NewValueCountAgg(name, field string) *ValueCountAgg {
	return &ValueCountAgg{label: name, field: field}
}

func (a *ValueCountAgg) Name() string { return a.label }

func (a *ValueCountAgg) Compute(results []document.SearchResult) float64 {
	count := 0
	for _, r := range results {
		if v, ok := r.Fields[a.field]; ok && v != "" {
			count++
		}
	}
	return float64(count)
}
