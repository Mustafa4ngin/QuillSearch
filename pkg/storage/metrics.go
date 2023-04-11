package storage

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// StorageMetrics collects runtime statistics about the storage engine
// including WAL operations, segment I/O, merges, and latency.
type StorageMetrics struct {
	mu sync.RWMutex

	// WAL metrics
	walAppends     atomic.Int64
	walSyncs       atomic.Int64
	walBytesWrite  atomic.Int64
	walRotations   atomic.Int64

	// Segment metrics
	segmentFlushes atomic.Int64
	segmentReads   atomic.Int64
	segmentMerges  atomic.Int64
	segmentBytes   atomic.Int64

	// Query metrics
	bloomHits      atomic.Int64
	bloomMisses    atomic.Int64

	// Timing
	lastFlushTime  time.Time
	lastMergeTime  time.Time
	startTime      time.Time
}

// NewStorageMetrics creates a new metrics collector.
func NewStorageMetrics() *StorageMetrics {
	return &StorageMetrics{
		startTime: time.Now(),
	}
}

// RecordWALAppend records a WAL append operation.
func (m *StorageMetrics) RecordWALAppend(bytes int64) {
	m.walAppends.Add(1)
	m.walBytesWrite.Add(bytes)
}

// RecordWALSync records a WAL sync (fsync) operation.
func (m *StorageMetrics) RecordWALSync() {
	m.walSyncs.Add(1)
}

// RecordWALRotation records a WAL rotation event.
func (m *StorageMetrics) RecordWALRotation() {
	m.walRotations.Add(1)
}

// RecordSegmentFlush records a segment flush to disk.
func (m *StorageMetrics) RecordSegmentFlush(bytes int64) {
	m.segmentFlushes.Add(1)
	m.segmentBytes.Add(bytes)
	m.mu.Lock()
	m.lastFlushTime = time.Now()
	m.mu.Unlock()
}

// RecordSegmentRead records a segment read operation.
func (m *StorageMetrics) RecordSegmentRead() {
	m.segmentReads.Add(1)
}

// RecordSegmentMerge records a segment merge operation.
func (m *StorageMetrics) RecordSegmentMerge() {
	m.segmentMerges.Add(1)
	m.mu.Lock()
	m.lastMergeTime = time.Now()
	m.mu.Unlock()
}

// RecordBloomHit records a bloom filter positive lookup.
func (m *StorageMetrics) RecordBloomHit() {
	m.bloomHits.Add(1)
}

// RecordBloomMiss records a bloom filter negative lookup (skip).
func (m *StorageMetrics) RecordBloomMiss() {
	m.bloomMisses.Add(1)
}

// MetricsSnapshot holds a point-in-time copy of all storage metrics.
type MetricsSnapshot struct {
	WALAppends     int64         `json:"wal_appends"`
	WALSyncs       int64         `json:"wal_syncs"`
	WALBytesWrite  int64         `json:"wal_bytes_written"`
	WALRotations   int64         `json:"wal_rotations"`
	SegmentFlushes int64         `json:"segment_flushes"`
	SegmentReads   int64         `json:"segment_reads"`
	SegmentMerges  int64         `json:"segment_merges"`
	SegmentBytes   int64         `json:"segment_bytes_total"`
	BloomHits      int64         `json:"bloom_hits"`
	BloomMisses    int64         `json:"bloom_misses"`
	BloomHitRate   float64       `json:"bloom_hit_rate"`
	LastFlushTime  time.Time     `json:"last_flush_time"`
	LastMergeTime  time.Time     `json:"last_merge_time"`
	Uptime         time.Duration `json:"uptime"`
}

// Snapshot returns a point-in-time copy of all metrics.
func (m *StorageMetrics) Snapshot() MetricsSnapshot {
	m.mu.RLock()
	lastFlush := m.lastFlushTime
	lastMerge := m.lastMergeTime
	m.mu.RUnlock()

	hits := m.bloomHits.Load()
	misses := m.bloomMisses.Load()
	var hitRate float64
	if total := hits + misses; total > 0 {
		hitRate = float64(hits) / float64(total)
	}

	return MetricsSnapshot{
		WALAppends:     m.walAppends.Load(),
		WALSyncs:       m.walSyncs.Load(),
		WALBytesWrite:  m.walBytesWrite.Load(),
		WALRotations:   m.walRotations.Load(),
		SegmentFlushes: m.segmentFlushes.Load(),
		SegmentReads:   m.segmentReads.Load(),
		SegmentMerges:  m.segmentMerges.Load(),
		SegmentBytes:   m.segmentBytes.Load(),
		BloomHits:      hits,
		BloomMisses:    misses,
		BloomHitRate:   hitRate,
		LastFlushTime:  lastFlush,
		LastMergeTime:  lastMerge,
		Uptime:         time.Since(m.startTime),
	}
}

// Reset clears all metrics.
func (m *StorageMetrics) Reset() {
	m.walAppends.Store(0)
	m.walSyncs.Store(0)
	m.walBytesWrite.Store(0)
	m.walRotations.Store(0)
	m.segmentFlushes.Store(0)
	m.segmentReads.Store(0)
	m.segmentMerges.Store(0)
	m.segmentBytes.Store(0)
	m.bloomHits.Store(0)
	m.bloomMisses.Store(0)
	m.mu.Lock()
	m.lastFlushTime = time.Time{}
	m.lastMergeTime = time.Time{}
	m.mu.Unlock()
}

// String returns a human-readable summary of the metrics.
func (s MetricsSnapshot) String() string {
	return fmt.Sprintf(
		"StorageMetrics(wal_appends=%d, wal_syncs=%d, flushes=%d, reads=%d, merges=%d, bloom_hit_rate=%.2f%%, uptime=%s)",
		s.WALAppends, s.WALSyncs, s.SegmentFlushes, s.SegmentReads,
		s.SegmentMerges, s.BloomHitRate*100, s.Uptime.Round(time.Millisecond))
}