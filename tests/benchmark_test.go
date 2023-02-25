package tests

import (
	"fmt"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/analyzer"
	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
	"github.com/Mustafa4ngin/QuillSearch/pkg/engine"
	"github.com/Mustafa4ngin/QuillSearch/pkg/index"
	"github.com/Mustafa4ngin/QuillSearch/pkg/scorer"
	"github.com/Mustafa4ngin/QuillSearch/pkg/suggest"
	"github.com/Mustafa4ngin/QuillSearch/pkg/tokenizer"
)

func BenchmarkStandardTokenizer(b *testing.B) {
	tok := tokenizer.NewStandardTokenizer()
	text := "The quick brown fox jumps over the lazy dog and runs across the meadow"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tok.Tokenize(text)
	}
}

func BenchmarkStandardAnalyzer(b *testing.B) {
	a := analyzer.StandardAnalyzer()
	text := "The quick brown fox jumps over the lazy dog and runs across the meadow"
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.Analyze(text)
	}
}

func BenchmarkStemmer(b *testing.B) {
	st := tokenizer.NewStemmer()
	words := []string{"running", "swimming", "organization", "generalization", "caresses"}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, w := range words {
			st.Stem(w)
		}
	}
}

func BenchmarkIndex_100Docs(b *testing.B) {
	fa := analyzer.NewFieldAnalyzers(analyzer.StandardAnalyzer())

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		idx := index.NewInvertedIndex(fa)
		for j := 0; j < 100; j++ {
			doc := makeTestDoc(j)
			idx.IndexDocument(doc)
		}
	}
}

func BenchmarkIndex_1000Docs(b *testing.B) {
	fa := analyzer.NewFieldAnalyzers(analyzer.StandardAnalyzer())

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		idx := index.NewInvertedIndex(fa)
		for j := 0; j < 1000; j++ {
			doc := makeTestDoc(j)
			idx.IndexDocument(doc)
		}
	}
}

func BenchmarkSearch_SimpleQuery(b *testing.B) {
	e := engine.New(engine.DefaultConfig())
	for i := 0; i < 1000; i++ {
		e.Index(fmt.Sprintf("doc%d", i), map[string]string{
			"body": fmt.Sprintf("document %d about search engine technology and information retrieval topic %d", i, i%20),
		})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.Search("search", 10)
	}
}

func BenchmarkSearch_BooleanQuery(b *testing.B) {
	e := engine.New(engine.DefaultConfig())
	for i := 0; i < 1000; i++ {
		e.Index(fmt.Sprintf("doc%d", i), map[string]string{
			"body": fmt.Sprintf("document %d about search engine technology and information retrieval topic %d", i, i%20),
		})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.Search("search AND engine", 10)
	}
}

func BenchmarkSearch_PhraseQuery(b *testing.B) {
	e := engine.New(engine.DefaultConfig())
	for i := 0; i < 500; i++ {
		e.Index(fmt.Sprintf("doc%d", i), map[string]string{
			"body": fmt.Sprintf("document %d about search engine technology topic %d", i, i%20),
		})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		e.Search(`"search engine"`, 10)
	}
}

func BenchmarkBM25_Score(b *testing.B) {
	s := scorer.NewBM25()
	params := scorer.ScoreParams{
		TermFreq:    3,
		DocFreq:     100,
		DocCount:    10000,
		FieldLength: 150,
		AvgFieldLen: 200,
		Boost:       1.0,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Score(params)
	}
}

func BenchmarkTrieSuggest(b *testing.B) {
	trie := suggest.NewTrie()
	words := []string{
		"search", "server", "service", "serialize", "session",
		"database", "dataframe", "dashboard", "daemon", "debug",
		"index", "interface", "implement", "import", "integer",
	}
	for _, w := range words {
		trie.Insert(w, "")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		trie.Suggest("ser", 5)
	}
}

func BenchmarkPostingListIntersect(b *testing.B) {
	a := index.NewPostingList("term1")
	bb := index.NewPostingList("term2")
	for i := uint64(0); i < 1000; i++ {
		a.Add(i*2, nil)
		bb.Add(i*3, nil)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.Intersect(bb)
	}
}

func BenchmarkPostingListUnion(b *testing.B) {
	a := index.NewPostingList("term1")
	bb := index.NewPostingList("term2")
	for i := uint64(0); i < 1000; i++ {
		a.Add(i*2, nil)
		bb.Add(i*3, nil)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.Union(bb)
	}
}

func BenchmarkNGramTokenizer(b *testing.B) {
	tok := tokenizer.NewNGramTokenizer(2, 4)
	text := "The quick brown fox"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tok.Tokenize(text)
	}
}

func BenchmarkSkipList_Insert(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl := index.NewSkipList()
		for j := uint64(0); j < 100; j++ {
			sl.Insert(j, nil)
		}
	}
}

func BenchmarkSkipList_Search(b *testing.B) {
	sl := index.NewSkipList()
	for j := uint64(0); j < 10000; j++ {
		sl.Insert(j, nil)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sl.Search(uint64(i % 10000))
	}
}

func makeTestDoc(i int) *document.Document {
	doc := document.NewDocument(fmt.Sprintf("doc%d", i))
	doc.AddField(document.NewTextField("title", fmt.Sprintf("Document Title %d", i)))
	doc.AddField(document.NewTextField("body", fmt.Sprintf(
		"This is document number %d about search engines and information retrieval. It discusses topic %d including indexing, scoring, and ranking.",
		i, i%10)))
	return doc
}