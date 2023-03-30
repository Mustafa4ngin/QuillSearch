package tokenizer

import (
	"testing"
)

func TestPathTokenizer_Basic(t *testing.T) {
	tok := NewPathTokenizer()
	tokens := tok.Tokenize("/a/b/c")

	if len(tokens) != 3 {
		t.Fatalf("expected 3 tokens, got %d", len(tokens))
	}

	expected := []string{"/a", "/a/b", "/a/b/c"}
	for i, exp := range expected {
		if tokens[i].Term != exp {
			t.Errorf("token[%d] = %q, want %q", i, tokens[i].Term, exp)
		}
		if tokens[i].Position != i {
			t.Errorf("token[%d] position = %d, want %d", i, tokens[i].Position, i)
		}
	}
}

func TestPathTokenizer_SingleLevel(t *testing.T) {
	tok := NewPathTokenizer()
	tokens := tok.Tokenize("/docs")
	if len(tokens) != 1 {
		t.Fatalf("expected 1 token, got %d", len(tokens))
	}
	if tokens[0].Term != "/docs" {
		t.Errorf("expected '/docs', got %q", tokens[0].Term)
	}
}

func TestPathTokenizer_NoLeadingSlash(t *testing.T) {
	tok := NewPathTokenizer()
	tokens := tok.Tokenize("a/b/c")
	if len(tokens) != 3 {
		t.Fatalf("expected 3 tokens, got %d", len(tokens))
	}
	expected := []string{"a", "a/b", "a/b/c"}
	for i, exp := range expected {
		if tokens[i].Term != exp {
			t.Errorf("token[%d] = %q, want %q", i, tokens[i].Term, exp)
		}
	}
}

func TestPathTokenizer_TrailingSlash(t *testing.T) {
	tok := NewPathTokenizer()
	tokens := tok.Tokenize("/a/b/")
	if len(tokens) != 2 {
		t.Fatalf("expected 2 tokens, got %d", len(tokens))
	}
}

func TestPathTokenizer_Empty(t *testing.T) {
	tok := NewPathTokenizer()
	tokens := tok.Tokenize("")
	if len(tokens) != 0 {
		t.Errorf("expected 0 tokens for empty input, got %d", len(tokens))
	}
}

func TestPathTokenizer_CustomDelimiter(t *testing.T) {
	tok := NewPathTokenizerWithDelimiter('.')
	tokens := tok.Tokenize("com.example.app")
	if len(tokens) != 3 {
		t.Fatalf("expected 3 tokens, got %d", len(tokens))
	}
	expected := []string{"com", "com.example", "com.example.app"}
	for i, exp := range expected {
		if tokens[i].Term != exp {
			t.Errorf("token[%d] = %q, want %q", i, tokens[i].Term, exp)
		}
	}
}

func TestPathTokenizer_Reverse(t *testing.T) {
	tok := NewPathTokenizer()
	tok.Reverse = true
	tokens := tok.Tokenize("/a/b/c")
	if len(tokens) != 3 {
		t.Fatalf("expected 3 tokens, got %d", len(tokens))
	}
	// Reversed order: deepest path first
	if tokens[0].Term != "/a/b/c" {
		t.Errorf("expected '/a/b/c' first in reverse, got %q", tokens[0].Term)
	}
}

func TestPathTokenizer_OnlyDelimiters(t *testing.T) {
	tok := NewPathTokenizer()
	tokens := tok.Tokenize("///")
	if len(tokens) != 0 {
		t.Errorf("expected 0 tokens for only delimiters, got %d", len(tokens))
	}
}
