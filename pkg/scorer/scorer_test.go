package scorer

import (
	"math"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/analyzer"
	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
	"github.com/Mustafa4ngin/QuillSearch/pkg/index"
)

func makeScoreIdx() *index.InvertedIndex {
	fa := analyzer.NewFieldAnalyzers(analyzer.StandardAnalyzer())
	idx := index.NewInvertedIndex(fa)

	docs := []struct {
		id   string
		body string
	}{
		{"d1", "search engine search engine search"},
		{"d2", "text search is important"},
		{"d3", "full text search with inverted index data structures"},
		{"d4", "machine learning deep learning artificial intelligence"},
		{"d5", "information retrieval and search engine optimization"},
	}

	for _, d := range docs {
		doc := document.NewDocument(d.id)
		doc.AddField(document.NewTextField("body", d.body))
		idx.IndexDocument(doc)
	}

	return idx
}

func TestBM25_BasicScore(t *testing.T) {
	s := NewBM25()
	params := ScoreParams{
		TermFreq:    3,
		DocFreq:     2,
		DocCount:    100,
		FieldLength: 10,
		AvgFieldLen: 10,
		Boost:       1.0,
	}

	score := s.Score(params)
	if score <= 0 {
		t.Errorf("expected positive score, got %f", score)
	}
}

func TestBM25_ZeroDocFreq(t *testing.T) {
	s := NewBM25()
	params := ScoreParams{
		TermFreq: 1,
		DocFreq:  0,
		DocCount: 100,
		Boost:    1.0,
	}
	score := s.Score(params)
	if score != 0 {
		t.Errorf("expected 0 for zero doc freq, got %f", score)
	}
}

func TestBM25_HighTFSaturation(t *testing.T) {
	s := NewBM25()
	lowTF := s.Score(ScoreParams{TermFreq: 1, DocFreq: 10, DocCount: 100, FieldLength: 10, AvgFieldLen: 10, Boost: 1})
	highTF := s.Score(ScoreParams{TermFreq: 100, DocFreq: 10, DocCount: 100, FieldLength: 10, AvgFieldLen: 10, Boost: 1})

	ratio := highTF / lowTF
	if ratio > 5 {
		t.Errorf("BM25 should saturate: lowTF=%f, highTF=%f, ratio=%f", lowTF, highTF, ratio)
	}
}

func TestBM25_LengthNormalization(t *testing.T) {
	s := NewBM25()
	shortDoc := s.Score(ScoreParams{TermFreq: 1, DocFreq: 10, DocCount: 100, FieldLength: 5, AvgFieldLen: 20, Boost: 1})
	longDoc := s.Score(ScoreParams{TermFreq: 1, DocFreq: 10, DocCount: 100, FieldLength: 50, AvgFieldLen: 20, Boost: 1})

	if shortDoc <= longDoc {
		t.Errorf("shorter docs should score higher: short=%f, long=%f", shortDoc, longDoc)
	}
}

func TestBM25_BoostMultiplier(t *testing.T) {
	s := NewBM25()
	base := s.Score(ScoreParams{TermFreq: 2, DocFreq: 5, DocCount: 100, FieldLength: 10, AvgFieldLen: 10, Boost: 1.0})
	boosted := s.Score(ScoreParams{TermFreq: 2, DocFreq: 5, DocCount: 100, FieldLength: 10, AvgFieldLen: 10, Boost: 2.0})

	if math.Abs(boosted-base*2) > 0.001 {
		t.Errorf("boost should multiply score: base=%f, boosted=%f", base, boosted)
	}
}

func TestBM25_CustomParams(t *testing.T) {
	s := NewBM25WithParams(2.0, 0.5)
	score := s.Score(ScoreParams{TermFreq: 3, DocFreq: 10, DocCount: 100, FieldLength: 10, AvgFieldLen: 10, Boost: 1.0})
	if score <= 0 {
		t.Errorf("expected positive score with custom params, got %f", score)
	}
}

func TestBM25_ScoreMultiTerm(t *testing.T) {
	idx := makeScoreIdx()
	s := NewBM25()

	docID, _ := idx.ResolveDocID("d1")
	score := s.ScoreMultiTerm(idx, docID, "body", []string{"search", "engine"}, 1.0)
	if score <= 0 {
		t.Errorf("expected positive multi-term score for d1, got %f", score)
	}
}

func TestBM25_RankDocuments(t *testing.T) {
	idx := makeScoreIdx()
	s := NewBM25()

	var docIDs []uint64
	for i := 0; i < int(idx.DocCount()); i++ {
		docIDs = append(docIDs, uint64(i))
	}

	results := s.RankDocuments(idx, docIDs, "body", []string{"search"}, 1.0)
	if len(results) == 0 {
		t.Fatal("expected results for 'search'")
	}

	for i := 1; i < len(results); i++ {
		if results[i].Score > results[i-1].Score {
			t.Errorf("results not sorted: [%d]=%f > [%d]=%f", i, results[i].Score, i-1, results[i-1].Score)
		}
	}
}

func TestBM25_Name(t *testing.T) {
	s := NewBM25()
	if s.Name() != "BM25" {
		t.Errorf("expected 'BM25', got %q", s.Name())
	}
}

func TestTFIDF_BasicScore(t *testing.T) {
	s := NewTFIDF()
	params := ScoreParams{
		TermFreq: 3,
		DocFreq:  2,
		DocCount: 100,
		Boost:    1.0,
	}

	score := s.Score(params)
	if score <= 0 {
		t.Errorf("expected positive score, got %f", score)
	}
}

func TestTFIDF_LogTF(t *testing.T) {
	s := NewTFIDFCustom(TFLog, IDFSmooth)
	tf1 := s.Score(ScoreParams{TermFreq: 1, DocFreq: 1, DocCount: 10, Boost: 1})
	tf10 := s.Score(ScoreParams{TermFreq: 10, DocFreq: 1, DocCount: 10, Boost: 1})

	ratio := tf10 / tf1
	if ratio > 4 {
		t.Errorf("log TF should dampen: tf1=%f, tf10=%f, ratio=%f", tf1, tf10, ratio)
	}
}

func TestTFIDF_BooleanTF(t *testing.T) {
	s := NewTFIDFCustom(TFBoolean, IDFStandard)
	score := s.Score(ScoreParams{TermFreq: 5, DocFreq: 1, DocCount: 10, Boost: 1})
	score2 := s.Score(ScoreParams{TermFreq: 100, DocFreq: 1, DocCount: 10, Boost: 1})

	if score != score2 {
		t.Errorf("boolean TF should give same score regardless of frequency: %f vs %f", score, score2)
	}
}

func TestTFIDF_ZeroTF(t *testing.T) {
	s := NewTFIDFCustom(TFLog, IDFSmooth)
	score := s.Score(ScoreParams{TermFreq: 0, DocFreq: 1, DocCount: 10, Boost: 1})
	if score != 0 {
		t.Errorf("expected 0 for zero TF, got %f", score)
	}
}

func TestTFIDF_IDFProb(t *testing.T) {
	s := NewTFIDFCustom(TFRaw, IDFProb)
	score := s.Score(ScoreParams{TermFreq: 1, DocFreq: 5, DocCount: 100, Boost: 1})
	if score <= 0 {
		t.Errorf("expected positive score for prob IDF, got %f", score)
	}

	allDocs := s.Score(ScoreParams{TermFreq: 1, DocFreq: 100, DocCount: 100, Boost: 1})
	if allDocs != 0 {
		t.Errorf("expected 0 when df=N for prob IDF, got %f", allDocs)
	}
}

func TestTFIDF_ScoreMultiTerm(t *testing.T) {
	idx := makeScoreIdx()
	s := NewTFIDF()

	docID, _ := idx.ResolveDocID("d3")
	score := s.ScoreMultiTerm(idx, docID, "body", []string{"full", "text", "search"}, 1.0)
	if score <= 0 {
		t.Errorf("expected positive multi-term TF-IDF score, got %f", score)
	}
}

func TestTFIDF_RankDocuments(t *testing.T) {
	idx := makeScoreIdx()
	s := NewTFIDF()

	var docIDs []uint64
	for i := 0; i < int(idx.DocCount()); i++ {
		docIDs = append(docIDs, uint64(i))
	}

	results := s.RankDocuments(idx, docIDs, "body", []string{"search"}, 1.0)
	if len(results) == 0 {
		t.Fatal("expected results")
	}

	for i := 1; i < len(results); i++ {
		if results[i].Score > results[i-1].Score {
			t.Errorf("TF-IDF results not sorted: [%d]=%f > [%d]=%f", i, results[i].Score, i-1, results[i-1].Score)
		}
	}
}

func TestTFIDF_Name(t *testing.T) {
	s := NewTFIDF()
	if s.Name() != "TF-IDF" {
		t.Errorf("expected 'TF-IDF', got %q", s.Name())
	}
}

func TestTopN(t *testing.T) {
	docs := []ScoredDoc{
		{DocID: 1, Score: 5.0},
		{DocID: 2, Score: 4.0},
		{DocID: 3, Score: 3.0},
		{DocID: 4, Score: 2.0},
		{DocID: 5, Score: 1.0},
	}

	top3 := TopN(docs, 3)
	if len(top3) != 3 {
		t.Fatalf("expected 3 results, got %d", len(top3))
	}
	if top3[0].DocID != 1 {
		t.Errorf("expected top doc to be 1, got %d", top3[0].DocID)
	}
}

func TestTopN_MoreThanAvailable(t *testing.T) {
	docs := []ScoredDoc{{DocID: 1, Score: 1.0}}
	result := TopN(docs, 10)
	if len(result) != 1 {
		t.Errorf("expected 1 result when requesting more than available, got %d", len(result))
	}
}