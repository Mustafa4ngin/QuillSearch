package tokenizer

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

// Tokenizer splits text into a stream of tokens.
type Tokenizer interface {
	Tokenize(text string) []document.Token
}

// StandardTokenizer splits text on whitespace and punctuation boundaries,
// producing one token per word. It tracks byte offsets for each token.
type StandardTokenizer struct {
	MaxTokenLen int
}

func NewStandardTokenizer() *StandardTokenizer {
	return &StandardTokenizer{MaxTokenLen: 255}
}

func (t *StandardTokenizer) Tokenize(text string) []document.Token {
	tokens := make([]document.Token, 0, len(text)/5+1)
	pos := 0

	runes := []rune(text)
	byteOffsets := buildByteOffsets(runes, text)
	i := 0

	for i < len(runes) {
		for i < len(runes) && !isTokenChar(runes[i]) {
			i++
		}
		if i >= len(runes) {
			break
		}

		start := i
		for i < len(runes) && isTokenChar(runes[i]) {
			i++
		}

		term := string(runes[start:i])
		if len([]rune(term)) > t.MaxTokenLen {
			term = string([]rune(term)[:t.MaxTokenLen])
		}

		tokens = append(tokens, document.Token{
			Term:      term,
			Position:  pos,
			StartByte: byteOffsets[start],
			EndByte:   byteOffsets[i],
		})
		pos++
	}

	return tokens
}

func isTokenChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '\''
}

func buildByteOffsets(runes []rune, text string) []int {
	offsets := make([]int, len(runes)+1)
	bytePos := 0
	for i, r := range runes {
		offsets[i] = bytePos
		bytePos += utf8.RuneLen(r)
	}
	offsets[len(runes)] = bytePos
	return offsets
}

// WhitespaceTokenizer splits text only on whitespace, preserving punctuation
// within tokens.
type WhitespaceTokenizer struct{}

func NewWhitespaceTokenizer() *WhitespaceTokenizer {
	return &WhitespaceTokenizer{}
}

func (t *WhitespaceTokenizer) Tokenize(text string) []document.Token {
	words := strings.Fields(text)
	tokens := make([]document.Token, 0, len(words))
	offset := 0

	for pos, word := range words {
		idx := strings.Index(text[offset:], word)
		start := offset + idx

		tokens = append(tokens, document.Token{
			Term:      word,
			Position:  pos,
			StartByte: start,
			EndByte:   start + len(word),
		})
		offset = start + len(word)
	}

	return tokens
}

// LetterTokenizer splits text on non-letter boundaries.
type LetterTokenizer struct{}

func NewLetterTokenizer() *LetterTokenizer {
	return &LetterTokenizer{}
}

func (t *LetterTokenizer) Tokenize(text string) []document.Token {
	tokens := make([]document.Token, 0, len(text)/5+1)
	pos := 0
	runes := []rune(text)
	byteOffsets := buildByteOffsets(runes, text)
	i := 0

	for i < len(runes) {
		for i < len(runes) && !unicode.IsLetter(runes[i]) {
			i++
		}
		if i >= len(runes) {
			break
		}

		start := i
		for i < len(runes) && unicode.IsLetter(runes[i]) {
			i++
		}

		tokens = append(tokens, document.Token{
			Term:      string(runes[start:i]),
			Position:  pos,
			StartByte: byteOffsets[start],
			EndByte:   byteOffsets[i],
		})
		pos++
	}

	return tokens
}

// CharDelimiterTokenizer splits on a specific delimiter character.
type CharDelimiterTokenizer struct {
	Delimiter rune
}

func NewCharDelimiterTokenizer(delim rune) *CharDelimiterTokenizer {
	return &CharDelimiterTokenizer{Delimiter: delim}
}

func (t *CharDelimiterTokenizer) Tokenize(text string) []document.Token {
	parts := strings.Split(text, string(t.Delimiter))
	tokens := make([]document.Token, 0, len(parts))
	offset := 0
	pos := 0

	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed == "" {
			offset += len(part) + 1
			continue
		}

		start := offset + strings.Index(part, trimmed)
		tokens = append(tokens, document.Token{
			Term:      trimmed,
			Position:  pos,
			StartByte: start,
			EndByte:   start + len(trimmed),
		})
		pos++
		offset += len(part) + 1
	}

	return tokens
}