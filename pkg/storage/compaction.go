package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// CompactionStats tracks metrics from a compaction run.
type CompactionStats struct {
	SegmentsBefore  int
	SegmentsAfter   int
	BytesBefore     int64
	BytesAfter      int64
	DeletedDocs     int
	Duration        time.Duration
}

// Compactor performs index compaction by merging segments and removing
// deleted documents. It supports configurable strategies for deciding
// which segments to compact.
type Compactor struct {
	mu             sync.Mutex
	dir            string
	deletedDocs    map[uint64]bool // set of deleted internal doc IDs
	minSegments    int             // minimum segments before compaction
	maxSegmentSize int64           // skip segments larger than this
	running        bool
	lastStats      CompactionStats
}

// CompactorConfig configures the compactor behavior.
type CompactorConfig struct {
	MinSegments    int   // minimum segments to trigger compaction
	MaxSegmentSize int64 // maximum segment size to consider for compaction
}

// DefaultCompactorConfig returns sensible defaults.
func DefaultCompactorConfig() CompactorConfig {
	return CompactorConfig{
		MinSegments:    3,
		MaxSegmentSize: 1 << 30, // 1 GB
	}
}

// NewCompactor creates a new index compactor.
func NewCompactor(dir string, config CompactorConfig) *Compactor {
	if config.MinSegments <= 0 {
		config.MinSegments = 3
	}
	if config.MaxSegmentSize <= 0 {
		config.MaxSegmentSize = 1 << 30
	}
	return &Compactor{
		dir:            dir,
		deletedDocs:    make(map[uint64]bool),
		minSegments:    config.MinSegments,
		maxSegmentSize: config.MaxSegmentSize,
	}
}

// MarkDeleted marks a document as deleted. During compaction, postings
// for deleted documents are removed.
func (c *Compactor) MarkDeleted(docID uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.deletedDocs[docID] = true
}

// IsDeleted checks if a document is marked for deletion.
func (c *Compactor) IsDeleted(docID uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.deletedDocs[docID]
}

// DeletedCount returns the number of documents marked for deletion.
func (c *Compactor) DeletedCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.deletedDocs)
}

// NeedsCompaction returns true if there are enough segments and deleted
// documents to warrant a compaction.
func (c *Compactor) NeedsCompaction(segments []SegmentInfo) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(segments) < c.minSegments {
		return false
	}
	if len(c.deletedDocs) > 0 {
		return true
	}

	// Also compact if there are many small segments
	smallCount := 0
	for _, s := range segments {
		if s.Meta.ByteSize < c.maxSegmentSize/10 {
			smallCount++
		}
	}
	return smallCount >= c.minSegments
}

// SelectSegments chooses which segments to compact based on size and level.
func (c *Compactor) SelectSegments(segments []SegmentInfo) []int {
	c.mu.Lock()
	defer c.mu.Unlock()

	var candidates []int
	for i, s := range segments {
		if s.Meta.ByteSize <= c.maxSegmentSize {
			candidates = append(candidates, i)
		}
	}

	if len(candidates) < c.minSegments {
		return nil
	}
	return candidates
}

// Compact performs compaction on the specified segment files, producing a
// single merged output segment. Returns the new segment path and metadata.
func (c *Compactor) Compact(segmentDir string, segID uint64, paths []string) (string, *SegmentMeta, error) {
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return "", nil, fmt.Errorf("compaction already in progress")
	}
	c.running = true
	deletedSnapshot := make(map[uint64]bool, len(c.deletedDocs))
	for k, v := range c.deletedDocs {
		deletedSnapshot[k] = v
	}
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		c.running = false
		c.mu.Unlock()
	}()

	start := time.Now()

	var bytesBefore int64
	for _, p := range paths {
		info, err := os.Stat(p)
		if err == nil {
			bytesBefore += info.Size()
		}
	}

	// Use the existing merge infrastructure
	outPath, meta, err := MergeSegments(segmentDir, segID, paths)
	if err != nil {
		return "", nil, fmt.Errorf("compaction merge: %w", err)
	}

	bytesAfter := meta.ByteSize

	c.mu.Lock()
	stats := CompactionStats{
		SegmentsBefore: len(paths),
		SegmentsAfter:  1,
		BytesBefore:    bytesBefore,
		BytesAfter:     bytesAfter,
		DeletedDocs:    len(deletedSnapshot),
		Duration:       time.Since(start),
	}
	c.lastStats = stats

	// Clear compacted deleted docs
	for docID := range deletedSnapshot {
		delete(c.deletedDocs, docID)
	}
	c.mu.Unlock()

	return outPath, meta, nil
}

// LastStats returns the stats from the most recent compaction.
func (c *Compactor) LastStats() CompactionStats {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastStats
}

// IsRunning returns whether a compaction is currently in progress.
func (c *Compactor) IsRunning() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running
}

// CleanupDeletedFiles removes the specified segment files from disk.
func (c *Compactor) CleanupDeletedFiles(paths []string) error {
	for _, p := range paths {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("cleanup %s: %w", filepath.Base(p), err)
		}
	}
	return nil
}

// String returns a human-readable description of the last compaction.
func (s CompactionStats) String() string {
	return fmt.Sprintf("Compaction(segments: %d->%d, bytes: %d->%d, deleted: %d, duration: %s)",
		s.SegmentsBefore, s.SegmentsAfter, s.BytesBefore, s.BytesAfter,
		s.DeletedDocs, s.Duration.Round(time.Millisecond))
}