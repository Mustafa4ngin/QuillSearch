package analyzer

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

func TestSoundex(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"Robert", "R163"},
		{"Rupert", "R163"},
		{"Ashcraft", "A261"},
		{"Tymczak", "T522"},
		{"Smith", "S530"},
		{"Smythe", "S530"},
		{"", ""},
		{"A", "A000"},
		{"Lee", "L000"},
	}

	for _, tt := range tests {
		got := Soundex(tt.input)
		if got != tt.want {
			t.Errorf("Soundex(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestSoundex_SimilarNames(t *testing.T) {
	// Names that sound similar should have the same Soundex code
	if Soundex("Robert") != Soundex("Rupert") {
		t.Error("Robert and Rupert should have same Soundex")
	}
	if Soundex("Smith") != Soundex("Smythe") {
		t.Error("Smith and Smythe should have same Soundex")
	}
}

func TestSoundexFilter_Expand(t *testing.T) {
	filter := NewSoundexFilter()
	tokens := []document.Token{
		{Term: "Robert", Position: 0},
		{Term: "Smith", Position: 1},
	}

	result := filter.Filter(tokens)
	if len(result) != 4 {
		t.Fatalf("expected 4 tokens (2 originals + 2 codes), got %d", len(result))
	}
	if result[0].Term != "Robert" {
		t.Errorf("expected original 'Robert', got %q", result[0].Term)
	}
	if result[1].Term != "R163" {
		t.Errorf("expected Soundex 'R163', got %q", result[1].Term)
	}
	if result[1].Position != 0 {
		t.Errorf("expected Soundex at position 0, got %d", result[1].Position)
	}
}

func TestSoundexFilter_Replace(t *testing.T) {
	filter := NewSoundexReplaceFilter()
	tokens := []document.Token{
		{Term: "Robert", Position: 0},
	}

	result := filter.Filter(tokens)
	if len(result) != 1 {
		t.Fatalf("expected 1 token, got %d", len(result))
	}
	if result[0].Term != "R163" {
		t.Errorf("expected 'R163', got %q", result[0].Term)
	}
}

func TestSoundexFilter_EmptyTerm(t *testing.T) {
	filter := NewSoundexFilter()
	tokens := []document.Token{
		{Term: "123", Position: 0},
	}

	result := filter.Filter(tokens)
	if len(result) != 1 {
		t.Fatalf("expected 1 token (non-alpha input), got %d", len(result))
	}
}

func TestSoundex_Numbers(t *testing.T) {
	code := Soundex("123")
	if code != "" {
		t.Errorf("expected empty Soundex for numbers, got %q", code)
	}
}
