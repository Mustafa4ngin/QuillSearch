package storage

import (
	"testing"
	"time"
)

func TestCountFlushPolicy(t *testing.T) {
	p := NewCountFlushPolicy(5)
	if p.Name() != "count" {
		t.Errorf("expected name 'count', got %q", p.Name())
	}
	if p.ShouldFlush() {
		t.Error("should not flush with 0 docs")
	}

	for i := 0; i < 5; i++ {
		p.RecordDoc(100)
	}
	if !p.ShouldFlush() {
		t.Error("should flush after 5 docs")
	}
	if p.Count() != 5 {
		t.Errorf("expected count 5, got %d", p.Count())
	}

	p.RecordFlush()
	if p.ShouldFlush() {
		t.Error("should not flush after reset")
	}
	if p.Count() != 0 {
		t.Errorf("expected count 0 after flush, got %d", p.Count())
	}
}

func TestSizeFlushPolicy(t *testing.T) {
	p := NewSizeFlushPolicy(1000)
	if p.Name() != "size" {
		t.Errorf("expected name 'size', got %q", p.Name())
	}
	if p.ShouldFlush() {
		t.Error("should not flush at 0 bytes")
	}

	p.RecordDoc(500)
	p.RecordDoc(600)
	if !p.ShouldFlush() {
		t.Error("should flush after exceeding 1000 bytes")
	}
	if p.CurrentBytes() != 1100 {
		t.Errorf("expected 1100 bytes, got %d", p.CurrentBytes())
	}

	p.RecordFlush()
	if p.ShouldFlush() {
		t.Error("should not flush after reset")
	}
}

func TestTimeFlushPolicy(t *testing.T) {
	p := NewTimeFlushPolicy(10 * time.Millisecond)
	if p.Name() != "time" {
		t.Errorf("expected name 'time', got %q", p.Name())
	}

	// No docs yet
	if p.ShouldFlush() {
		t.Error("should not flush with 0 docs")
	}

	p.RecordDoc(0)
	time.Sleep(15 * time.Millisecond)
	if !p.ShouldFlush() {
		t.Error("should flush after interval elapsed")
	}

	p.RecordFlush()
	if p.ShouldFlush() {
		t.Error("should not flush right after RecordFlush")
	}

	since := p.TimeSinceFlush()
	if since < 0 {
		t.Error("expected non-negative time since flush")
	}
}

func TestCompositeFlushPolicy(t *testing.T) {
	count := NewCountFlushPolicy(3)
	size := NewSizeFlushPolicy(500)
	comp := NewCompositeFlushPolicy(count, size)

	if comp.Name() != "composite" {
		t.Errorf("expected name 'composite', got %q", comp.Name())
	}

	// Neither triggers
	if comp.ShouldFlush() {
		t.Error("should not flush initially")
	}

	// Trigger count policy
	comp.RecordDoc(100)
	comp.RecordDoc(100)
	comp.RecordDoc(100)
	if !comp.ShouldFlush() {
		t.Error("should flush when count policy triggers")
	}

	comp.RecordFlush()
	if comp.ShouldFlush() {
		t.Error("should not flush after composite reset")
	}

	policies := comp.Policies()
	if len(policies) != 2 {
		t.Errorf("expected 2 policies, got %d", len(policies))
	}
}

func TestCountFlushPolicy_DefaultThreshold(t *testing.T) {
	p := NewCountFlushPolicy(0)
	if p.Threshold() != 1000 {
		t.Errorf("expected default threshold 1000, got %d", p.Threshold())
	}
}

func TestSizeFlushPolicy_DefaultMax(t *testing.T) {
	p := NewSizeFlushPolicy(0)
	if p.MaxBytes() != 64*1024*1024 {
		t.Errorf("expected default 64MB, got %d", p.MaxBytes())
	}
}