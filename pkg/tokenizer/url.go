package tokenizer

import (
	"net/url"
	"strings"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// URLTokenizer parses URLs and produces tokens for the scheme, host, path
// segments, and query parameters. This enables searching for documents by
// any part of a URL.
type URLTokenizer struct {
	IncludeScheme bool
	IncludeHost   bool
	IncludePath   bool
	IncludeQuery  bool
}

// NewURLTokenizer creates a URL tokenizer that produces tokens for all
// URL components.
func NewURLTokenizer() *URLTokenizer {
	return &URLTokenizer{
		IncludeScheme: true,
		IncludeHost:   true,
		IncludePath:   true,
		IncludeQuery:  true,
	}
}

func (t *URLTokenizer) Tokenize(text string) []document.Token {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}

	u, err := url.Parse(text)
	if err != nil {
		// Fall back to treating the whole string as a single token
		return []document.Token{
			{Term: text, Position: 0, StartByte: 0, EndByte: len(text)},
		}
	}

	var tokens []document.Token
	pos := 0

	// Scheme token (e.g., "https")
	if t.IncludeScheme && u.Scheme != "" {
		tokens = append(tokens, document.Token{
			Term:      u.Scheme,
			Position:  pos,
			StartByte: 0,
			EndByte:   len(u.Scheme),
		})
		pos++
	}

	// Host token (e.g., "www.example.com")
	if t.IncludeHost && u.Host != "" {
		host := u.Hostname()
		tokens = append(tokens, document.Token{
			Term:      host,
			Position:  pos,
			StartByte: 0,
			EndByte:   len(host),
		})
		pos++

		// Also add host parts (split by .)
		hostParts := strings.Split(host, ".")
		for _, part := range hostParts {
			if part != "" {
				tokens = append(tokens, document.Token{
					Term:      part,
					Position:  pos,
					StartByte: 0,
					EndByte:   len(part),
				})
				pos++
			}
		}
	}

	// Path tokens
	if t.IncludePath && u.Path != "" && u.Path != "/" {
		pathParts := strings.Split(strings.Trim(u.Path, "/"), "/")
		for _, part := range pathParts {
			if part != "" {
				tokens = append(tokens, document.Token{
					Term:      part,
					Position:  pos,
					StartByte: 0,
					EndByte:   len(part),
				})
				pos++
			}
		}
	}

	// Query parameter tokens
	if t.IncludeQuery && u.RawQuery != "" {
		queryParams := u.Query()
		for key, values := range queryParams {
			tokens = append(tokens, document.Token{
				Term:      key,
				Position:  pos,
				StartByte: 0,
				EndByte:   len(key),
			})
			pos++
			for _, val := range values {
				if val != "" {
					tokens = append(tokens, document.Token{
						Term:      val,
						Position:  pos,
						StartByte: 0,
						EndByte:   len(val),
					})
					pos++
				}
			}
		}
	}

	if len(tokens) == 0 {
		return []document.Token{
			{Term: text, Position: 0, StartByte: 0, EndByte: len(text)},
		}
	}

	return tokens
}
