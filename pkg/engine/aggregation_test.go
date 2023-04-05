package engine

import (
	"math"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

func makeAggTestResults() []document.SearchResult {
	return []document.SearchResult{
		{DocID: "d1", Score: 5.0, Fields: map[string]string{"price": "100", "category": "electronics"}},
		{DocID: "d2", Score: 4.0, Fields: map[string]string{"price": "200", "category": "electronics"}},
		{DocID: "d3", Score: 3.0, Fields: map[string]string{"price": "50", "category": "books"}},
		{DocID: "d4", Score: 2.0, Fields: map[string]string{"price": "75", "category": "clothing"}},
		{DocID: "d5", Score: 1.0, Fields: map[string]string{"price": "300", "category": "electronics"}},
	}
}

func TestCountAgg(t *testing.T) {
	results := makeAggTestResults()
	agg := NewCountAgg("total_count")

	if agg.Name() != "total_count" {
		t.Errorf("expected name 'total_count', got %q", agg.Name())
	}

	val := agg.Compute(results)
	if val != 5 {
		t.Errorf("expected count 5, got %f", val)
	}
}

func TestCountAgg_Empty(t *testing.T) {
	agg := NewCountAgg("count")
	val := agg.Compute(nil)
	if val != 0 {
		t.Errorf("expected count 0, got %f", val)
	}
}

func TestSumAgg(t *testing.T) {
	results := makeAggTestResults()
	agg := NewSumAgg("total_price", "price")

	val := agg.Compute(results)
	if math.Abs(val-725) > 0.001 {
		t.Errorf("expected sum 725, got %f", val)
	}
}

func TestSumAgg_InvalidValues(t *testing.T) {
	results := []document.SearchResult{
		{Fields: map[string]string{"price": "100"}},
		{Fields: map[string]string{"price": "invalid"}},
		{Fields: map[string]string{"price": "50"}},
	}
	agg := NewSumAgg("sum", "price")
	val := agg.Compute(results)
	if math.Abs(val-150) > 0.001 {
		t.Errorf("expected sum 150 (skipping invalid), got %f", val)
	}
}

func TestAvgAgg(t *testing.T) {
	results := makeAggTestResults()
	agg := NewAvgAgg("avg_price", "price")

	val := agg.Compute(results)
	expected := 725.0 / 5.0
	if math.Abs(val-expected) > 0.001 {
		t.Errorf("expected avg %f, got %f", expected, val)
	}
}

func TestAvgAgg_Empty(t *testing.T) {
	agg := NewAvgAgg("avg", "price")
	val := agg.Compute(nil)
	if val != 0 {
		t.Errorf("expected 0 for empty, got %f", val)
	}
}

func TestMinAgg(t *testing.T) {
	results := makeAggTestResults()
	agg := NewMinAgg("min_price", "price")

	val := agg.Compute(results)
	if math.Abs(val-50) > 0.001 {
		t.Errorf("expected min 50, got %f", val)
	}
}

func TestMinAgg_Empty(t *testing.T) {
	agg := NewMinAgg("min", "price")
	val := agg.Compute(nil)
	if val != 0 {
		t.Errorf("expected 0 for empty, got %f", val)
	}
}

func TestMaxAgg(t *testing.T) {
	results := makeAggTestResults()
	agg := NewMaxAgg("max_price", "price")

	val := agg.Compute(results)
	if math.Abs(val-300) > 0.001 {
		t.Errorf("expected max 300, got %f", val)
	}
}

func TestMaxAgg_Empty(t *testing.T) {
	agg := NewMaxAgg("max", "price")
	val := agg.Compute(nil)
	if val != 0 {
		t.Errorf("expected 0 for empty, got %f", val)
	}
}

func TestValueCountAgg(t *testing.T) {
	results := []document.SearchResult{
		{Fields: map[string]string{"brand": "Acme"}},
		{Fields: map[string]string{"brand": ""}},
		{Fields: map[string]string{}},
		{Fields: map[string]string{"brand": "Beta"}},
	}
	agg := NewValueCountAgg("brand_count", "brand")

	val := agg.Compute(results)
	if val != 2 {
		t.Errorf("expected 2 non-empty brand values, got %f", val)
	}
}

func TestRunAggregations(t *testing.T) {
	results := makeAggTestResults()
	aggResults := RunAggregations(results,
		NewCountAgg("count"),
		NewSumAgg("sum_price", "price"),
		NewAvgAgg("avg_price", "price"),
		NewMinAgg("min_price", "price"),
		NewMaxAgg("max_price", "price"),
	)

	if len(aggResults) != 5 {
		t.Fatalf("expected 5 aggregation results, got %d", len(aggResults))
	}

	// Verify each
	expected := map[string]float64{
		"count":     5,
		"sum_price": 725,
		"avg_price": 145,
		"min_price": 50,
		"max_price": 300,
	}

	for _, ar := range aggResults {
		exp, ok := expected[ar.Name]
		if !ok {
			t.Errorf("unexpected aggregation %q", ar.Name)
			continue
		}
		if math.Abs(ar.Value-exp) > 0.001 {
			t.Errorf("aggregation %q: expected %f, got %f", ar.Name, exp, ar.Value)
		}
	}
}

func TestRunAggregations_Empty(t *testing.T) {
	aggResults := RunAggregations(nil, NewCountAgg("count"))
	if len(aggResults) != 1 {
		t.Fatalf("expected 1 result, got %d", len(aggResults))
	}
	if aggResults[0].Value != 0 {
		t.Errorf("expected count 0, got %f", aggResults[0].Value)
	}
}

func TestSumAgg_MissingField(t *testing.T) {
	results := []document.SearchResult{
		{Fields: map[string]string{"name": "test"}},
	}
	agg := NewSumAgg("sum", "price")
	val := agg.Compute(results)
	if val != 0 {
		t.Errorf("expected 0 for missing field, got %f", val)
	}
}
