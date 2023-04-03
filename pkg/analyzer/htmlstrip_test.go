package analyzer

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

func TestStripHTML_Tags(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"<p>Hello</p>", "Hello"},
		{"<b>bold</b> text", "bold text"},
		{"<a href=\"link\">click</a>", "click"},
		{"no tags here", "no tags here"},
		{"<div class=\"test\"><p>nested</p></div>", "nested"},
		{"", ""},
		{"<br/>", ""},
	}

	for _, tt := range tests {
		got := StripHTML(tt.input)
		if got != tt.want {
			t.Errorf("StripHTML(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestStripHTML_Entities(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"&amp;", "&"},
		{"&lt;tag&gt;", "<tag>"},
		{"&quot;hello&quot;", "\"hello\""},
		{"&nbsp;space", "space"},
		{"&copy; 2024", "© 2024"},
	}

	for _, tt := range tests {
		got := StripHTML(tt.input)
		if got != tt.want {
			t.Errorf("StripHTML(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestHTMLStripFilter(t *testing.T) {
	filter := NewHTMLStripFilter()
	tokens := []document.Token{
		{Term: "<b>hello</b>", Position: 0},
		{Term: "world", Position: 1},
		{Term: "<br/>", Position: 2},
	}

	result := filter.Filter(tokens)
	if len(result) != 2 {
		t.Fatalf("expected 2 tokens (empty tag removed), got %d", len(result))
	}
	if result[0].Term != "hello" {
		t.Errorf("expected 'hello', got %q", result[0].Term)
	}
	if result[1].Term != "world" {
		t.Errorf("expected 'world', got %q", result[1].Term)
	}
}

func TestHTMLStripFilter_Empty(t *testing.T) {
	filter := NewHTMLStripFilter()
	result := filter.Filter(nil)
	if len(result) != 0 {
		t.Errorf("expected 0 tokens, got %d", len(result))
	}
}

func TestStripHTML_ComplexHTML(t *testing.T) {
	input := `<html><head><title>Test</title></head><body><h1>Header</h1><p>Content &amp; more</p></body></html>`
	got := StripHTML(input)
	if got != "Test Header Content & more" {
		t.Errorf("unexpected result: %q", got)
	}
}
