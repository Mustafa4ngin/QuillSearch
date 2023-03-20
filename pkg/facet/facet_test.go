package facet

import (
	"testing"
)

func TestFacetCollector_Collect(t *testing.T) {
	fc := NewFacetCollector("category")
	fc.Collect(1, "electronics")
	fc.Collect(2, "electronics")
	fc.Collect(3, "books")
	fc.Collect(4, "electronics")
	fc.Collect(5, "books")
	fc.Collect(6, "clothing")

	result := fc.Results()
	if result.Field != "category" {
		t.Errorf("expected field 'category', got %q", result.Field)
	}
	if result.Total != 6 {
		t.Errorf("expected 6 total docs, got %d", result.Total)
	}
	if len(result.Values) != 3 {
		t.Fatalf("expected 3 unique values, got %d", len(result.Values))
	}
	// sorted by count desc: electronics(3), books(2), clothing(1)
	if result.Values[0].Value != "electronics" || result.Values[0].Count != 3 {
		t.Errorf("expected electronics:3, got %s:%d", result.Values[0].Value, result.Values[0].Count)
	}
	if result.Values[1].Value != "books" || result.Values[1].Count != 2 {
		t.Errorf("expected books:2, got %s:%d", result.Values[1].Value, result.Values[1].Count)
	}
}

func TestFacetCollector_EmptyResults(t *testing.T) {
	fc := NewFacetCollector("tag")
	result := fc.Results()
	if len(result.Values) != 0 {
		t.Errorf("expected 0 values, got %d", len(result.Values))
	}
	if result.Total != 0 {
		t.Errorf("expected 0 total, got %d", result.Total)
	}
}

func TestFacetCollector_Reset(t *testing.T) {
	fc := NewFacetCollector("status")
	fc.Collect(1, "active")
	fc.Collect(2, "inactive")
	fc.Reset()

	result := fc.Results()
	if len(result.Values) != 0 {
		t.Errorf("expected 0 values after reset, got %d", len(result.Values))
	}
}

func TestFacetResult_TopN(t *testing.T) {
	fc := NewFacetCollector("color")
	fc.Collect(1, "red")
	fc.Collect(2, "red")
	fc.Collect(3, "red")
	fc.Collect(4, "blue")
	fc.Collect(5, "blue")
	fc.Collect(6, "green")
	fc.Collect(7, "yellow")

	result := fc.Results()
	top2 := result.TopN(2)
	if len(top2) != 2 {
		t.Fatalf("expected 2 top values, got %d", len(top2))
	}
	if top2[0].Value != "red" {
		t.Errorf("expected top value 'red', got %q", top2[0].Value)
	}
	if top2[1].Value != "blue" {
		t.Errorf("expected second value 'blue', got %q", top2[1].Value)
	}
}

func TestFacetResult_TopN_MoreThanAvailable(t *testing.T) {
	fc := NewFacetCollector("size")
	fc.Collect(1, "small")
	fc.Collect(2, "large")

	result := fc.Results()
	topAll := result.TopN(10)
	if len(topAll) != 2 {
		t.Errorf("expected 2, got %d", len(topAll))
	}
}

func TestFacetResult_SortByValue(t *testing.T) {
	fc := NewFacetCollector("brand")
	fc.Collect(1, "charlie")
	fc.Collect(2, "alpha")
	fc.Collect(3, "bravo")

	result := fc.Results()
	result.SortByValue()
	if result.Values[0].Value != "alpha" {
		t.Errorf("expected first value 'alpha', got %q", result.Values[0].Value)
	}
	if result.Values[1].Value != "bravo" {
		t.Errorf("expected second value 'bravo', got %q", result.Values[1].Value)
	}
}

func TestFacetFilter_Match(t *testing.T) {
	ff := NewFacetFilter("category", "electronics")

	if !ff.Match(map[string]string{"category": "electronics", "brand": "acme"}) {
		t.Error("expected match for category=electronics")
	}
	if ff.Match(map[string]string{"category": "books"}) {
		t.Error("should not match category=books")
	}
	if ff.Match(map[string]string{"brand": "acme"}) {
		t.Error("should not match when field is missing")
	}
}

func TestFacetCollector_Field(t *testing.T) {
	fc := NewFacetCollector("type")
	if fc.Field() != "type" {
		t.Errorf("expected 'type', got %q", fc.Field())
	}
}

func TestFacetCollector_DuplicateDocID(t *testing.T) {
	fc := NewFacetCollector("tag")
	fc.Collect(1, "go")
	fc.Collect(1, "rust")
	fc.Collect(2, "go")

	result := fc.Results()
	if result.Total != 2 {
		t.Errorf("expected 2 unique docs, got %d", result.Total)
	}
	// go=2, rust=1
	found := make(map[string]int)
	for _, v := range result.Values {
		found[v.Value] = v.Count
	}
	if found["go"] != 2 {
		t.Errorf("expected go=2, got %d", found["go"])
	}
	if found["rust"] != 1 {
		t.Errorf("expected rust=1, got %d", found["rust"])
	}
}

func TestMultiFacetCollector(t *testing.T) {
	mfc := NewMultiFacetCollector("category", "color")

	mfc.Collect(1, map[string]string{"category": "electronics", "color": "black"})
	mfc.Collect(2, map[string]string{"category": "electronics", "color": "white"})
	mfc.Collect(3, map[string]string{"category": "books", "color": "black"})

	results := mfc.Results()

	catResult, ok := results["category"]
	if !ok {
		t.Fatal("missing category facet")
	}
	if catResult.Total != 3 {
		t.Errorf("expected 3 category docs, got %d", catResult.Total)
	}

	colorResult, ok := results["color"]
	if !ok {
		t.Fatal("missing color facet")
	}
	if colorResult.Total != 3 {
		t.Errorf("expected 3 color docs, got %d", colorResult.Total)
	}
}

func TestMultiFacetCollector_PartialFields(t *testing.T) {
	mfc := NewMultiFacetCollector("category", "brand")

	mfc.Collect(1, map[string]string{"category": "electronics"})
	mfc.Collect(2, map[string]string{"brand": "acme"})

	results := mfc.Results()
	if results["category"].Total != 1 {
		t.Errorf("expected 1 category doc, got %d", results["category"].Total)
	}
	if results["brand"].Total != 1 {
		t.Errorf("expected 1 brand doc, got %d", results["brand"].Total)
	}
}
