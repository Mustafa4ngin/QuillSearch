package index

import (
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/analyzer"
	"github.com/Mustafa4ngin/QuillSearch/pkg/document"
)

func makeTestIndex() *InvertedIndex {
	fa := analyzer.NewFieldAnalyzers(analyzer.StandardAnalyzer())
	return NewInvertedIndex(fa)
}

func makeDoc(id string, fields map[string]string) *document.Document {
	doc := document.NewDocument(id)
	for k, v := range fields {
		doc.AddField(document.NewTextField(k, v))
	}
	return doc
}

func TestInvertedIndex_IndexSingleDoc(t *testing.T) {
	idx := makeTestIndex()
	doc := makeDoc("doc1", map[string]string{"body": "hello world"})
	idx.IndexDocument(doc)

	if idx.DocCount() != 1 {
		t.Fatalf("expected 1 doc, got %d", idx.DocCount())
	}
}

func TestInvertedIndex_SearchTerm(t *testing.T) {
	idx := makeTestIndex()
	idx.IndexDocument(makeDoc("doc1", map[string]string{"body": "hello world"}))
	idx.IndexDocument(makeDoc("doc2", map[string]string{"body": "hello test"}))
	idx.IndexDocument(makeDoc("doc3", map[string]string{"body": "world test"}))

	pl := idx.GetPostingList("body", "hello")
	if pl == nil {
		t.Fatal("expected posting list for 'hello'")
	}
	if pl.DocFreq != 2 {
		t.Errorf("expected doc freq 2 for 'hello', got %d", pl.DocFreq)
	}
}

func TestInvertedIndex_StopWordsRemoved(t *testing.T) {
	idx := makeTestIndex()
	idx.IndexDocument(makeDoc("doc1", map[string]string{"body": "the cat is a pet"}))

	pl := idx.GetPostingList("body", "the")
	if pl != nil {
		t.Error("stop word 'the' should not be in index")
	}

	pl = idx.GetPostingList("body", "cat")
	if pl == nil {
		t.Error("'cat' should be in index")
	}
}

func TestInvertedIndex_DeleteDocument(t *testing.T) {
	idx := makeTestIndex()
	idx.IndexDocument(makeDoc("doc1", map[string]string{"body": "hello world"}))
	idx.IndexDocument(makeDoc("doc2", map[string]string{"body": "hello test"}))

	ok := idx.DeleteDocument("doc1")
	if !ok {
		t.Fatal("expected delete to succeed")
	}

	if idx.DocCount() != 1 {
		t.Errorf("expected 1 doc after delete, got %d", idx.DocCount())
	}

	pl := idx.GetPostingList("body", "world")
	if pl != nil && pl.DocFreq > 0 {
		t.Error("'world' should be removed after deleting doc1")
	}
}

func TestInvertedIndex_DeleteNonexistent(t *testing.T) {
	idx := makeTestIndex()
	ok := idx.DeleteDocument("nonexistent")
	if ok {
		t.Fatal("expected false for nonexistent doc")
	}
}

func TestInvertedIndex_ReindexDocument(t *testing.T) {
	idx := makeTestIndex()
	idx.IndexDocument(makeDoc("doc1", map[string]string{"body": "old content"}))
	idx.IndexDocument(makeDoc("doc1", map[string]string{"body": "new content"}))

	if idx.DocCount() != 1 {
		t.Errorf("expected 1 doc after reindex, got %d", idx.DocCount())
	}

	pl := idx.GetPostingList("body", "old")
	if pl != nil && pl.DocFreq > 0 {
		t.Error("old term should be removed after reindex")
	}

	pl = idx.GetPostingList("body", "new")
	if pl == nil || pl.DocFreq == 0 {
		t.Error("new term should be present")
	}
}

func TestInvertedIndex_MultipleFields(t *testing.T) {
	idx := makeTestIndex()
	doc := document.NewDocument("doc1")
	doc.AddField(document.NewTextField("title", "search engine"))
	doc.AddField(document.NewTextField("body", "full text search"))
	idx.IndexDocument(doc)

	titlePL := idx.GetPostingList("title", "search")
	bodyPL := idx.GetPostingList("body", "search")

	if titlePL == nil {
		t.Error("'search' should be in title")
	}
	if bodyPL == nil {
		t.Error("'search' should be in body")
	}
}

func TestInvertedIndex_StoredFields(t *testing.T) {
	idx := makeTestIndex()
	doc := document.NewDocument("doc1")
	doc.AddField(document.NewTextField("title", "My Title"))
	doc.AddField(document.NewStoredField("url", "http://example.com"))
	idx.IndexDocument(doc)

	docID, ok := idx.ResolveDocID("doc1")
	if !ok {
		t.Fatal("doc1 not found")
	}

	fields := idx.GetStoredFields(docID)
	if fields["title"] != "My Title" {
		t.Errorf("expected stored title, got %q", fields["title"])
	}
	if fields["url"] != "http://example.com" {
		t.Errorf("expected stored url, got %q", fields["url"])
	}
}

func TestInvertedIndex_DocLength(t *testing.T) {
	idx := makeTestIndex()
	idx.IndexDocument(makeDoc("doc1", map[string]string{"body": "one two three"}))

	docID, _ := idx.ResolveDocID("doc1")
	length := idx.DocLength(docID, "body")
	if length != 3 {
		t.Errorf("expected doc length 3, got %d", length)
	}
}

func TestInvertedIndex_AvgDocLength(t *testing.T) {
	idx := makeTestIndex()
	idx.IndexDocument(makeDoc("doc1", map[string]string{"body": "one two"}))
	idx.IndexDocument(makeDoc("doc2", map[string]string{"body": "one two three four"}))

	avg := idx.AvgDocLength("body")
	if avg != 3.0 {
		t.Errorf("expected avg doc length 3.0, got %f", avg)
	}
}

func TestInvertedIndex_Terms(t *testing.T) {
	idx := makeTestIndex()
	idx.IndexDocument(makeDoc("doc1", map[string]string{"body": "hello world"}))

	terms := idx.Terms()
	if len(terms) != 2 {
		t.Fatalf("expected 2 terms, got %d: %v", len(terms), terms)
	}
}

func TestInvertedIndex_FieldTerms(t *testing.T) {
	idx := makeTestIndex()
	doc := document.NewDocument("doc1")
	doc.AddField(document.NewTextField("title", "quick fox"))
	doc.AddField(document.NewTextField("body", "lazy dog"))
	idx.IndexDocument(doc)

	titleTerms := idx.FieldTerms("title")
	bodyTerms := idx.FieldTerms("body")

	if len(titleTerms) != 2 {
		t.Errorf("expected 2 title terms, got %d", len(titleTerms))
	}
	if len(bodyTerms) != 2 {
		t.Errorf("expected 2 body terms, got %d", len(bodyTerms))
	}
}

func TestInvertedIndex_FieldDocFreq(t *testing.T) {
	idx := makeTestIndex()
	idx.IndexDocument(makeDoc("doc1", map[string]string{"body": "hello world"}))
	idx.IndexDocument(makeDoc("doc2", map[string]string{"body": "hello test"}))

	freq := idx.FieldDocFreq("body", "hello")
	if freq != 2 {
		t.Errorf("expected doc freq 2, got %d", freq)
	}
}

func TestPostingList_Add(t *testing.T) {
	pl := NewPostingList("test")
	pl.Add(1, []uint32{0, 5})
	pl.Add(3, []uint32{2})
	pl.Add(2, []uint32{1})

	if pl.DocFreq != 3 {
		t.Fatalf("expected 3 docs, got %d", pl.DocFreq)
	}

	ids := pl.DocIDs()
	expected := []uint64{1, 2, 3}
	for i, id := range ids {
		if id != expected[i] {
			t.Errorf("docID[%d]: expected %d, got %d", i, expected[i], id)
		}
	}
}

func TestPostingList_Intersect(t *testing.T) {
	a := NewPostingList("t")
	a.Add(1, nil)
	a.Add(3, nil)
	a.Add(5, nil)

	b := NewPostingList("t")
	b.Add(2, nil)
	b.Add(3, nil)
	b.Add(5, nil)

	result := a.Intersect(b)
	if result.DocFreq != 2 {
		t.Fatalf("expected 2 docs in intersection, got %d", result.DocFreq)
	}
	ids := result.DocIDs()
	if ids[0] != 3 || ids[1] != 5 {
		t.Errorf("unexpected intersection: %v", ids)
	}
}

func TestPostingList_Union(t *testing.T) {
	a := NewPostingList("t")
	a.Add(1, nil)
	a.Add(3, nil)

	b := NewPostingList("t")
	b.Add(2, nil)
	b.Add(3, nil)

	result := a.Union(b)
	if result.DocFreq != 3 {
		t.Fatalf("expected 3 docs in union, got %d", result.DocFreq)
	}
}

func TestPostingList_Subtract(t *testing.T) {
	a := NewPostingList("t")
	a.Add(1, nil)
	a.Add(2, nil)
	a.Add(3, nil)

	b := NewPostingList("t")
	b.Add(2, nil)

	result := a.Subtract(b)
	if result.DocFreq != 2 {
		t.Fatalf("expected 2 docs after subtraction, got %d", result.DocFreq)
	}
}

func TestPostingList_EncodeDecodeRoundtrip(t *testing.T) {
	pl := NewPostingList("hello")
	pl.Add(3, []uint32{0, 5, 10})
	pl.Add(7, []uint32{2, 8})
	pl.Add(15, []uint32{1})

	encoded := pl.Encode()
	decoded, err := DecodePostingList("hello", encoded)
	if err != nil {
		t.Fatalf("decode error: %v", err)
	}

	if decoded.DocFreq != pl.DocFreq {
		t.Errorf("doc freq mismatch: %d vs %d", decoded.DocFreq, pl.DocFreq)
	}

	for i, p := range decoded.Postings {
		if p.DocID != pl.Postings[i].DocID {
			t.Errorf("posting[%d] docID: expected %d, got %d", i, pl.Postings[i].DocID, p.DocID)
		}
		if p.TermFreq != pl.Postings[i].TermFreq {
			t.Errorf("posting[%d] tf: expected %d, got %d", i, pl.Postings[i].TermFreq, p.TermFreq)
		}
		if len(p.Positions) != len(pl.Postings[i].Positions) {
			t.Errorf("posting[%d] positions length mismatch", i)
		}
	}
}

func TestSkipList_InsertAndSearch(t *testing.T) {
	sl := NewSkipList()
	sl.Insert(10, "ten")
	sl.Insert(5, "five")
	sl.Insert(15, "fifteen")

	v, ok := sl.Search(10)
	if !ok || v.(string) != "ten" {
		t.Errorf("expected 'ten', got %v", v)
	}

	_, ok = sl.Search(7)
	if ok {
		t.Error("expected not found for key 7")
	}
}

func TestSkipList_Delete(t *testing.T) {
	sl := NewSkipList()
	sl.Insert(1, nil)
	sl.Insert(2, nil)
	sl.Insert(3, nil)

	if !sl.Delete(2) {
		t.Fatal("expected delete to return true")
	}
	if sl.Len() != 2 {
		t.Errorf("expected 2 entries, got %d", sl.Len())
	}
	_, ok := sl.Search(2)
	if ok {
		t.Error("deleted key should not be found")
	}
}

func TestSkipList_AdvanceTo(t *testing.T) {
	sl := NewSkipList()
	for i := uint64(0); i < 20; i += 2 {
		sl.Insert(i, i*10)
	}

	key, val, ok := sl.AdvanceTo(5)
	if !ok {
		t.Fatal("expected to find a key >= 5")
	}
	if key != 6 {
		t.Errorf("expected key 6, got %d", key)
	}
	if val.(uint64) != 60 {
		t.Errorf("expected value 60, got %v", val)
	}
}

func TestSkipList_Range(t *testing.T) {
	sl := NewSkipList()
	for i := uint64(1); i <= 10; i++ {
		sl.Insert(i, nil)
	}

	var collected []uint64
	sl.Range(3, 7, func(key uint64, _ interface{}) bool {
		collected = append(collected, key)
		return true
	})

	if len(collected) != 5 {
		t.Fatalf("expected 5 keys in range [3,7], got %d: %v", len(collected), collected)
	}
}

func TestSkipList_Keys(t *testing.T) {
	sl := NewSkipList()
	sl.Insert(5, nil)
	sl.Insert(1, nil)
	sl.Insert(3, nil)

	keys := sl.Keys()
	expected := []uint64{1, 3, 5}
	for i, k := range keys {
		if k != expected[i] {
			t.Errorf("key[%d]: expected %d, got %d", i, expected[i], k)
		}
	}
}

func TestSkipList_UpdateValue(t *testing.T) {
	sl := NewSkipList()
	sl.Insert(1, "old")
	sl.Insert(1, "new")

	v, ok := sl.Search(1)
	if !ok || v.(string) != "new" {
		t.Errorf("expected 'new', got %v", v)
	}
	if sl.Len() != 1 {
		t.Errorf("expected 1 entry, got %d", sl.Len())
	}
}

func TestInvertedIndex_ExternalID_ReverseMap(t *testing.T) {
	idx := makeTestIndex()
	docID := idx.IndexDocument(makeDoc("doc1", map[string]string{"body": "hello"}))

	ext, ok := idx.ExternalID(docID)
	if !ok {
		t.Fatal("expected ExternalID to find doc1")
	}
	if ext != "doc1" {
		t.Errorf("expected 'doc1', got %q", ext)
	}

	_, ok = idx.ExternalID(99999)
	if ok {
		t.Error("expected false for nonexistent internal ID")
	}
}

func TestInvertedIndex_ExternalID_AfterDelete(t *testing.T) {
	idx := makeTestIndex()
	id1 := idx.IndexDocument(makeDoc("doc1", map[string]string{"body": "hello"}))
	id2 := idx.IndexDocument(makeDoc("doc2", map[string]string{"body": "world"}))

	idx.DeleteDocument("doc1")

	_, ok := idx.ExternalID(id1)
	if ok {
		t.Error("deleted doc should not be found via ExternalID")
	}

	ext, ok := idx.ExternalID(id2)
	if !ok || ext != "doc2" {
		t.Error("doc2 should still be accessible")
	}
}

func TestInvertedIndex_AvgDocLength_AfterDelete(t *testing.T) {
	idx := makeTestIndex()
	idx.IndexDocument(makeDoc("doc1", map[string]string{"body": "one two"}))
	idx.IndexDocument(makeDoc("doc2", map[string]string{"body": "one two three four"}))
	idx.IndexDocument(makeDoc("doc3", map[string]string{"body": "one two three four five six"}))

	avg := idx.AvgDocLength("body")
	if avg != 4.0 {
		t.Errorf("expected avg 4.0, got %f", avg)
	}

	idx.DeleteDocument("doc3")
	avg = idx.AvgDocLength("body")
	if avg != 3.0 {
		t.Errorf("expected avg 3.0 after delete, got %f", avg)
	}
}

func TestInvertedIndex_TargetedDelete_PostingCleanup(t *testing.T) {
	idx := makeTestIndex()
	idx.IndexDocument(makeDoc("doc1", map[string]string{"body": "alpha beta"}))
	idx.IndexDocument(makeDoc("doc2", map[string]string{"body": "beta gamma"}))
	idx.IndexDocument(makeDoc("doc3", map[string]string{"body": "gamma delta"}))

	idx.DeleteDocument("doc2")

	if pl := idx.GetPostingList("body", "beta"); pl == nil || pl.DocFreq != 1 {
		t.Error("'beta' should have 1 posting after deleting doc2")
	}
	if pl := idx.GetPostingList("body", "gamma"); pl == nil || pl.DocFreq != 1 {
		t.Error("'gamma' should have 1 posting after deleting doc2")
	}
	if pl := idx.GetPostingList("body", "alpha"); pl == nil || pl.DocFreq != 1 {
		t.Error("'alpha' should be untouched")
	}
	if pl := idx.GetPostingList("body", "delta"); pl == nil || pl.DocFreq != 1 {
		t.Error("'delta' should be untouched")
	}
}

func TestPostingList_Remove(t *testing.T) {
	pl := NewPostingList("test")
	pl.Add(1, []uint32{0})
	pl.Add(3, []uint32{1})
	pl.Add(5, []uint32{2})

	ok := pl.Remove(3)
	if !ok {
		t.Fatal("Remove should return true for existing doc")
	}
	if pl.DocFreq != 2 {
		t.Errorf("expected 2 docs after remove, got %d", pl.DocFreq)
	}

	ok = pl.Remove(99)
	if ok {
		t.Error("Remove should return false for nonexistent doc")
	}

	ids := pl.DocIDs()
	if len(ids) != 2 || ids[0] != 1 || ids[1] != 5 {
		t.Errorf("unexpected doc IDs after remove: %v", ids)
	}
}