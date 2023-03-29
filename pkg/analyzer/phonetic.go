package analyzer

import (
	"strings"
	"unicode"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// Soundex computes the Soundex phonetic code for the given string.
// Soundex encodes names by sound as pronounced in English, producing
// a letter followed by three digits (e.g., "Robert" -> "R163").
func Soundex(s string) string {
	if s == "" {
		return ""
	}

	s = strings.ToUpper(s)

	// Keep only letters
	var cleaned []rune
	for _, r := range s {
		if unicode.IsLetter(r) {
			cleaned = append(cleaned, r)
		}
	}
	if len(cleaned) == 0 {
		return ""
	}

	// Start with first letter
	result := []rune{cleaned[0]}
	prevCode := soundexCode(cleaned[0])

	for i := 1; i < len(cleaned) && len(result) < 4; i++ {
		code := soundexCode(cleaned[i])
		if code == '0' {
			// H and W don't reset prevCode — adjacent consonants
			// separated by H or W with same code are treated as one.
			if cleaned[i] != 'H' && cleaned[i] != 'W' {
				prevCode = '0'
			}
			continue
		}
		if code != prevCode {
			result = append(result, code)
			prevCode = code
		}
	}

	// Pad with zeros to length 4
	for len(result) < 4 {
		result = append(result, '0')
	}

	return string(result)
}

func soundexCode(r rune) rune {
	switch r {
	case 'B', 'F', 'P', 'V':
		return '1'
	case 'C', 'G', 'J', 'K', 'Q', 'S', 'X', 'Z':
		return '2'
	case 'D', 'T':
		return '3'
	case 'L':
		return '4'
	case 'M', 'N':
		return '5'
	case 'R':
		return '6'
	default:
		return '0' // A, E, I, O, U, H, W, Y
	}
}

// SoundexFilter adds phonetic equivalents of tokens to the token stream.
// The original token is preserved, and a new token with the Soundex code
// is added at the same position.
type SoundexFilter struct {
	replaceOriginal bool
}

// NewSoundexFilter creates a filter that adds Soundex codes alongside
// original tokens (expand mode).
func NewSoundexFilter() *SoundexFilter {
	return &SoundexFilter{replaceOriginal: false}
}

// NewSoundexReplaceFilter creates a filter that replaces tokens with
// their Soundex codes.
func NewSoundexReplaceFilter() *SoundexFilter {
	return &SoundexFilter{replaceOriginal: true}
}

func (f *SoundexFilter) Filter(tokens []document.Token) []document.Token {
	result := make([]document.Token, 0, len(tokens)*2)
	for _, tok := range tokens {
		code := Soundex(tok.Term)
		if code == "" {
			result = append(result, tok)
			continue
		}

		if f.replaceOriginal {
			result = append(result, document.Token{
				Term:      code,
				Position:  tok.Position,
				StartByte: tok.StartByte,
				EndByte:   tok.EndByte,
			})
		} else {
			result = append(result, tok)
			result = append(result, document.Token{
				Term:      code,
				Position:  tok.Position,
				StartByte: tok.StartByte,
				EndByte:   tok.EndByte,
			})
		}
	}
	return result
}
