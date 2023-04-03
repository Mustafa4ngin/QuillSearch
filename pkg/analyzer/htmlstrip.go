package analyzer

import (
	"regexp"
	"strings"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

var (
	htmlTagRegex    = regexp.MustCompile(`<[^>]*>`)
	htmlEntityRegex = regexp.MustCompile(`&[a-zA-Z]+;|&#[0-9]+;|&#x[0-9a-fA-F]+;`)
)

// HTMLStripFilter removes HTML tags and decodes common HTML entities
// from token text. Useful for indexing content that may contain HTML markup.
type HTMLStripFilter struct{}

// NewHTMLStripFilter creates a new HTML stripping filter.
func NewHTMLStripFilter() *HTMLStripFilter {
	return &HTMLStripFilter{}
}

func (f *HTMLStripFilter) Filter(tokens []document.Token) []document.Token {
	result := make([]document.Token, 0, len(tokens))
	for _, tok := range tokens {
		cleaned := StripHTML(tok.Term)
		cleaned = strings.TrimSpace(cleaned)
		if cleaned != "" {
			tok.Term = cleaned
			result = append(result, tok)
		}
	}
	return result
}

// StripHTML removes HTML tags and decodes common entities from a string.
func StripHTML(s string) string {
	// Remove HTML tags
	s = htmlTagRegex.ReplaceAllString(s, " ")

	// Decode common HTML entities
	s = decodeHTMLEntities(s)

	// Normalize whitespace
	s = normalizeWhitespace(s)

	return strings.TrimSpace(s)
}

func decodeHTMLEntities(s string) string {
	replacer := strings.NewReplacer(
		"&amp;", "&",
		"&lt;", "<",
		"&gt;", ">",
		"&quot;", "\"",
		"&apos;", "'",
		"&#39;", "'",
		"&nbsp;", " ",
		"&mdash;", "—",
		"&ndash;", "–",
		"&copy;", "©",
		"&reg;", "®",
		"&trade;", "™",
	)
	return replacer.Replace(s)
}

func normalizeWhitespace(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	prevSpace := false
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			if !prevSpace {
				b.WriteRune(' ')
				prevSpace = true
			}
		} else {
			b.WriteRune(r)
			prevSpace = false
		}
	}
	return b.String()
}
