package analyzer

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/tokenizer"
)

func TestStandardAnalyzer_Basic(t *testing.T) {
	a := StandardAnalyzer()
	terms := a.AnalyzeToTerms("Hello World!")
	assertTerms(t, terms, []string{"hello", "world"})
}

func TestStandardAnalyzer_StopWords(t *testing.T) {
	a := StandardAnalyzer()
	terms := a.AnalyzeToTerms("the quick brown fox is a test")
	for _, term := range terms {
		if term == "the" || term == "is" || term == "a" {
			t.Errorf("stop word %q should have been removed", term)
		}
	}
}

func TestStandardAnalyzer_Empty(t *testing.T) {
	a := StandardAnalyzer()
	terms := a.AnalyzeToTerms("")
	if len(terms) != 0 {
		t.Fatalf("expected 0 terms, got %d", len(terms))
	}
}

func TestKeywordAnalyzer_PreservesFullText(t *testing.T) {
	a := KeywordAnalyzer()
	terms := a.AnalyzeToTerms("Hello World")
	if len(terms) != 1 {
		t.Fatalf("expected 1 term, got %d", len(terms))
	}
	if terms[0] != "hello world" {
		t.Errorf("expected lowercase full text, got %q", terms[0])
	}
}

func TestSimpleAnalyzer_LettersOnly(t *testing.T) {
	a := SimpleAnalyzer()
	terms := a.AnalyzeToTerms("hello123world")
	assertTerms(t, terms, []string{"hello", "world"})
}

func TestWhitespaceAnalyzer_PreservesPunctuation(t *testing.T) {
	a := WhitespaceAnalyzer()
	terms := a.AnalyzeToTerms("hello, world!")
	assertTerms(t, terms, []string{"hello,", "world!"})
}

func TestLowercaseFilter(t *testing.T) {
	f := NewLowercaseFilter()
	tokens := tokenizer.NewStandardTokenizer().Tokenize("Hello WORLD Test")
	result := f.Filter(tokens)
	for _, tok := range result {
		if tok.Term != toLower(tok.Term) {
			t.Errorf("expected lowercase, got %q", tok.Term)
		}
	}
}

func TestStopWordFilter_Removes(t *testing.T) {
	f := NewStopWordFilter([]string{"the", "is", "a"})
	tok := tokenizer.NewStandardTokenizer()
	tokens := tok.Tokenize("the cat is a pet")
	result := f.Filter(tokens)
	for _, r := range result {
		if r.Term == "the" || r.Term == "is" || r.Term == "a" {
			t.Errorf("stop word %q not removed", r.Term)
		}
	}
}

func TestStopWordFilter_CaseInsensitive(t *testing.T) {
	f := NewStopWordFilter([]string{"THE", "IS"})
	tok := tokenizer.NewStandardTokenizer()
	tokens := tok.Tokenize("the cat is here")
	lf := NewLowercaseFilter()
	tokens = lf.Filter(tokens)
	result := f.Filter(tokens)
	for _, r := range result {
		if r.Term == "the" || r.Term == "is" {
			t.Errorf("stop word %q not removed", r.Term)
		}
	}
}

func TestStemFilter(t *testing.T) {
	f := NewStemFilter()
	tok := tokenizer.NewStandardTokenizer()
	tokens := tok.Tokenize("running cats")
	lf := NewLowercaseFilter()
	tokens = lf.Filter(tokens)
	result := f.Filter(tokens)
	if result[0].Term != "run" {
		t.Errorf("expected 'run', got %q", result[0].Term)
	}
	if result[1].Term != "cat" {
		t.Errorf("expected 'cat', got %q", result[1].Term)
	}
}

func TestLengthFilter(t *testing.T) {
	f := NewLengthFilter(3, 10)
	tok := tokenizer.NewStandardTokenizer()
	tokens := tok.Tokenize("a is cat elephant")
	result := f.Filter(tokens)
	if len(result) != 2 {
		t.Fatalf("expected 2 tokens, got %d", len(result))
	}
	if result[0].Term != "cat" {
		t.Errorf("expected 'cat', got %q", result[0].Term)
	}
}

func TestTrimFilter(t *testing.T) {
	f := NewTrimFilter()
	tok := tokenizer.NewWhitespaceTokenizer()
	tokens := tok.Tokenize("hello! ,world, ...test")
	result := f.Filter(tokens)
	terms := make([]string, len(result))
	for i, r := range result {
		terms[i] = r.Term
	}
	expected := []string{"hello", "world", "test"}
	assertTerms(t, terms, expected)
}

func TestUniqueFilter(t *testing.T) {
	f := NewUniqueFilter()
	tok := tokenizer.NewStandardTokenizer()
	tokens := tok.Tokenize("hello world hello test world")
	result := f.Filter(tokens)
	if len(result) != 3 {
		t.Fatalf("expected 3 unique tokens, got %d", len(result))
	}
}

func TestASCIIFoldingFilter(t *testing.T) {
	f := NewASCIIFoldingFilter()
	tok := tokenizer.NewStandardTokenizer()
	tokens := tok.Tokenize("café naïve résumé")
	result := f.Filter(tokens)
	terms := make([]string, len(result))
	for i, r := range result {
		terms[i] = r.Term
	}
	assertTerms(t, terms, []string{"cafe", "naive", "resume"})
}

func TestRegistry_DefaultAnalyzers(t *testing.T) {
	r := NewRegistry()
	names := r.Names()
	if len(names) < 6 {
		t.Errorf("expected at least 6 default analyzers, got %d", len(names))
	}

	a, err := r.Get("standard")
	if err != nil {
		t.Fatalf("failed to get standard analyzer: %v", err)
	}
	terms := a.AnalyzeToTerms("Hello World")
	assertTerms(t, terms, []string{"hello", "world"})
}

func TestRegistry_NotFound(t *testing.T) {
	r := NewRegistry()
	_, err := r.Get("nonexistent")
	if err == nil {
		t.Fatal("expected error for nonexistent analyzer")
	}
}

func TestRegistry_Custom(t *testing.T) {
	r := NewRegistry()
	custom := New(tokenizer.NewStandardTokenizer(), NewLowercaseFilter())
	r.Register("custom", custom)

	a, err := r.Get("custom")
	if err != nil {
		t.Fatalf("failed to get custom analyzer: %v", err)
	}
	terms := a.AnalyzeToTerms("HELLO")
	assertTerms(t, terms, []string{"hello"})
}

func TestAnalyzerBuilder(t *testing.T) {
	a := Build().
		WithTokenizer(tokenizer.NewStandardTokenizer()).
		WithLowercase().
		WithStopWords([]string{"the", "is"}).
		WithStemming().
		Done()

	terms := a.AnalyzeToTerms("the runner is fast")
	for _, term := range terms {
		if term == "the" || term == "is" {
			t.Errorf("stop word %q not removed", term)
		}
	}
}

func TestFieldAnalyzers_PerFieldAnalysis(t *testing.T) {
	fa := NewFieldAnalyzers(StandardAnalyzer())
	fa.SetFieldAnalyzer("tags", KeywordAnalyzer())

	titleTokens := fa.AnalyzeField("title", "Hello World")
	if len(titleTokens) != 2 {
		t.Errorf("title: expected 2 tokens, got %d", len(titleTokens))
	}

	tagTokens := fa.AnalyzeField("tags", "Hello World")
	if len(tagTokens) != 1 {
		t.Errorf("tags: expected 1 token (keyword), got %d", len(tagTokens))
	}
}

func TestFieldAnalyzers_DefaultFallback(t *testing.T) {
	fa := NewFieldAnalyzers(StandardAnalyzer())
	tokens := fa.AnalyzeField("unknown_field", "Hello World")
	if len(tokens) != 2 {
		t.Errorf("expected default analyzer to produce 2 tokens, got %d", len(tokens))
	}
}

func TestStemmingAnalyzer_Integration(t *testing.T) {
	a := NewStemmingAnalyzer()
	terms := a.AnalyzeToTerms("The runners are running quickly")
	for _, term := range terms {
		if term == "the" || term == "are" {
			t.Errorf("stop word %q should be removed", term)
		}
	}
}

func TestNGramAnalyzer_Integration(t *testing.T) {
	a := NewNGramAnalyzer(2, 3)
	terms := a.AnalyzeToTerms("ab")
	if len(terms) != 1 {
		t.Fatalf("expected 1 n-gram for 'ab' with min=2, got %d: %v", len(terms), terms)
	}
	if terms[0] != "ab" {
		t.Errorf("expected 'ab', got %q", terms[0])
	}
}

func TestAnalyzeMulti_Basic(t *testing.T) {
	a := StandardAnalyzer()
	tokens := a.AnalyzeMulti([]string{"hello world", "foo bar"}, 100)

	if len(tokens) != 4 {
		t.Fatalf("expected 4 tokens, got %d", len(tokens))
	}

	// First value tokens at positions 0 and 1
	if tokens[0].Position != 0 {
		t.Errorf("expected position 0, got %d", tokens[0].Position)
	}
	if tokens[1].Position != 1 {
		t.Errorf("expected position 1, got %d", tokens[1].Position)
	}

	// Second value should start at position 2 + gap (100) = 102
	if tokens[2].Position < 100 {
		t.Errorf("expected position >= 100 for second value, got %d", tokens[2].Position)
	}
}

func TestAnalyzeMulti_Empty(t *testing.T) {
	a := StandardAnalyzer()
	tokens := a.AnalyzeMulti(nil, 100)
	if len(tokens) != 0 {
		t.Errorf("expected 0 tokens, got %d", len(tokens))
	}
}

func TestAnalyzeMulti_SingleValue(t *testing.T) {
	a := StandardAnalyzer()
	tokens := a.AnalyzeMulti([]string{"hello world"}, 100)
	if len(tokens) != 2 {
		t.Errorf("expected 2 tokens, got %d", len(tokens))
	}
}

func TestAnalyzeMulti_ZeroGap(t *testing.T) {
	a := StandardAnalyzer()
	tokens := a.AnalyzeMulti([]string{"hello", "world"}, 0)

	if len(tokens) != 2 {
		t.Fatalf("expected 2 tokens, got %d", len(tokens))
	}
	// With zero gap, positions should be contiguous
	if tokens[1].Position < tokens[0].Position {
		t.Errorf("expected increasing positions, got %d then %d", tokens[0].Position, tokens[1].Position)
	}
}

func TestAnalyzeMulti_PreventsCrossPhraseMatch(t *testing.T) {
	a := StandardAnalyzer()
	// With a large gap, "world foo" should not match as a phrase
	tokens := a.AnalyzeMulti([]string{"hello world", "foo bar"}, DefaultPositionGap)

	// Find positions of "world" and "foo"
	var worldPos, fooPos int
	for _, tok := range tokens {
		if tok.Term == "world" {
			worldPos = tok.Position
		}
		if tok.Term == "foo" {
			fooPos = tok.Position
		}
	}

	gap := fooPos - worldPos
	if gap < 100 {
		t.Errorf("expected position gap >= 100, got %d", gap)
	}
}

func TestAnalyzeMultiToTerms(t *testing.T) {
	a := StandardAnalyzer()
	terms := a.AnalyzeMultiToTerms([]string{"hello world", "test"}, 0)
	if len(terms) != 3 {
		t.Errorf("expected 3 terms, got %d", len(terms))
	}
}

func TestDefaultPositionGap(t *testing.T) {
	if DefaultPositionGap != 100 {
		t.Errorf("expected default gap 100, got %d", DefaultPositionGap)
	}
}

func TestBuildFromJSON_Standard(t *testing.T) {
	jsonData := []byte(`{"tokenizer":"standard","filters":["lowercase","stopwords"]}`)
	a, err := BuildFromJSON(jsonData)
	if err != nil {
		t.Fatal(err)
	}
	terms := a.AnalyzeToTerms("The Quick Brown Fox")
	for _, term := range terms {
		if term == "the" {
			t.Error("stop word 'the' should be removed")
		}
	}
	// "quick" should be lowercase
	found := false
	for _, term := range terms {
		if term == "quick" {
			found = true
		}
	}
	if !found {
		t.Error("expected 'quick' in terms")
	}
}

func TestBuildFromJSON_Whitespace(t *testing.T) {
	jsonData := []byte(`{"tokenizer":"whitespace","filters":["lowercase"]}`)
	a, err := BuildFromJSON(jsonData)
	if err != nil {
		t.Fatal(err)
	}
	terms := a.AnalyzeToTerms("Hello, World!")
	if len(terms) != 2 {
		t.Errorf("expected 2 terms, got %d: %v", len(terms), terms)
	}
}

func TestBuildFromJSON_WithStemming(t *testing.T) {
	jsonData := []byte(`{"tokenizer":"standard","filters":["lowercase","stemming"]}`)
	a, err := BuildFromJSON(jsonData)
	if err != nil {
		t.Fatal(err)
	}
	terms := a.AnalyzeToTerms("running cats")
	if terms[0] != "run" {
		t.Errorf("expected 'run', got %q", terms[0])
	}
}

func TestBuildFromJSON_NoFilters(t *testing.T) {
	jsonData := []byte(`{"tokenizer":"letter"}`)
	a, err := BuildFromJSON(jsonData)
	if err != nil {
		t.Fatal(err)
	}
	terms := a.AnalyzeToTerms("Hello123World")
	if len(terms) != 2 {
		t.Errorf("expected 2 terms, got %d", len(terms))
	}
}

func TestBuildFromJSON_InvalidJSON(t *testing.T) {
	_, err := BuildFromJSON([]byte(`{invalid`))
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestBuildFromJSON_UnknownTokenizer(t *testing.T) {
	_, err := BuildFromJSON([]byte(`{"tokenizer":"unknown"}`))
	if err == nil {
		t.Error("expected error for unknown tokenizer")
	}
}

func TestBuildFromJSON_UnknownFilter(t *testing.T) {
	_, err := BuildFromJSON([]byte(`{"tokenizer":"standard","filters":["unknown"]}`))
	if err == nil {
		t.Error("expected error for unknown filter")
	}
}

func TestBuildFromJSON_Keyword(t *testing.T) {
	jsonData := []byte(`{"tokenizer":"keyword","filters":["lowercase"]}`)
	a, err := BuildFromJSON(jsonData)
	if err != nil {
		t.Fatal(err)
	}
	terms := a.AnalyzeToTerms("Hello World")
	if len(terms) != 1 || terms[0] != "hello world" {
		t.Errorf("expected single lowercase token, got %v", terms)
	}
}

func TestBuildFromJSON_HTMLStrip(t *testing.T) {
	jsonData := []byte(`{"tokenizer":"standard","filters":["htmlstrip","lowercase"]}`)
	a, err := BuildFromJSON(jsonData)
	if err != nil {
		t.Fatal(err)
	}
	terms := a.AnalyzeToTerms("<b>Hello</b> World")
	found := false
	for _, term := range terms {
		if term == "hello" {
			found = true
		}
	}
	if !found {
		t.Error("expected 'hello' after HTML strip")
	}
}

func toLower(s string) string {
	b := make([]byte, len(s))
	for i := range s {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 32
		}
		b[i] = c
	}
	return string(b)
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