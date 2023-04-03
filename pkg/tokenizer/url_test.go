package tokenizer

import (
	"testing"
)

func TestURLTokenizer_Full(t *testing.T) {
	tok := NewURLTokenizer()
	tokens := tok.Tokenize("https://www.example.com/docs/guide?lang=en")

	if len(tokens) < 5 {
		t.Fatalf("expected at least 5 tokens, got %d", len(tokens))
	}

	// Check scheme
	if tokens[0].Term != "https" {
		t.Errorf("expected scheme 'https', got %q", tokens[0].Term)
	}

	// Check host
	if tokens[1].Term != "www.example.com" {
		t.Errorf("expected host 'www.example.com', got %q", tokens[1].Term)
	}
}

func TestURLTokenizer_SchemeOnly(t *testing.T) {
	tok := NewURLTokenizer()
	tokens := tok.Tokenize("https://example.com")

	found := false
	for _, tok := range tokens {
		if tok.Term == "https" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected 'https' token")
	}
}

func TestURLTokenizer_HostParts(t *testing.T) {
	tok := NewURLTokenizer()
	tokens := tok.Tokenize("https://www.example.com")

	terms := make(map[string]bool)
	for _, tok := range tokens {
		terms[tok.Term] = true
	}

	for _, expected := range []string{"www", "example", "com"} {
		if !terms[expected] {
			t.Errorf("expected host part %q in tokens", expected)
		}
	}
}

func TestURLTokenizer_PathParts(t *testing.T) {
	tok := NewURLTokenizer()
	tokens := tok.Tokenize("https://example.com/api/v2/users")

	terms := make(map[string]bool)
	for _, tok := range tokens {
		terms[tok.Term] = true
	}

	for _, expected := range []string{"api", "v2", "users"} {
		if !terms[expected] {
			t.Errorf("expected path part %q in tokens", expected)
		}
	}
}

func TestURLTokenizer_QueryParams(t *testing.T) {
	tok := NewURLTokenizer()
	tokens := tok.Tokenize("https://example.com/search?q=hello&page=1")

	terms := make(map[string]bool)
	for _, tok := range tokens {
		terms[tok.Term] = true
	}

	for _, expected := range []string{"q", "hello", "page", "1"} {
		if !terms[expected] {
			t.Errorf("expected query param %q in tokens", expected)
		}
	}
}

func TestURLTokenizer_Empty(t *testing.T) {
	tok := NewURLTokenizer()
	tokens := tok.Tokenize("")
	if len(tokens) != 0 {
		t.Errorf("expected 0 tokens for empty input, got %d", len(tokens))
	}
}

func TestURLTokenizer_SimpleHost(t *testing.T) {
	tok := NewURLTokenizer()
	tokens := tok.Tokenize("http://localhost:8080")

	found := false
	for _, tok := range tokens {
		if tok.Term == "localhost" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected 'localhost' token")
	}
}

func TestURLTokenizer_NoScheme(t *testing.T) {
	tok := &URLTokenizer{
		IncludeScheme: false,
		IncludeHost:   true,
		IncludePath:   true,
		IncludeQuery:  true,
	}
	tokens := tok.Tokenize("https://example.com/test")

	for _, tok := range tokens {
		if tok.Term == "https" {
			t.Error("should not include scheme when disabled")
		}
	}
}
