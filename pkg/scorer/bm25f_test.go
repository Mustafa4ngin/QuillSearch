package scorer

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/analyzer"
	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
	"github.com/Mustafa4ngin/QuillSearch/pkg/index"
)

func makeBM25FTestIndex() *index.InvertedIndex {
	fa := analyzer.NewFieldAnalyzers(analyzer.StandardAnalyzer())
	idx := index.NewInvertedIndex(fa)

	docs := []struct {
		id    string
		title string
		body  string
	}{
		{"d1", "search engine optimization", "techniques for improving search rankings"},
		{"d2", "database design", "how to search databases efficiently"},
		{"d3", "search algorithms", "search algorithms are fast"},
	}

	for _, d := range docs {
		doc := document.NewDocument(d.id)
		doc.AddField(document.NewTextField("title", d.title))
		doc.AddField(document.NewTextField("body", d.body))
		idx.IndexDocument(doc)
	}

	return idx
}

func TestBM25F_Name(t *testing.T) {
	s := NewBM25F(1.2)
	if s.Name() != "BM25F" {
		t.Errorf("expected 'BM25F', got %q", s.Name())
	}
}

func TestBM25F_AddField(t *testing.T) {
	s := NewBM25F(1.2)
	s.AddField("title", 2.0, 0.75)
	s.AddField("body", 1.0, 0.75)

	if len(s.FieldConfigs) != 2 {
		t.Errorf("expected 2 field configs, got %d", len(s.FieldConfigs))
	}
	if s.FieldConfigs["title"].Boost != 2.0 {
		t.Errorf("expected title boost 2.0, got %f", s.FieldConfigs["title"].Boost)
	}
}

func TestBM25F_ScoreDocument(t *testing.T) {
	idx := makeBM25FTestIndex()
	s := NewBM25F(1.2).
		AddField("title", 2.0, 0.75).
		AddField("body", 1.0, 0.75)

	// d1 and d3 have "search" in title; d1 and d2 have "search" in body
	// d1 should score highest because it has "search" in both fields
	scoreD1 := s.ScoreDocument(idx, 0, []string{"search"})
	scoreD2 := s.ScoreDocument(idx, 1, []string{"search"})
	scoreD3 := s.ScoreDocument(idx, 2, []string{"search"})

	if scoreD1 <= 0 {
		t.Error("expected positive score for d1")
	}
	if scoreD2 <= 0 {
		t.Error("expected positive score for d2")
	}
	// d1 should score higher than d2 because d1 has search in title (boosted)
	if scoreD1 <= scoreD2 {
		t.Errorf("expected d1 score (%f) > d2 score (%f) due to title boost", scoreD1, scoreD2)
	}

	_ = scoreD3 // d3 also has search in both title and body
}

func TestBM25F_RankDocuments(t *testing.T) {
	idx := makeBM25FTestIndex()
	s := NewBM25F(1.2).
		AddField("title", 2.0, 0.75).
		AddField("body", 1.0, 0.75)

	docIDs := []uint64{0, 1, 2}
	ranked := s.RankDocuments(idx, docIDs, "body", []string{"search"}, 1.0)

	if len(ranked) == 0 {
		t.Fatal("expected ranked results")
	}
	// Results should be sorted by score descending
	for i := 1; i < len(ranked); i++ {
		if ranked[i].Score > ranked[i-1].Score {
			t.Errorf("results not sorted: [%d]=%f > [%d]=%f", i, ranked[i].Score, i-1, ranked[i-1].Score)
		}
	}
}

func TestBM25F_Score_SingleField(t *testing.T) {
	s := NewBM25F(1.2)
	score := s.Score(ScoreParams{
		TermFreq:    2,
		DocFreq:     5,
		DocCount:    100,
		FieldLength: 10,
		AvgFieldLen: 15,
		Boost:       1.0,
	})
	if score <= 0 {
		t.Errorf("expected positive score, got %f", score)
	}
}

func TestBM25F_NoFieldConfigs_Fallback(t *testing.T) {
	idx := makeBM25FTestIndex()
	s := NewBM25F(1.2) // no fields configured

	ranked := s.RankDocuments(idx, []uint64{0, 1}, "body", []string{"search"}, 1.0)
	if len(ranked) == 0 {
		t.Error("expected results even without field configs (fallback)")
	}
}
