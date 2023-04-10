package storage

import (
	"testing"
)

func TestSnapshotManager_CreateAndList(t *testing.T) {
	dir := tempDir(t)
	eng, err := NewEngine(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()

	// Flush some segments
	eng.FlushSegment(map[string][]byte{"hello": {1, 2}}, 1)
	eng.FlushSegment(map[string][]byte{"world": {3, 4}}, 1)

	sm, err := NewSnapshotManager(dir)
	if err != nil {
		t.Fatal(err)
	}

	snap, err := sm.CreateSnapshot(eng)
	if err != nil {
		t.Fatal(err)
	}

	if snap.ID == "" {
		t.Error("expected non-empty snapshot ID")
	}
	if len(snap.Segments) != 2 {
		t.Errorf("expected 2 segments in snapshot, got %d", len(snap.Segments))
	}

	list := sm.ListSnapshots()
	if len(list) != 1 {
		t.Errorf("expected 1 snapshot, got %d", len(list))
	}
}

func TestSnapshotManager_GetSnapshot(t *testing.T) {
	dir := tempDir(t)
	eng, _ := NewEngine(dir)
	defer eng.Close()

	eng.FlushSegment(map[string][]byte{"test": {1}}, 1)

	sm, _ := NewSnapshotManager(dir)
	snap, _ := sm.CreateSnapshot(eng)

	found, ok := sm.GetSnapshot(snap.ID)
	if !ok {
		t.Fatal("expected to find snapshot")
	}
	if found.ID != snap.ID {
		t.Errorf("expected ID %q, got %q", snap.ID, found.ID)
	}
}

func TestSnapshotManager_GetNotFound(t *testing.T) {
	dir := tempDir(t)
	sm, _ := NewSnapshotManager(dir)

	_, ok := sm.GetSnapshot("nonexistent")
	if ok {
		t.Error("expected not found")
	}
}

func TestSnapshotManager_DeleteSnapshot(t *testing.T) {
	dir := tempDir(t)
	eng, _ := NewEngine(dir)
	defer eng.Close()

	eng.FlushSegment(map[string][]byte{"test": {1}}, 1)

	sm, _ := NewSnapshotManager(dir)
	snap, _ := sm.CreateSnapshot(eng)

	err := sm.DeleteSnapshot(snap.ID)
	if err != nil {
		t.Fatal(err)
	}

	if sm.SnapshotCount() != 0 {
		t.Errorf("expected 0 snapshots after delete, got %d", sm.SnapshotCount())
	}
}

func TestSnapshotManager_DeleteNotFound(t *testing.T) {
	dir := tempDir(t)
	sm, _ := NewSnapshotManager(dir)

	err := sm.DeleteSnapshot("nonexistent")
	if err == nil {
		t.Error("expected error for deleting non-existent snapshot")
	}
}

func TestSnapshotManager_RestoreSnapshot(t *testing.T) {
	dir := tempDir(t)
	eng, _ := NewEngine(dir)
	defer eng.Close()

	eng.FlushSegment(map[string][]byte{"hello": {1}}, 1)
	eng.FlushSegment(map[string][]byte{"world": {2}}, 1)

	sm, _ := NewSnapshotManager(dir)
	snap, _ := sm.CreateSnapshot(eng)

	restored, err := sm.RestoreSnapshot(snap.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(restored.Segments) != 2 {
		t.Errorf("expected 2 segments in restored snapshot, got %d", len(restored.Segments))
	}
}

func TestSnapshotManager_RestoreNotFound(t *testing.T) {
	dir := tempDir(t)
	sm, _ := NewSnapshotManager(dir)

	_, err := sm.RestoreSnapshot("nonexistent")
	if err == nil {
		t.Error("expected error for restoring non-existent snapshot")
	}
}

func TestSnapshotManager_MultipleSnapshots(t *testing.T) {
	dir := tempDir(t)
	eng, _ := NewEngine(dir)
	defer eng.Close()

	sm, _ := NewSnapshotManager(dir)

	eng.FlushSegment(map[string][]byte{"s1": {1}}, 1)
	sm.CreateSnapshot(eng)

	eng.FlushSegment(map[string][]byte{"s2": {2}}, 1)
	sm.CreateSnapshot(eng)

	eng.FlushSegment(map[string][]byte{"s3": {3}}, 1)
	sm.CreateSnapshot(eng)

	if sm.SnapshotCount() != 3 {
		t.Errorf("expected 3 snapshots, got %d", sm.SnapshotCount())
	}

	list := sm.ListSnapshots()
	if len(list) != 3 {
		t.Fatalf("expected 3 in list, got %d", len(list))
	}
	// Should be sorted newest first
	if list[0].CreatedAt.Before(list[1].CreatedAt) {
		t.Error("expected newest first")
	}
}

func TestSnapshotManager_PersistAndReload(t *testing.T) {
	dir := tempDir(t)
	eng, _ := NewEngine(dir)
	defer eng.Close()

	eng.FlushSegment(map[string][]byte{"test": {1}}, 1)

	sm1, _ := NewSnapshotManager(dir)
	snap, _ := sm1.CreateSnapshot(eng)

	// Create a new manager (simulates restart)
	sm2, _ := NewSnapshotManager(dir)
	if sm2.SnapshotCount() != 1 {
		t.Errorf("expected 1 snapshot after reload, got %d", sm2.SnapshotCount())
	}

	found, ok := sm2.GetSnapshot(snap.ID)
	if !ok {
		t.Fatal("expected to find snapshot after reload")
	}
	if len(found.Segments) != 1 {
		t.Errorf("expected 1 segment after reload, got %d", len(found.Segments))
	}
}

func TestSnapshot_WALSeqNum(t *testing.T) {
	dir := tempDir(t)
	eng, _ := NewEngine(dir)
	defer eng.Close()

	eng.WAL().Append(WALEntry{Type: WALEntryIndex, DocID: "d1"})
	eng.WAL().Append(WALEntry{Type: WALEntryIndex, DocID: "d2"})

	sm, _ := NewSnapshotManager(dir)
	snap, _ := sm.CreateSnapshot(eng)

	if snap.WALSeqNum != 2 {
		t.Errorf("expected WAL seq 2, got %d", snap.WALSeqNum)
	}
}
