package storage

import (
	"path/filepath"
	"testing"
)

func TestSegmentBloomWriter_Basic(t *testing.T) {
	dir := tempDir(t)
	path := filepath.Join(dir, "bloom.seg")

	sbw, err := NewSegmentBloomWriter(path, 100)
	if err != nil {
		t.Fatal(err)
	}

	sbw.AddTerm("hello", []byte{1, 2, 3}, 1, 1)
	sbw.AddTerm("world", []byte{4, 5, 6}, 2, 2)
	sbw.SetDocCount(2)

	meta, bloom, err := sbw.Finalize()
	if err != nil {
		t.Fatal(err)
	}

	if meta.TermCount != 2 {
		t.Errorf("expected 2 terms, got %d", meta.TermCount)
	}
	if !bloom.Contains("hello") {
		t.Error("bloom filter should contain 'hello'")
	}
	if !bloom.Contains("world") {
		t.Error("bloom filter should contain 'world'")
	}
	if bloom.Contains("missing") {
		// Possible false positive, but unlikely with 100 expected items
		t.Log("possible false positive for 'missing'")
	}
}

func TestSegmentBloomReader_MayContain(t *testing.T) {
	dir := tempDir(t)
	path := filepath.Join(dir, "bloom_read.seg")

	sbw, _ := NewSegmentBloomWriter(path, 100)
	sbw.AddTerm("alpha", []byte{1}, 1, 1)
	sbw.AddTerm("beta", []byte{2}, 2, 2)
	sbw.AddTerm("gamma", []byte{3}, 3, 3)
	sbw.SetDocCount(3)
	_, bloom, _ := sbw.Finalize()

	reader, err := OpenSegmentReader(path)
	if err != nil {
		t.Fatal(err)
	}

	sbr := NewSegmentBloomReader(reader, bloom)

	if !sbr.MayContain("alpha") {
		t.Error("should may-contain alpha")
	}
	if !sbr.MayContain("beta") {
		t.Error("should may-contain beta")
	}

	data := sbr.GetTerm("alpha")
	if data == nil {
		t.Error("expected data for alpha")
	}

	if sbr.TermCount() != 3 {
		t.Errorf("expected 3 terms, got %d", sbr.TermCount())
	}
}

func TestOpenSegmentBloomReader(t *testing.T) {
	dir := tempDir(t)
	path := filepath.Join(dir, "auto_bloom.seg")

	w, _ := NewSegmentWriter(path)
	w.AddTerm("foo", []byte{10}, 1, 1)
	w.AddTerm("bar", []byte{20}, 2, 2)
	w.SetDocCount(2)
	w.Finalize()

	sbr, err := OpenSegmentBloomReader(path)
	if err != nil {
		t.Fatal(err)
	}

	if !sbr.MayContain("foo") {
		t.Error("should contain foo")
	}
	if !sbr.MayContain("bar") {
		t.Error("should contain bar")
	}

	data := sbr.GetTerm("foo")
	if data == nil {
		t.Error("expected data for foo")
	}

	fpRate := sbr.FalsePositiveRate()
	if fpRate < 0 || fpRate > 1 {
		t.Errorf("FP rate out of range: %f", fpRate)
	}
}

func TestSegmentBloomIndex_Search(t *testing.T) {
	dir := tempDir(t)

	// Create two segments
	path1 := filepath.Join(dir, "idx1.seg")
	sbw1, _ := NewSegmentBloomWriter(path1, 10)
	sbw1.AddTerm("search", []byte{1}, 1, 1)
	sbw1.AddTerm("engine", []byte{2}, 1, 1)
	sbw1.SetDocCount(1)
	_, bloom1, _ := sbw1.Finalize()

	path2 := filepath.Join(dir, "idx2.seg")
	sbw2, _ := NewSegmentBloomWriter(path2, 10)
	sbw2.AddTerm("search", []byte{3}, 2, 2)
	sbw2.AddTerm("index", []byte{4}, 2, 2)
	sbw2.SetDocCount(1)
	_, bloom2, _ := sbw2.Finalize()

	r1, _ := OpenSegmentReader(path1)
	r2, _ := OpenSegmentReader(path2)

	sbi := NewSegmentBloomIndex()
	sbi.AddReader(NewSegmentBloomReader(r1, bloom1))
	sbi.AddReader(NewSegmentBloomReader(r2, bloom2))

	if sbi.SegmentCount() != 2 {
		t.Errorf("expected 2 segments, got %d", sbi.SegmentCount())
	}

	results := sbi.SearchTerm("search")
	if len(results) != 2 {
		t.Errorf("expected 2 results for 'search', got %d", len(results))
	}

	results = sbi.SearchTerm("engine")
	if len(results) != 1 {
		t.Errorf("expected 1 result for 'engine', got %d", len(results))
	}

	filtered := sbi.FilteredSegments("engine")
	if filtered != 1 {
		t.Errorf("expected 1 filtered segment for 'engine', got %d", filtered)
	}
}

func TestSegmentBloomWriter_DefaultExpected(t *testing.T) {
	dir := tempDir(t)
	path := filepath.Join(dir, "default.seg")

	sbw, err := NewSegmentBloomWriter(path, 0) // 0 should default
	if err != nil {
		t.Fatal(err)
	}
	sbw.AddTerm("test", []byte{1}, 1, 1)
	sbw.SetDocCount(1)

	bf := sbw.BloomFilter()
	if bf == nil {
		t.Error("expected non-nil bloom filter")
	}
	if !bf.Contains("test") {
		t.Error("bloom should contain test")
	}

	_, _, err = sbw.Finalize()
	if err != nil {
		t.Fatal(err)
	}
}