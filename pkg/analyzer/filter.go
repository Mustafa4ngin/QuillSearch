package analyzer

import (
	"strings"
	"unicode"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
	"github.com/Mustafa4ngin/QuillSearch/pkg/tokenizer"
)

// LowercaseFilter converts all token terms to lowercase.
type LowercaseFilter struct{}

func NewLowercaseFilter() *LowercaseFilter {
	return &LowercaseFilter{}
}

func (f *LowercaseFilter) Filter(tokens []document.Token) []document.Token {
	for i := range tokens {
		tokens[i].Term = strings.ToLower(tokens[i].Term)
	}
	return tokens
}

// StopWordFilter removes tokens that match a stop word list.
type StopWordFilter struct {
	stopWords map[string]struct{}
}

func NewStopWordFilter(words []string) *StopWordFilter {
	m := make(map[string]struct{}, len(words))
	for _, w := range words {
		m[strings.ToLower(w)] = struct{}{}
	}
	return &StopWordFilter{stopWords: m}
}

func (f *StopWordFilter) Filter(tokens []document.Token) []document.Token {
	result := make([]document.Token, 0, len(tokens))
	for _, t := range tokens {
		if _, isStop := f.stopWords[t.Term]; !isStop {
			result = append(result, t)
		}
	}
	return result
}

var defaultEnglishStopWords = []string{
	"a", "an", "and", "are", "as", "at", "be", "but", "by",
	"for", "if", "in", "into", "is", "it", "no", "not", "of",
	"on", "or", "such", "that", "the", "their", "then", "there",
	"these", "they", "this", "to", "was", "will", "with",
	"he", "she", "we", "you", "me", "him", "her", "us", "them",
	"my", "your", "his", "its", "our", "do", "did", "does",
	"had", "has", "have", "been", "being", "am", "were",
	"can", "could", "would", "should", "may", "might", "shall",
	"what", "which", "who", "whom", "when", "where", "why", "how",
	"all", "each", "every", "both", "few", "more", "most", "other",
	"some", "any", "than", "too", "very", "just", "about",
	"from", "up", "out", "so", "also",
}

// EnglishStopWords returns a standard list of English stop words.
func EnglishStopWords() []string {
	return defaultEnglishStopWords
}

// StemFilter applies stemming to each token.
type StemFilter struct {
	stemmer *tokenizer.Stemmer
}

func NewStemFilter() *StemFilter {
	return &StemFilter{stemmer: tokenizer.NewStemmer()}
}

func (f *StemFilter) Filter(tokens []document.Token) []document.Token {
	for i := range tokens {
		tokens[i].Term = f.stemmer.Stem(tokens[i].Term)
	}
	return tokens
}

// LengthFilter removes tokens shorter than MinLen or longer than MaxLen.
type LengthFilter struct {
	MinLen int
	MaxLen int
}

func NewLengthFilter(minLen, maxLen int) *LengthFilter {
	return &LengthFilter{MinLen: minLen, MaxLen: maxLen}
}

func (f *LengthFilter) Filter(tokens []document.Token) []document.Token {
	result := make([]document.Token, 0, len(tokens))
	for _, t := range tokens {
		n := len(t.Term)
		if n >= f.MinLen && n <= f.MaxLen {
			result = append(result, t)
		}
	}
	return result
}

// TrimFilter removes leading/trailing whitespace and non-alphanumeric
// characters from token terms.
type TrimFilter struct{}

func NewTrimFilter() *TrimFilter {
	return &TrimFilter{}
}

func (f *TrimFilter) Filter(tokens []document.Token) []document.Token {
	result := make([]document.Token, 0, len(tokens))
	for _, t := range tokens {
		trimmed := strings.TrimFunc(t.Term, func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsDigit(r)
		})
		if trimmed != "" {
			t.Term = trimmed
			result = append(result, t)
		}
	}
	return result
}

// UniqueFilter removes duplicate tokens, keeping the first occurrence.
type UniqueFilter struct{}

func NewUniqueFilter() *UniqueFilter {
	return &UniqueFilter{}
}

func (f *UniqueFilter) Filter(tokens []document.Token) []document.Token {
	seen := make(map[string]struct{})
	result := make([]document.Token, 0, len(tokens))
	for _, t := range tokens {
		if _, ok := seen[t.Term]; !ok {
			seen[t.Term] = struct{}{}
			result = append(result, t)
		}
	}
	return result
}

// ASCIIFoldingFilter converts accented characters to their ASCII equivalent.
type ASCIIFoldingFilter struct{}

func NewASCIIFoldingFilter() *ASCIIFoldingFilter {
	return &ASCIIFoldingFilter{}
}

func (f *ASCIIFoldingFilter) Filter(tokens []document.Token) []document.Token {
	for i := range tokens {
		tokens[i].Term = foldASCII(tokens[i].Term)
	}
	return tokens
}

func foldASCII(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r < 128 {
			b.WriteRune(r)
			continue
		}
		folded := foldRune(r)
		b.WriteRune(folded)
	}
	return b.String()
}

func foldRune(r rune) rune {
	switch {
	case r >= 0x00C0 && r <= 0x00C5:
		return 'A'
	case r >= 0x00E0 && r <= 0x00E5:
		return 'a'
	case r == 0x00C7:
		return 'C'
	case r == 0x00E7:
		return 'c'
	case r >= 0x00C8 && r <= 0x00CB:
		return 'E'
	case r >= 0x00E8 && r <= 0x00EB:
		return 'e'
	case r >= 0x00CC && r <= 0x00CF:
		return 'I'
	case r >= 0x00EC && r <= 0x00EF:
		return 'i'
	case r == 0x00D1:
		return 'N'
	case r == 0x00F1:
		return 'n'
	case r >= 0x00D2 && r <= 0x00D6:
		return 'O'
	case r >= 0x00F2 && r <= 0x00F6:
		return 'o'
	case r >= 0x00D9 && r <= 0x00DC:
		return 'U'
	case r >= 0x00F9 && r <= 0x00FC:
		return 'u'
	case r == 0x00DD:
		return 'Y'
	case r == 0x00FD, r == 0x00FF:
		return 'y'
	case r == 0x00DF:
		return 's'
	default:
		return r
	}
}