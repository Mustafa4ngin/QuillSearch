package highlight

import (
	"strings"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/analyzer"
	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

func TestHighlighter_BasicHighlight(t *testing.T) {
	h := DefaultHighlighter()
	result := h.Highlight("hello world test", []string{"world"})
	if !strings.Contains(result, "<b>world</b>") {
		t.Errorf("expected highlighted 'world', got %q", result)
	}
}

func TestHighlighter_MultipleTerms(t *testing.T) {
	h := DefaultHighlighter()
	result := h.Highlight("hello world test", []string{"hello", "test"})
	if !strings.Contains(result, "<b>hello</b>") {
		t.Errorf("expected highlighted 'hello', got %q", result)
	}
	if !strings.Contains(result, "<b>test</b>") {
		t.Errorf("expected highlighted 'test', got %q", result)
	}
}

func TestHighlighter_NoMatch(t *testing.T) {
	h := DefaultHighlighter()
	text := "hello world"
	result := h.Highlight(text, []string{"xyz"})
	if result != text {
		t.Errorf("expected unchanged text, got %q", result)
	}
}

func TestHighlighter_EmptyText(t *testing.T) {
	h := DefaultHighlighter()
	result := h.Highlight("", []string{"test"})
	if result != "" {
		t.Errorf("expected empty string, got %q", result)
	}
}

func TestHighlighter_EmptyTerms(t *testing.T) {
	h := DefaultHighlighter()
	text := "hello world"
	result := h.Highlight(text, nil)
	if result != text {
		t.Errorf("expected unchanged text, got %q", result)
	}
}

func TestHighlighter_CustomTags(t *testing.T) {
	h := NewHighlighter("[", "]", analyzer.StandardAnalyzer())
	result := h.Highlight("hello world", []string{"world"})
	if !strings.Contains(result, "[world]") {
		t.Errorf("expected [world], got %q", result)
	}
}

func TestHighlighter_CaseInsensitive(t *testing.T) {
	h := DefaultHighlighter()
	result := h.Highlight("Hello World", []string{"hello"})
	if !strings.Contains(result, "<b>Hello</b>") {
		t.Errorf("expected case-preserved highlight, got %q", result)
	}
}

func TestHighlighter_PreservesContext(t *testing.T) {
	h := DefaultHighlighter()
	result := h.Highlight("the quick brown fox", []string{"quick"})
	if !strings.HasPrefix(result, "the ") {
		t.Errorf("expected text before highlight preserved, got %q", result)
	}
	if !strings.HasSuffix(result, " brown fox") {
		t.Errorf("expected text after highlight preserved, got %q", result)
	}
}

func TestHighlighter_HighlightFields(t *testing.T) {
	h := DefaultHighlighter()
	doc := document.NewDocument("doc1")
	doc.AddField(document.NewTextField("title", "Search Engine"))
	doc.AddField(document.NewTextField("body", "Full text search"))

	result := h.HighlightFields(doc, []string{"search"})
	if _, ok := result["title"]; !ok {
		t.Error("expected title in results")
	}
	if _, ok := result["body"]; !ok {
		t.Error("expected body in results")
	}
}

func TestSnippetExtractor_BasicExtract(t *testing.T) {
	se := DefaultSnippetExtractor()
	text := "Search engines are powerful. They index documents for fast retrieval. Users can search for anything."
	snippet := se.Extract(text, []string{"search"})

	if snippet == "" {
		t.Fatal("expected non-empty snippet")
	}
	if !strings.Contains(snippet, "<b>") {
		t.Errorf("expected highlighted text, got %q", snippet)
	}
}

func TestSnippetExtractor_EmptyText(t *testing.T) {
	se := DefaultSnippetExtractor()
	snippet := se.Extract("", []string{"test"})
	if snippet != "" {
		t.Errorf("expected empty snippet, got %q", snippet)
	}
}

func TestSnippetExtractor_NoQueryTerms(t *testing.T) {
	se := DefaultSnippetExtractor()
	text := "Hello World"
	snippet := se.Extract(text, nil)
	if snippet != text {
		t.Errorf("expected original text, got %q", snippet)
	}
}

func TestSnippetExtractor_LongText(t *testing.T) {
	se := NewSnippetExtractor(SnippetConfig{
		MaxLength:    50,
		MaxFragments: 2,
		Separator:    " ... ",
		PreTag:       "<b>",
		PostTag:      "</b>",
	}, analyzer.StandardAnalyzer())

	text := "The first sentence about search. The second sentence about indexing. The third sentence about search engines. The fourth sentence about databases."
	snippet := se.Extract(text, []string{"search"})

	if len(snippet) == 0 {
		t.Fatal("expected non-empty snippet")
	}
}

func TestSnippetExtractor_ExtractMultiple(t *testing.T) {
	se := DefaultSnippetExtractor()
	text := "Search is fast. Indexing is important. Search engines rank results."
	snippets := se.ExtractMultiple(text, []string{"search"})

	if len(snippets) == 0 {
		t.Fatal("expected at least 1 snippet")
	}
}

func TestSnippetExtractor_BestFragment(t *testing.T) {
	se := DefaultSnippetExtractor()
	text := "This is unrelated. Search engines index documents. Full text search is powerful."
	snippet := se.Extract(text, []string{"search"})

	if !strings.Contains(strings.ToLower(snippet), "search") {
		t.Errorf("expected snippet to contain query term, got %q", snippet)
	}
}

func TestSplitSentences_Basic(t *testing.T) {
	sentences := splitSentences("Hello world. How are you? I'm fine!")
	if len(sentences) != 3 {
		t.Fatalf("expected 3 sentences, got %d: %v", len(sentences), sentences)
	}
}

func TestSplitSentences_NoEndPunctuation(t *testing.T) {
	sentences := splitSentences("Hello world")
	if len(sentences) != 1 {
		t.Fatalf("expected 1 sentence, got %d", len(sentences))
	}
}

func TestSplitSentences_Empty(t *testing.T) {
	sentences := splitSentences("")
	if len(sentences) != 0 {
		t.Fatalf("expected 0 sentences, got %d", len(sentences))
	}
}

func TestTruncate_Short(t *testing.T) {
	result := truncate("hello", 10)
	if result != "hello" {
		t.Errorf("expected unchanged, got %q", result)
	}
}

func TestTruncate_Long(t *testing.T) {
	result := truncate("hello world this is a long text", 15)
	if len(result) > 20 {
		t.Errorf("expected truncated text, got %q (len=%d)", result, len(result))
	}
	if !strings.HasSuffix(result, "...") {
		t.Errorf("expected trailing ..., got %q", result)
	}
}

func TestDefaultSnippetConfig(t *testing.T) {
	cfg := DefaultSnippetConfig()
	if cfg.MaxLength != 150 {
		t.Errorf("expected MaxLength 150, got %d", cfg.MaxLength)
	}
	if cfg.MaxFragments != 3 {
		t.Errorf("expected MaxFragments 3, got %d", cfg.MaxFragments)
	}
}

func TestMergeOverlapping(t *testing.T) {
	spans := []span{
		{0, 5},
		{3, 8},
		{10, 15},
	}
	merged := mergeOverlapping(spans)
	if len(merged) != 2 {
		t.Fatalf("expected 2 merged spans, got %d", len(merged))
	}
	if merged[0].start != 0 || merged[0].end != 8 {
		t.Errorf("first merged span: expected [0:8], got [%d:%d]", merged[0].start, merged[0].end)
	}
}