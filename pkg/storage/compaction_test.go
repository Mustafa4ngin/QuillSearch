package storage

import (
	"path/filepath"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/index"
)

func TestCompactor_MarkDeleted(t *testing.T) {
	c := NewCompactor(tempDir(t), DefaultCompactorConfig())

	c.MarkDeleted(1)
	c.MarkDeleted(5)

	if !c.IsDeleted(1) {
		t.Error("expected doc 1 to be deleted")
	}
	if c.IsDeleted(2) {
		t.Error("expected doc 2 to not be deleted")
	}
	if c.DeletedCount() != 2 {
		t.Errorf("expected 2 deleted, got %d", c.DeletedCount())
	}
}

func TestCompactor_NeedsCompaction(t *testing.T) {
	c := NewCompactor(tempDir(t), CompactorConfig{MinSegments: 3, MaxSegmentSize: 1 << 30})

	// Too few segments
	segs := []SegmentInfo{
		{Meta: SegmentMeta{ByteSize: 100}},
		{Meta: SegmentMeta{ByteSize: 200}},
	}
	if c.NeedsCompaction(segs) {
		t.Error("should not need compaction with < minSegments")
	}

	// Enough segments with deleted docs
	c.MarkDeleted(1)
	segs = append(segs, SegmentInfo{Meta: SegmentMeta{ByteSize: 300}})
	if !c.NeedsCompaction(segs) {
		t.Error("should need compaction with deleted docs")
	}
}

func TestCompactor_SelectSegments(t *testing.T) {
	c := NewCompactor(tempDir(t), CompactorConfig{MinSegments: 2, MaxSegmentSize: 1000})

	segs := []SegmentInfo{
		{Meta: SegmentMeta{ByteSize: 100}},
		{Meta: SegmentMeta{ByteSize: 200}},
		{Meta: SegmentMeta{ByteSize: 5000}}, // too large
	}

	selected := c.SelectSegments(segs)
	if len(selected) != 2 {
		t.Errorf("expected 2 selected segments, got %d", len(selected))
	}
}

func TestCompactor_Compact(t *testing.T) {
	dir := tempDir(t)

	// Create segments
	path1 := filepath.Join(dir, "comp1.seg")
	w1, _ := NewSegmentWriter(path1)
	pl1 := index.NewPostingList("hello")
	pl1.Add(1, []uint32{0})
	w1.AddTerm("hello", pl1.Encode(), 1, 1)
	w1.SetDocCount(1)
	w1.Finalize()

	path2 := filepath.Join(dir, "comp2.seg")
	w2, _ := NewSegmentWriter(path2)
	pl2 := index.NewPostingList("world")
	pl2.Add(2, []uint32{0})
	w2.AddTerm("world", pl2.Encode(), 2, 2)
	w2.SetDocCount(1)
	w2.Finalize()

	c := NewCompactor(dir, DefaultCompactorConfig())
	c.MarkDeleted(99) // mark a doc not in segments

	outPath, meta, err := c.Compact(dir, 100, []string{path1, path2})
	if err != nil {
		t.Fatal(err)
	}
	if outPath == "" {
		t.Error("expected non-empty output path")
	}
	if meta.TermCount != 2 {
		t.Errorf("expected 2 terms, got %d", meta.TermCount)
	}

	stats := c.LastStats()
	if stats.SegmentsBefore != 2 {
		t.Errorf("expected 2 segments before, got %d", stats.SegmentsBefore)
	}
	if stats.SegmentsAfter != 1 {
		t.Errorf("expected 1 segment after, got %d", stats.SegmentsAfter)
	}
	if stats.String() == "" {
		t.Error("expected non-empty stats string")
	}
}

func TestCompactor_IsRunning(t *testing.T) {
	c := NewCompactor(tempDir(t), DefaultCompactorConfig())
	if c.IsRunning() {
		t.Error("expected not running initially")
	}
}

func TestCompactor_CleanupDeletedFiles(t *testing.T) {
	dir := tempDir(t)
	path := filepath.Join(dir, "del.seg")
	w, _ := NewSegmentWriter(path)
	w.AddTerm("x", []byte{1}, 1, 1)
	w.SetDocCount(1)
	w.Finalize()

	c := NewCompactor(dir, DefaultCompactorConfig())
	err := c.CleanupDeletedFiles([]string{path})
	if err != nil {
		t.Fatal(err)
	}

	// Verify file is gone
	_, err = OpenSegmentReader(path)
	if err == nil {
		t.Error("expected error opening deleted segment")
	}
}