package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// Snapshot represents a point-in-time copy of segment metadata.
// It records the state of all segments at the time of creation,
// allowing the index to be restored to that exact state.
type Snapshot struct {
	ID        string         `json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	Segments  []SegmentSnap  `json:"segments"`
	WALSeqNum uint64         `json:"wal_seq_num"`
}

// SegmentSnap holds metadata for a single segment within a snapshot.
type SegmentSnap struct {
	ID       uint64 `json:"id"`
	Path     string `json:"path"`
	DocCount int    `json:"doc_count"`
	ByteSize int64  `json:"byte_size"`
	Level    int    `json:"level"`
}

// SnapshotManager manages creation and restoration of index snapshots.
type SnapshotManager struct {
	mu       sync.RWMutex
	dir      string
	snapshots []Snapshot
}

// NewSnapshotManager creates a snapshot manager that stores snapshots
// in the given directory.
func NewSnapshotManager(dir string) (*SnapshotManager, error) {
	snapDir := filepath.Join(dir, "snapshots")
	if err := os.MkdirAll(snapDir, 0755); err != nil {
		return nil, fmt.Errorf("snapshot mkdir: %w", err)
	}

	sm := &SnapshotManager{dir: snapDir}
	if err := sm.loadSnapshots(); err != nil {
		return nil, err
	}
	return sm, nil
}

// CreateSnapshot creates a new snapshot from the current engine state.
func (sm *SnapshotManager) CreateSnapshot(engine *Engine) (*Snapshot, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	segments := engine.Segments()
	snapSegs := make([]SegmentSnap, len(segments))
	for i, seg := range segments {
		snapSegs[i] = SegmentSnap{
			ID:       seg.Meta.ID,
			Path:     seg.Path,
			DocCount: seg.Meta.DocCount,
			ByteSize: seg.Meta.ByteSize,
			Level:    seg.Meta.Level,
		}
	}

	snap := Snapshot{
		ID:        fmt.Sprintf("snap_%d", time.Now().UnixNano()),
		CreatedAt: time.Now(),
		Segments:  snapSegs,
		WALSeqNum: engine.WAL().SeqNum(),
	}

	if err := sm.saveSnapshot(snap); err != nil {
		return nil, err
	}

	sm.snapshots = append(sm.snapshots, snap)
	return &snap, nil
}

// RestoreSnapshot restores the engine to the state captured in the
// given snapshot. It verifies that all referenced segment files still
// exist on disk before restoring.
func (sm *SnapshotManager) RestoreSnapshot(snapID string) (*Snapshot, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	for _, snap := range sm.snapshots {
		if snap.ID == snapID {
			// Verify all segment files exist
			for _, seg := range snap.Segments {
				if _, err := os.Stat(seg.Path); err != nil {
					return nil, fmt.Errorf("snapshot restore: segment %s missing: %w", seg.Path, err)
				}
			}
			return &snap, nil
		}
	}
	return nil, fmt.Errorf("snapshot %q not found", snapID)
}

// ListSnapshots returns all available snapshots, newest first.
func (sm *SnapshotManager) ListSnapshots() []Snapshot {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	result := make([]Snapshot, len(sm.snapshots))
	copy(result, sm.snapshots)
	sort.Slice(result, func(i, j int) bool {
		return result[i].CreatedAt.After(result[j].CreatedAt)
	})
	return result
}

// GetSnapshot returns a snapshot by ID.
func (sm *SnapshotManager) GetSnapshot(id string) (*Snapshot, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	for _, snap := range sm.snapshots {
		if snap.ID == id {
			return &snap, true
		}
	}
	return nil, false
}

// DeleteSnapshot removes a snapshot by ID.
func (sm *SnapshotManager) DeleteSnapshot(id string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	for i, snap := range sm.snapshots {
		if snap.ID == id {
			snapPath := filepath.Join(sm.dir, id+".json")
			if err := os.Remove(snapPath); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("delete snapshot file: %w", err)
			}
			sm.snapshots = append(sm.snapshots[:i], sm.snapshots[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("snapshot %q not found", id)
}

// SnapshotCount returns the number of stored snapshots.
func (sm *SnapshotManager) SnapshotCount() int {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	return len(sm.snapshots)
}

func (sm *SnapshotManager) saveSnapshot(snap Snapshot) error {
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal snapshot: %w", err)
	}

	path := filepath.Join(sm.dir, snap.ID+".json")
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write snapshot: %w", err)
	}
	return nil
}

func (sm *SnapshotManager) loadSnapshots() error {
	entries, err := os.ReadDir(sm.dir)
	if err != nil {
		return nil // directory may not exist yet
	}

	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		path := filepath.Join(sm.dir, entry.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}

		var snap Snapshot
		if err := json.Unmarshal(data, &snap); err != nil {
			continue
		}
		sm.snapshots = append(sm.snapshots, snap)
	}

	return nil
}
