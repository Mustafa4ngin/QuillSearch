package storage

import (
	"testing"
)

func TestStorageMetrics_WAL(t *testing.T) {
	m := NewStorageMetrics()
	m.RecordWALAppend(100)
	m.RecordWALAppend(200)
	m.RecordWALSync()
	m.RecordWALRotation()

	snap := m.Snapshot()
	if snap.WALAppends != 2 {
		t.Errorf("expected 2 WAL appends, got %d", snap.WALAppends)
	}
	if snap.WALBytesWrite != 300 {
		t.Errorf("expected 300 bytes written, got %d", snap.WALBytesWrite)
	}
	if snap.WALSyncs != 1 {
		t.Errorf("expected 1 sync, got %d", snap.WALSyncs)
	}
	if snap.WALRotations != 1 {
		t.Errorf("expected 1 rotation, got %d", snap.WALRotations)
	}
}

func TestStorageMetrics_Segments(t *testing.T) {
	m := NewStorageMetrics()
	m.RecordSegmentFlush(1024)
	m.RecordSegmentFlush(2048)
	m.RecordSegmentRead()
	m.RecordSegmentRead()
	m.RecordSegmentRead()
	m.RecordSegmentMerge()

	snap := m.Snapshot()
	if snap.SegmentFlushes != 2 {
		t.Errorf("expected 2 flushes, got %d", snap.SegmentFlushes)
	}
	if snap.SegmentBytes != 3072 {
		t.Errorf("expected 3072 bytes, got %d", snap.SegmentBytes)
	}
	if snap.SegmentReads != 3 {
		t.Errorf("expected 3 reads, got %d", snap.SegmentReads)
	}
	if snap.SegmentMerges != 1 {
		t.Errorf("expected 1 merge, got %d", snap.SegmentMerges)
	}
	if snap.LastFlushTime.IsZero() {
		t.Error("expected non-zero last flush time")
	}
}

func TestStorageMetrics_BloomHitRate(t *testing.T) {
	m := NewStorageMetrics()
	m.RecordBloomHit()
	m.RecordBloomHit()
	m.RecordBloomHit()
	m.RecordBloomMiss()

	snap := m.Snapshot()
	if snap.BloomHits != 3 {
		t.Errorf("expected 3 hits, got %d", snap.BloomHits)
	}
	if snap.BloomMisses != 1 {
		t.Errorf("expected 1 miss, got %d", snap.BloomMisses)
	}
	expected := 0.75
	if snap.BloomHitRate != expected {
		t.Errorf("expected hit rate %f, got %f", expected, snap.BloomHitRate)
	}
}

func TestStorageMetrics_Reset(t *testing.T) {
	m := NewStorageMetrics()
	m.RecordWALAppend(100)
	m.RecordSegmentFlush(200)
	m.RecordBloomHit()

	m.Reset()
	snap := m.Snapshot()
	if snap.WALAppends != 0 || snap.SegmentFlushes != 0 || snap.BloomHits != 0 {
		t.Error("expected all metrics to be zero after reset")
	}
}

func TestStorageMetrics_Uptime(t *testing.T) {
	m := NewStorageMetrics()
	snap := m.Snapshot()
	if snap.Uptime <= 0 {
		t.Error("expected positive uptime")
	}
}

func TestStorageMetrics_String(t *testing.T) {
	m := NewStorageMetrics()
	m.RecordWALAppend(50)
	snap := m.Snapshot()
	str := snap.String()
	if str == "" {
		t.Error("expected non-empty string representation")
	}
}

func TestStorageMetrics_EmptyBloomRate(t *testing.T) {
	m := NewStorageMetrics()
	snap := m.Snapshot()
	if snap.BloomHitRate != 0 {
		t.Errorf("expected 0 bloom hit rate when no lookups, got %f", snap.BloomHitRate)
	}
}