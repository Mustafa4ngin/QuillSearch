package scorer

import (
	"strings"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/analyzer"
	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
	"github.com/Mustafa4ngin/QuillSearch/pkg/index"
)

func makeExplainTestIndex() *index.InvertedIndex {
	fa := analyzer.NewFieldAnalyzers(analyzer.StandardAnalyzer())
	idx := index.NewInvertedIndex(fa)

	docs := []struct {
		id   string
		body string
	}{
		{"d1", "the quick brown fox jumps over the lazy dog"},
		{"d2", "search engine indexing is fast and efficient"},
		{"d3", "full text search with inverted index"},
	}

	for _, d := range docs {
		doc := document.NewDocument(d.id)
		doc.AddField(document.NewTextField("body", d.body))
		idx.IndexDocument(doc)
	}
	return idx
}

func TestExplainBM25_Basic(t *testing.T) {
	idx := makeExplainTestIndex()
	bm25 := NewBM25()

	expl := ExplainBM25(bm25, idx, 1, "body", []string{"search"}, 1.0)

	if expl.Value <= 0 {
		t.Errorf("expected positive score, got %f", expl.Value)
	}
	if len(expl.Children) != 1 {
		t.Errorf("expected 1 child (one term), got %d", len(expl.Children))
	}
	if len(expl.Children[0].Children) < 3 {
		t.Errorf("expected at least 3 sub-explanations, got %d", len(expl.Children[0].Children))
	}
}

func TestExplainBM25_MultiTerm(t *testing.T) {
	idx := makeExplainTestIndex()
	bm25 := NewBM25()

	expl := ExplainBM25(bm25, idx, 1, "body", []string{"search", "engine"}, 1.0)

	if len(expl.Children) != 2 {
		t.Errorf("expected 2 children (two terms), got %d", len(expl.Children))
	}
	if expl.Value <= 0 {
		t.Error("expected positive total score")
	}
}

func TestExplainBM25_MissingTerm(t *testing.T) {
	idx := makeExplainTestIndex()
	bm25 := NewBM25()

	expl := ExplainBM25(bm25, idx, 0, "body", []string{"nonexistent"}, 1.0)

	if expl.Value != 0 {
		t.Errorf("expected 0 score for missing term, got %f", expl.Value)
	}
	if len(expl.Children) != 1 {
		t.Errorf("expected 1 child, got %d", len(expl.Children))
	}
}

func TestExplainBM25_TermNotInDoc(t *testing.T) {
	idx := makeExplainTestIndex()
	bm25 := NewBM25()

	// doc 0 doesn't contain "search"
	expl := ExplainBM25(bm25, idx, 0, "body", []string{"search"}, 1.0)

	if expl.Value != 0 {
		t.Errorf("expected 0 score for doc without term, got %f", expl.Value)
	}
}

func TestExplanation_String(t *testing.T) {
	idx := makeExplainTestIndex()
	bm25 := NewBM25()

	expl := ExplainBM25(bm25, idx, 1, "body", []string{"search"}, 1.0)
	str := expl.String()

	if str == "" {
		t.Error("expected non-empty explanation string")
	}
	if !strings.Contains(str, "BM25") {
		t.Error("expected 'BM25' in explanation string")
	}
	if !strings.Contains(str, "IDF") {
		t.Error("expected 'IDF' in explanation string")
	}
}

func TestExplainScore_Convenience(t *testing.T) {
	idx := makeExplainTestIndex()
	expl := ExplainScore(idx, 1, "body", []string{"search"})

	if expl == nil {
		t.Fatal("expected non-nil explanation")
	}
	if expl.Value <= 0 {
		t.Errorf("expected positive score, got %f", expl.Value)
	}
}

func TestNewExplanation(t *testing.T) {
	e := NewExplanation(1.5, "test")
	if e.Value != 1.5 || e.Description != "test" {
		t.Error("unexpected explanation values")
	}
	if len(e.Children) != 0 {
		t.Errorf("expected 0 children, got %d", len(e.Children))
	}
}

func TestExplanation_AddChild(t *testing.T) {
	parent := NewExplanation(1.0, "parent")
	child := NewExplanation(0.5, "child")
	parent.AddChild(child)

	if len(parent.Children) != 1 {
		t.Errorf("expected 1 child, got %d", len(parent.Children))
	}
}
