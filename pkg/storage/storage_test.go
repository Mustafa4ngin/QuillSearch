package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/Mustafa4ngin/QuillSearch/pkg/index"
)

func tempDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "quillsearch-test-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return dir
}

func TestWAL_AppendAndReplay(t *testing.T) {
	dir := tempDir(t)
	walPath := filepath.Join(dir, "test.wal")

	wal, err := OpenWAL(walPath)
	if err != nil {
		t.Fatal(err)
	}

	entries := []WALEntry{
		{Type: WALEntryIndex, DocID: "doc1", Field: "body", Payload: []byte("hello")},
		{Type: WALEntryIndex, DocID: "doc2", Field: "body", Payload: []byte("world")},
		{Type: WALEntryDelete, DocID: "doc1"},
		{Type: WALEntryCommit},
	}

	for _, e := range entries {
		_, err := wal.Append(e)
		if err != nil {
			t.Fatal(err)
		}
	}

	if err := wal.Sync(); err != nil {
		t.Fatal(err)
	}
	wal.Close()

	wal2, err := OpenWAL(walPath)
	if err != nil {
		t.Fatal(err)
	}
	defer wal2.Close()

	var replayed []WALEntry
	err = wal2.Replay(func(e WALEntry) error {
		replayed = append(replayed, e)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(replayed) != len(entries) {
		t.Fatalf("expected %d entries, got %d", len(entries), len(replayed))
	}

	for i, e := range replayed {
		if e.Type != entries[i].Type {
			t.Errorf("entry[%d] type: expected %d, got %d", i, entries[i].Type, e.Type)
		}
		if e.DocID != entries[i].DocID {
			t.Errorf("entry[%d] docID: expected %q, got %q", i, entries[i].DocID, e.DocID)
		}
	}
}

func TestWAL_SeqNum(t *testing.T) {
	dir := tempDir(t)
	wal, err := OpenWAL(filepath.Join(dir, "test.wal"))
	if err != nil {
		t.Fatal(err)
	}
	defer wal.Close()

	seq1, _ := wal.Append(WALEntry{Type: WALEntryIndex, DocID: "d1"})
	seq2, _ := wal.Append(WALEntry{Type: WALEntryIndex, DocID: "d2"})

	if seq2 != seq1+1 {
		t.Errorf("expected sequential seq nums: %d, %d", seq1, seq2)
	}
}

func TestWAL_Truncate(t *testing.T) {
	dir := tempDir(t)
	wal, err := OpenWAL(filepath.Join(dir, "test.wal"))
	if err != nil {
		t.Fatal(err)
	}

	wal.Append(WALEntry{Type: WALEntryIndex, DocID: "d1"})
	wal.Sync()
	wal.Truncate()

	var count int
	wal.Replay(func(e WALEntry) error {
		count++
		return nil
	})

	if count != 0 {
		t.Errorf("expected 0 entries after truncate, got %d", count)
	}
	wal.Close()
}

func TestSegment_WriteAndRead(t *testing.T) {
	dir := tempDir(t)
	path := filepath.Join(dir, "test.seg")

	writer, err := NewSegmentWriter(path)
	if err != nil {
		t.Fatal(err)
	}

	pl1 := index.NewPostingList("hello")
	pl1.Add(1, []uint32{0, 5})
	pl1.Add(3, []uint32{2})

	pl2 := index.NewPostingList("world")
	pl2.Add(2, []uint32{1})

	writer.AddTerm("hello", pl1.Encode(), 1, 3)
	writer.AddTerm("world", pl2.Encode(), 2, 2)
	writer.SetDocCount(3)

	meta, err := writer.Finalize()
	if err != nil {
		t.Fatal(err)
	}

	if meta.TermCount != 2 {
		t.Errorf("expected 2 terms, got %d", meta.TermCount)
	}
	if meta.DocCount != 3 {
		t.Errorf("expected 3 docs, got %d", meta.DocCount)
	}

	reader, err := OpenSegmentReader(path)
	if err != nil {
		t.Fatal(err)
	}

	if reader.TermCount() != 2 {
		t.Errorf("reader: expected 2 terms, got %d", reader.TermCount())
	}

	data := reader.GetTerm("hello")
	if data == nil {
		t.Fatal("expected posting data for 'hello'")
	}

	decoded, err := index.DecodePostingList("hello", data)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.DocFreq != 2 {
		t.Errorf("expected doc freq 2, got %d", decoded.DocFreq)
	}
}

func TestSegment_Terms(t *testing.T) {
	dir := tempDir(t)
	path := filepath.Join(dir, "test.seg")

	writer, _ := NewSegmentWriter(path)
	writer.AddTerm("beta", []byte{1}, 1, 1)
	writer.AddTerm("alpha", []byte{2}, 1, 1)
	writer.AddTerm("gamma", []byte{3}, 1, 1)
	writer.SetDocCount(1)
	writer.Finalize()

	reader, _ := OpenSegmentReader(path)
	terms := reader.Terms()

	expected := []string{"alpha", "beta", "gamma"}
	for i, term := range terms {
		if term != expected[i] {
			t.Errorf("term[%d]: expected %q, got %q", i, expected[i], term)
		}
	}
}

func TestSegment_BadMagic(t *testing.T) {
	dir := tempDir(t)
	path := filepath.Join(dir, "bad.seg")
	os.WriteFile(path, []byte("not a segment file!!"), 0644)

	_, err := OpenSegmentReader(path)
	if err == nil {
		t.Fatal("expected error for bad magic")
	}
}

func TestMergeSegments(t *testing.T) {
	dir := tempDir(t)

	// Segment 1
	path1 := filepath.Join(dir, "seg1.seg")
	w1, _ := NewSegmentWriter(path1)
	pl1 := index.NewPostingList("hello")
	pl1.Add(1, []uint32{0})
	w1.AddTerm("hello", pl1.Encode(), 1, 1)
	w1.SetDocCount(1)
	w1.Finalize()

	// Segment 2
	path2 := filepath.Join(dir, "seg2.seg")
	w2, _ := NewSegmentWriter(path2)
	pl2 := index.NewPostingList("hello")
	pl2.Add(2, []uint32{0})
	pl3 := index.NewPostingList("world")
	pl3.Add(2, []uint32{1})
	w2.AddTerm("hello", pl2.Encode(), 2, 2)
	w2.AddTerm("world", pl3.Encode(), 2, 2)
	w2.SetDocCount(1)
	w2.Finalize()

	outPath, meta, err := MergeSegments(dir, 100, []string{path1, path2})
	if err != nil {
		t.Fatal(err)
	}

	if meta.TermCount != 2 {
		t.Errorf("merged: expected 2 terms, got %d", meta.TermCount)
	}

	reader, _ := OpenSegmentReader(outPath)
	helloData := reader.GetTerm("hello")
	decoded, _ := index.DecodePostingList("hello", helloData)
	if decoded.DocFreq != 2 {
		t.Errorf("merged 'hello': expected doc freq 2, got %d", decoded.DocFreq)
	}
}

func TestEngine_CreateAndClose(t *testing.T) {
	dir := tempDir(t)
	eng, err := NewEngine(dir)
	if err != nil {
		t.Fatal(err)
	}

	if eng.SegmentCount() != 0 {
		t.Errorf("expected 0 segments, got %d", eng.SegmentCount())
	}

	if err := eng.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestEngine_FlushSegment(t *testing.T) {
	dir := tempDir(t)
	eng, _ := NewEngine(dir)
	defer eng.Close()

	terms := map[string][]byte{
		"hello": {1, 2, 3},
		"world": {4, 5, 6},
	}

	info, err := eng.FlushSegment(terms, 5)
	if err != nil {
		t.Fatal(err)
	}

	if info.Meta.TermCount != 2 {
		t.Errorf("expected 2 terms, got %d", info.Meta.TermCount)
	}

	if eng.SegmentCount() != 1 {
		t.Errorf("expected 1 segment, got %d", eng.SegmentCount())
	}
}

func TestEngine_ReopenSegments(t *testing.T) {
	dir := tempDir(t)

	eng, _ := NewEngine(dir)
	eng.FlushSegment(map[string][]byte{"test": {1}}, 1)
	eng.FlushSegment(map[string][]byte{"test2": {2}}, 1)
	eng.Close()

	eng2, _ := NewEngine(dir)
	defer eng2.Close()

	if eng2.SegmentCount() != 2 {
		t.Errorf("expected 2 segments after reopen, got %d", eng2.SegmentCount())
	}
}

func TestTieredMergePolicy_NoMergeWhenFew(t *testing.T) {
	p := NewTieredMergePolicy()
	segments := make([]SegmentMeta, 3)
	merges := p.ShouldMerge(segments)
	if len(merges) != 0 {
		t.Errorf("expected no merges for 3 segments, got %d", len(merges))
	}
}

func TestLogMergePolicy_MergesAtFactor(t *testing.T) {
	p := NewLogMergePolicy(3)
	segments := make([]SegmentMeta, 3)
	merges := p.ShouldMerge(segments)
	if len(merges) != 1 {
		t.Fatalf("expected 1 merge group, got %d", len(merges))
	}
	if len(merges[0]) != 3 {
		t.Errorf("expected 3 segments in merge group, got %d", len(merges[0]))
	}
}

func TestLogMergePolicy_NoMergeBelowFactor(t *testing.T) {
	p := NewLogMergePolicy(5)
	segments := make([]SegmentMeta, 3)
	merges := p.ShouldMerge(segments)
	if len(merges) != 0 {
		t.Errorf("expected no merges below factor, got %d", len(merges))
	}
}

func TestEngine_ClosedRejectsOps(t *testing.T) {
	dir := tempDir(t)
	eng, _ := NewEngine(dir)
	eng.Close()

	_, err := eng.FlushSegment(map[string][]byte{"test": {1}}, 1)
	if err == nil {
		t.Fatal("expected error on closed engine")
	}
}

func TestWAL_Size(t *testing.T) {
	dir := tempDir(t)
	wal, err := OpenWAL(filepath.Join(dir, "test.wal"))
	if err != nil {
		t.Fatal(err)
	}
	defer wal.Close()

	wal.Append(WALEntry{Type: WALEntryIndex, DocID: "d1", Payload: []byte("hello world")})
	wal.Sync()

	size, err := wal.Size()
	if err != nil {
		t.Fatal(err)
	}
	if size <= 0 {
		t.Error("expected positive WAL size after append")
	}
}

func TestWALRotator_Basic(t *testing.T) {
	dir := tempDir(t)
	config := WALRotatorConfig{Dir: dir, MaxSize: 512}
	rotator, err := NewWALRotator(config)
	if err != nil {
		t.Fatal(err)
	}
	defer rotator.Close()

	// Write enough to trigger rotation
	for i := 0; i < 50; i++ {
		_, err := rotator.Append(WALEntry{
			Type:    WALEntryIndex,
			DocID:   fmt.Sprintf("doc%d", i),
			Payload: []byte("some payload data that takes up space"),
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	if rotator.Generation() == 0 {
		t.Error("expected at least one rotation")
	}
}

func TestWALRotator_ManualRotate(t *testing.T) {
	dir := tempDir(t)
	config := DefaultWALRotatorConfig(dir)
	rotator, err := NewWALRotator(config)
	if err != nil {
		t.Fatal(err)
	}
	defer rotator.Close()

	rotator.Append(WALEntry{Type: WALEntryIndex, DocID: "d1"})
	if err := rotator.Rotate(); err != nil {
		t.Fatal(err)
	}

	if rotator.Generation() != 1 {
		t.Errorf("expected generation 1, got %d", rotator.Generation())
	}

	count, err := rotator.ArchivedCount()
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("expected 1 archived WAL, got %d", count)
	}
}

func TestWALRotator_CleanArchive(t *testing.T) {
	dir := tempDir(t)
	config := WALRotatorConfig{Dir: dir, MaxSize: 1 << 30}
	rotator, err := NewWALRotator(config)
	if err != nil {
		t.Fatal(err)
	}
	defer rotator.Close()

	// Create several rotations
	for i := 0; i < 5; i++ {
		rotator.Append(WALEntry{Type: WALEntryIndex, DocID: fmt.Sprintf("d%d", i)})
		rotator.Rotate()
	}

	count, _ := rotator.ArchivedCount()
	if count != 5 {
		t.Fatalf("expected 5 archived, got %d", count)
	}

	if err := rotator.CleanArchive(2); err != nil {
		t.Fatal(err)
	}

	count, _ = rotator.ArchivedCount()
	if count != 2 {
		t.Errorf("expected 2 archived after clean, got %d", count)
	}
}

func TestWALRotator_WALAccessor(t *testing.T) {
	dir := tempDir(t)
	config := DefaultWALRotatorConfig(dir)
	rotator, err := NewWALRotator(config)
	if err != nil {
		t.Fatal(err)
	}
	defer rotator.Close()

	wal := rotator.WAL()
	if wal == nil {
		t.Fatal("expected non-nil WAL")
	}
	if wal.Path() == "" {
		t.Error("expected non-empty WAL path")
	}
}

func TestMergeSegments_MultipleTerms(t *testing.T) {
	dir := tempDir(t)

	path1 := filepath.Join(dir, "seg_a.seg")
	w1, _ := NewSegmentWriter(path1)
	pl1 := index.NewPostingList("alpha")
	pl1.Add(1, []uint32{0})
	pl2 := index.NewPostingList("beta")
	pl2.Add(1, []uint32{1})
	w1.AddTerm("alpha", pl1.Encode(), 1, 1)
	w1.AddTerm("beta", pl2.Encode(), 1, 1)
	w1.SetDocCount(1)
	w1.Finalize()

	path2 := filepath.Join(dir, "seg_b.seg")
	w2, _ := NewSegmentWriter(path2)
	pl3 := index.NewPostingList("beta")
	pl3.Add(2, []uint32{0})
	pl4 := index.NewPostingList("gamma")
	pl4.Add(2, []uint32{1})
	w2.AddTerm("beta", pl3.Encode(), 2, 2)
	w2.AddTerm("gamma", pl4.Encode(), 2, 2)
	w2.SetDocCount(1)
	w2.Finalize()

	_, meta, err := MergeSegments(dir, 200, []string{path1, path2})
	if err != nil {
		t.Fatal(err)
	}
	if meta.TermCount != 3 {
		t.Errorf("expected 3 terms after merge, got %d", meta.TermCount)
	}
	if meta.DocCount != 2 {
		t.Errorf("expected 2 docs after merge, got %d", meta.DocCount)
	}
}