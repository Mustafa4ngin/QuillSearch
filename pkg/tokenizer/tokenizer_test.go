package tokenizer

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

func TestStandardTokenizer_BasicSplit(t *testing.T) {
	tok := NewStandardTokenizer()
	tokens := tok.Tokenize("hello world")
	if len(tokens) != 2 {
		t.Fatalf("expected 2 tokens, got %d", len(tokens))
	}
	if tokens[0].Term != "hello" || tokens[1].Term != "world" {
		t.Fatalf("unexpected terms: %v, %v", tokens[0].Term, tokens[1].Term)
	}
}

func TestStandardTokenizer_Punctuation(t *testing.T) {
	tok := NewStandardTokenizer()
	tokens := tok.Tokenize("hello, world! How are you?")
	terms := extractTerms(tokens)
	expected := []string{"hello", "world", "How", "are", "you"}
	assertTerms(t, terms, expected)
}

func TestStandardTokenizer_Empty(t *testing.T) {
	tok := NewStandardTokenizer()
	tokens := tok.Tokenize("")
	if len(tokens) != 0 {
		t.Fatalf("expected 0 tokens for empty input, got %d", len(tokens))
	}
}

func TestStandardTokenizer_OnlyPunctuation(t *testing.T) {
	tok := NewStandardTokenizer()
	tokens := tok.Tokenize("... !!! ???")
	if len(tokens) != 0 {
		t.Fatalf("expected 0 tokens, got %d", len(tokens))
	}
}

func TestStandardTokenizer_Positions(t *testing.T) {
	tok := NewStandardTokenizer()
	tokens := tok.Tokenize("one two three")
	for i, tok := range tokens {
		if tok.Position != i {
			t.Errorf("token %d: expected position %d, got %d", i, i, tok.Position)
		}
	}
}

func TestStandardTokenizer_ByteOffsets(t *testing.T) {
	tok := NewStandardTokenizer()
	text := "hello world"
	tokens := tok.Tokenize(text)
	if tokens[0].StartByte != 0 || tokens[0].EndByte != 5 {
		t.Errorf("token 0 offsets: got [%d:%d]", tokens[0].StartByte, tokens[0].EndByte)
	}
	if tokens[1].StartByte != 6 || tokens[1].EndByte != 11 {
		t.Errorf("token 1 offsets: got [%d:%d]", tokens[1].StartByte, tokens[1].EndByte)
	}
}

func TestStandardTokenizer_Underscores(t *testing.T) {
	tok := NewStandardTokenizer()
	tokens := tok.Tokenize("hello_world test_case")
	if len(tokens) != 2 {
		t.Fatalf("expected 2 tokens, got %d", len(tokens))
	}
	if tokens[0].Term != "hello_world" {
		t.Errorf("expected 'hello_world', got %q", tokens[0].Term)
	}
}

func TestStandardTokenizer_Numbers(t *testing.T) {
	tok := NewStandardTokenizer()
	tokens := tok.Tokenize("version 2.0 and 3")
	terms := extractTerms(tokens)
	expected := []string{"version", "2", "0", "and", "3"}
	assertTerms(t, terms, expected)
}

func TestStandardTokenizer_MaxTokenLen(t *testing.T) {
	tok := &StandardTokenizer{MaxTokenLen: 5}
	tokens := tok.Tokenize("abcdefghij")
	if tokens[0].Term != "abcde" {
		t.Errorf("expected truncated to 5 chars, got %q", tokens[0].Term)
	}
}

func TestWhitespaceTokenizer_Basic(t *testing.T) {
	tok := NewWhitespaceTokenizer()
	tokens := tok.Tokenize("hello, world!")
	if len(tokens) != 2 {
		t.Fatalf("expected 2 tokens, got %d", len(tokens))
	}
	if tokens[0].Term != "hello," || tokens[1].Term != "world!" {
		t.Fatalf("unexpected: %q, %q", tokens[0].Term, tokens[1].Term)
	}
}

func TestWhitespaceTokenizer_MultipleSpaces(t *testing.T) {
	tok := NewWhitespaceTokenizer()
	tokens := tok.Tokenize("  one   two  ")
	terms := extractTerms(tokens)
	assertTerms(t, terms, []string{"one", "two"})
}

func TestWhitespaceTokenizer_Empty(t *testing.T) {
	tok := NewWhitespaceTokenizer()
	tokens := tok.Tokenize("")
	if len(tokens) != 0 {
		t.Fatalf("expected 0 tokens, got %d", len(tokens))
	}
}

func TestLetterTokenizer_Basic(t *testing.T) {
	tok := NewLetterTokenizer()
	tokens := tok.Tokenize("hello123world")
	terms := extractTerms(tokens)
	assertTerms(t, terms, []string{"hello", "world"})
}

func TestLetterTokenizer_Empty(t *testing.T) {
	tok := NewLetterTokenizer()
	tokens := tok.Tokenize("")
	if len(tokens) != 0 {
		t.Fatalf("expected 0 tokens, got %d", len(tokens))
	}
}

func TestLetterTokenizer_OnlyNumbers(t *testing.T) {
	tok := NewLetterTokenizer()
	tokens := tok.Tokenize("12345")
	if len(tokens) != 0 {
		t.Fatalf("expected 0 tokens, got %d", len(tokens))
	}
}

func TestCharDelimiterTokenizer_Comma(t *testing.T) {
	tok := NewCharDelimiterTokenizer(',')
	tokens := tok.Tokenize("red,green,blue")
	terms := extractTerms(tokens)
	assertTerms(t, terms, []string{"red", "green", "blue"})
}

func TestCharDelimiterTokenizer_EmptySegments(t *testing.T) {
	tok := NewCharDelimiterTokenizer(',')
	tokens := tok.Tokenize("a,,b,")
	terms := extractTerms(tokens)
	assertTerms(t, terms, []string{"a", "b"})
}

func TestNGramTokenizer_BiGrams(t *testing.T) {
	tok := NewNGramTokenizer(2, 2)
	tokens := tok.Tokenize("abc")
	terms := extractTerms(tokens)
	assertTerms(t, terms, []string{"ab", "bc"})
}

func TestNGramTokenizer_Range(t *testing.T) {
	tok := NewNGramTokenizer(1, 3)
	tokens := tok.Tokenize("ab")
	terms := extractTerms(tokens)
	assertTerms(t, terms, []string{"a", "b", "ab"})
}

func TestNGramTokenizer_Empty(t *testing.T) {
	tok := NewNGramTokenizer(2, 3)
	tokens := tok.Tokenize("")
	if tokens != nil {
		t.Fatalf("expected nil for empty input, got %v", tokens)
	}
}

func TestNGramTokenizer_SingleChar(t *testing.T) {
	tok := NewNGramTokenizer(2, 3)
	tokens := tok.Tokenize("x")
	if len(tokens) != 0 {
		t.Fatalf("expected 0 tokens for single char with minGram=2, got %d", len(tokens))
	}
}

func TestEdgeNGramTokenizer_Basic(t *testing.T) {
	tok := NewEdgeNGramTokenizer(1, 3)
	tokens := tok.Tokenize("hello")
	terms := extractTerms(tokens)
	assertTerms(t, terms, []string{"h", "he", "hel"})
}

func TestEdgeNGramTokenizer_ShortWord(t *testing.T) {
	tok := NewEdgeNGramTokenizer(1, 5)
	tokens := tok.Tokenize("ab")
	terms := extractTerms(tokens)
	assertTerms(t, terms, []string{"a", "ab"})
}

func TestEdgeNGramTokenizer_MultipleWords(t *testing.T) {
	tok := NewEdgeNGramTokenizer(1, 2)
	tokens := tok.Tokenize("hi there")
	terms := extractTerms(tokens)
	assertTerms(t, terms, []string{"h", "hi", "t", "th"})
}

func TestStemmer_BasicSuffixes(t *testing.T) {
	st := NewStemmer()
	cases := []struct {
		input    string
		expected string
	}{
		{"running", "run"},
		{"caresses", "caress"},
		{"ponies", "poni"},
		{"cats", "cat"},
		{"agreed", "agre"},
		{"plastered", "plaster"},
		{"motoring", "motor"},
		{"conflated", "conflat"},
		{"generalization", "gener"},
	}

	for _, c := range cases {
		got := st.Stem(c.input)
		if got != c.expected {
			t.Errorf("Stem(%q) = %q, want %q", c.input, got, c.expected)
		}
	}
}

func TestStemmer_ShortWords(t *testing.T) {
	st := NewStemmer()
	if st.Stem("a") != "a" {
		t.Error("single char should not be stemmed")
	}
	if st.Stem("is") != "is" {
		t.Error("two char word should not be stemmed")
	}
}

func TestStemmer_Exceptions(t *testing.T) {
	st := NewStemmer()
	if st.Stem("skis") != "ski" {
		t.Errorf("expected ski, got %s", st.Stem("skis"))
	}
	if st.Stem("dying") != "die" {
		t.Errorf("expected die, got %s", st.Stem("dying"))
	}
}

func extractTerms(tokens []document.Token) []string {
	terms := make([]string, len(tokens))
	for i, t := range tokens {
		terms[i] = t.Term
	}
	return terms
}

func assertTerms(t *testing.T, got, expected []string) {
	t.Helper()
	if len(got) != len(expected) {
		t.Fatalf("expected %d terms %v, got %d terms %v", len(expected), expected, len(got), got)
	}
	for i := range got {
		if got[i] != expected[i] {
			t.Errorf("term[%d]: expected %q, got %q", i, expected[i], got[i])
		}
	}
}

