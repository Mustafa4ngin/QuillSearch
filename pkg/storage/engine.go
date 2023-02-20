package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

// Engine manages the lifecycle of segments and WAL on disk.
// It coordinates flushing in-memory data to segments and handles
// background segment merging.
type Engine struct {
	mu          sync.RWMutex
	dir         string
	wal         *WAL
	segments    []SegmentInfo
	nextSegID   uint64
	mergePolicy MergePolicy
	closed      bool
}

// SegmentInfo tracks a segment's path and metadata.
type SegmentInfo struct {
	Path string
	Meta SegmentMeta
}

// NewEngine creates or opens a storage engine at the given directory.
func NewEngine(dir string) (*Engine, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("storage mkdir: %w", err)
	}

	segDir := filepath.Join(dir, "segments")
	if err := os.MkdirAll(segDir, 0755); err != nil {
		return nil, fmt.Errorf("storage segments mkdir: %w", err)
	}

	walPath := filepath.Join(dir, "wal.log")
	wal, err := OpenWAL(walPath)
	if err != nil {
		return nil, err
	}

	e := &Engine{
		dir:         dir,
		wal:         wal,
		mergePolicy: NewTieredMergePolicy(),
	}

	if err := e.loadSegments(); err != nil {
		wal.Close()
		return nil, err
	}

	return e, nil
}

func (e *Engine) loadSegments() error {
	segDir := filepath.Join(e.dir, "segments")
	entries, err := os.ReadDir(segDir)
	if err != nil {
		return fmt.Errorf("read segments dir: %w", err)
	}

	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".seg" {
			continue
		}
		path := filepath.Join(segDir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}

		var segID uint64
		if _, err := fmt.Sscanf(entry.Name(), "segment_%06d.seg", &segID); err != nil {
			continue
		}

		if segID >= e.nextSegID {
			e.nextSegID = segID + 1
		}

		e.segments = append(e.segments, SegmentInfo{
			Path: path,
			Meta: SegmentMeta{
				ID:       segID,
				ByteSize: info.Size(),
			},
		})
	}

	sort.Slice(e.segments, func(i, j int) bool {
		return e.segments[i].Meta.ID < e.segments[j].Meta.ID
	})

	return nil
}

// WAL returns the write-ahead log.
func (e *Engine) WAL() *WAL {
	return e.wal
}

// SegmentDir returns the path to the segments directory.
func (e *Engine) SegmentDir() string {
	return filepath.Join(e.dir, "segments")
}

// FlushSegment writes posting data to a new segment file and returns its info.
func (e *Engine) FlushSegment(terms map[string][]byte, docCount int) (*SegmentInfo, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return nil, fmt.Errorf("storage engine is closed")
	}

	segID := e.nextSegID
	e.nextSegID++

	path := SegmentPath(e.SegmentDir(), segID)
	writer, err := NewSegmentWriter(path)
	if err != nil {
		return nil, err
	}

	writer.SetDocCount(docCount)
	for term, data := range terms {
		writer.AddTerm(term, data, 0, 0)
	}

	meta, err := writer.Finalize()
	if err != nil {
		return nil, err
	}
	meta.ID = segID

	info := SegmentInfo{Path: path, Meta: *meta}
	e.segments = append(e.segments, info)

	return &info, nil
}

// Segments returns a snapshot of all current segments.
func (e *Engine) Segments() []SegmentInfo {
	e.mu.RLock()
	defer e.mu.RUnlock()

	result := make([]SegmentInfo, len(e.segments))
	copy(result, e.segments)
	return result
}

// SegmentCount returns the number of segments.
func (e *Engine) SegmentCount() int {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return len(e.segments)
}

// MaybeMerge checks the merge policy and performs any needed merges.
func (e *Engine) MaybeMerge() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	metas := make([]SegmentMeta, len(e.segments))
	for i, s := range e.segments {
		metas[i] = s.Meta
	}

	merges := e.mergePolicy.ShouldMerge(metas)
	if len(merges) == 0 {
		return nil
	}

	for _, merge := range merges {
		paths := make([]string, len(merge))
		for i, idx := range merge {
			paths[i] = e.segments[idx].Path
		}

		segID := e.nextSegID
		e.nextSegID++

		newPath, meta, err := MergeSegments(e.SegmentDir(), segID, paths)
		if err != nil {
			return fmt.Errorf("merge failed: %w", err)
		}
		meta.Level = metas[merge[0]].Level + 1

		if err := RemoveSegmentFiles(paths); err != nil {
			return err
		}

		newSegments := make([]SegmentInfo, 0, len(e.segments)-len(merge)+1)
		removed := make(map[int]bool)
		for _, idx := range merge {
			removed[idx] = true
		}
		for i, s := range e.segments {
			if !removed[i] {
				newSegments = append(newSegments, s)
			}
		}
		newSegments = append(newSegments, SegmentInfo{
			Path: newPath,
			Meta: *meta,
		})
		e.segments = newSegments
	}

	return nil
}

// SetMergePolicy changes the merge policy.
func (e *Engine) SetMergePolicy(p MergePolicy) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.mergePolicy = p
}

// Close flushes the WAL and shuts down the storage engine.
func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.closed {
		return nil
	}
	e.closed = true

	return e.wal.Close()
}

// DataDir returns the base data directory.
func (e *Engine) DataDir() string {
	return e.dir
}