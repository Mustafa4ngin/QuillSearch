package tokenizer

import (
	"strings"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// PathTokenizer splits a file system path into hierarchical tokens.
// For example, "/a/b/c" produces tokens: "/a", "/a/b", "/a/b/c".
// This enables searches at any level of the hierarchy.
type PathTokenizer struct {
	Delimiter rune
	Reverse   bool // if true, generates from leaf to root
}

// NewPathTokenizer creates a path tokenizer using '/' as delimiter.
func NewPathTokenizer() *PathTokenizer {
	return &PathTokenizer{Delimiter: '/'}
}

// NewPathTokenizerWithDelimiter creates a path tokenizer with a custom delimiter.
func NewPathTokenizerWithDelimiter(delim rune) *PathTokenizer {
	return &PathTokenizer{Delimiter: delim}
}

func (t *PathTokenizer) Tokenize(text string) []document.Token {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}

	delim := string(t.Delimiter)
	// Normalize: ensure leading delimiter if path starts with one
	hasLeadingDelim := strings.HasPrefix(text, delim)

	// Split by delimiter
	parts := strings.Split(text, delim)

	// Remove empty parts from leading/trailing delimiters
	var cleanParts []string
	for _, p := range parts {
		if p != "" {
			cleanParts = append(cleanParts, p)
		}
	}

	if len(cleanParts) == 0 {
		return nil
	}

	tokens := make([]document.Token, 0, len(cleanParts))
	var pathBuilder strings.Builder

	for pos, part := range cleanParts {
		if hasLeadingDelim || pos > 0 {
			pathBuilder.WriteString(delim)
		}
		pathBuilder.WriteString(part)

		path := pathBuilder.String()
		tokens = append(tokens, document.Token{
			Term:      path,
			Position:  pos,
			StartByte: 0,
			EndByte:   len(path),
		})
	}

	if t.Reverse {
		// Reverse the order for leaf-to-root traversal
		for i, j := 0, len(tokens)-1; i < j; i, j = i+1, j-1 {
			tokens[i], tokens[j] = tokens[j], tokens[i]
		}
		for i := range tokens {
			tokens[i].Position = i
		}
	}

	return tokens
}
