package analyzer

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

func TestEdgeNGramFilter_Front(t *testing.T) {
	f := NewEdgeNGramFilter(1, 4)
	tokens := []document.Token{
		{Term: "search", Position: 0},
	}

	result := f.Filter(tokens)
	if len(result) != 4 {
		t.Fatalf("expected 4 edge n-grams, got %d", len(result))
	}

	expected := []string{"s", "se", "sea", "sear"}
	for i, exp := range expected {
		if result[i].Term != exp {
			t.Errorf("edge ngram[%d] = %q, want %q", i, result[i].Term, exp)
		}
		if result[i].Position != 0 {
			t.Errorf("expected position 0, got %d", result[i].Position)
		}
	}
}

func TestEdgeNGramFilter_ShortTerm(t *testing.T) {
	f := NewEdgeNGramFilter(1, 10)
	tokens := []document.Token{
		{Term: "hi", Position: 0},
	}

	result := f.Filter(tokens)
	if len(result) != 2 {
		t.Fatalf("expected 2 edge n-grams for 'hi', got %d", len(result))
	}
	if result[0].Term != "h" || result[1].Term != "hi" {
		t.Errorf("unexpected n-grams: %v", result)
	}
}

func TestEdgeNGramFilter_MinEqualsMax(t *testing.T) {
	f := NewEdgeNGramFilter(3, 3)
	tokens := []document.Token{
		{Term: "hello", Position: 0},
	}

	result := f.Filter(tokens)
	if len(result) != 1 {
		t.Fatalf("expected 1 edge n-gram, got %d", len(result))
	}
	if result[0].Term != "hel" {
		t.Errorf("expected 'hel', got %q", result[0].Term)
	}
}

func TestEdgeNGramFilter_MultipleTokens(t *testing.T) {
	f := NewEdgeNGramFilter(1, 2)
	tokens := []document.Token{
		{Term: "ab", Position: 0},
		{Term: "cd", Position: 1},
	}

	result := f.Filter(tokens)
	if len(result) != 4 {
		t.Fatalf("expected 4 edge n-grams, got %d", len(result))
	}
}

func TestBackEdgeNGramFilter(t *testing.T) {
	f := NewBackEdgeNGramFilter(1, 3)
	tokens := []document.Token{
		{Term: "search", Position: 0},
	}

	result := f.Filter(tokens)
	if len(result) != 3 {
		t.Fatalf("expected 3 back edge n-grams, got %d", len(result))
	}

	expected := []string{"h", "ch", "rch"}
	for i, exp := range expected {
		if result[i].Term != exp {
			t.Errorf("back edge ngram[%d] = %q, want %q", i, result[i].Term, exp)
		}
	}
}

func TestEdgeNGrams_Standalone(t *testing.T) {
	result := EdgeNGrams("hello", 1, 3)
	if len(result) != 3 {
		t.Fatalf("expected 3 edge n-grams, got %d", len(result))
	}
	expected := []string{"h", "he", "hel"}
	for i, exp := range expected {
		if result[i] != exp {
			t.Errorf("EdgeNGrams[%d] = %q, want %q", i, result[i], exp)
		}
	}
}

func TestEdgeNGrams_Empty(t *testing.T) {
	result := EdgeNGrams("", 1, 3)
	if len(result) != 0 {
		t.Errorf("expected 0 for empty string, got %d", len(result))
	}
}

func TestEdgeNGramFilter_InvalidBounds(t *testing.T) {
	f := NewEdgeNGramFilter(0, -1)
	if f.MinGram != 1 || f.MaxGram != 1 {
		t.Errorf("expected corrected bounds 1/1, got %d/%d", f.MinGram, f.MaxGram)
	}
}
