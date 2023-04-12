package storage

import (
	"sync"
	"sync/atomic"
	"time"
)

// FlushPolicy determines when in-memory data should be flushed to disk.
type FlushPolicy interface {
	// ShouldFlush returns true if the current state warrants a flush.
	ShouldFlush() bool
	// RecordDoc records that a new document has been added.
	RecordDoc(sizeBytes int)
	// RecordFlush records that a flush has been performed, resetting counters.
	RecordFlush()
	// Name returns the policy name.
	Name() string
}

// CountFlushPolicy triggers a flush after a specified number of documents.
type CountFlushPolicy struct {
	threshold int64
	count     atomic.Int64
}

// NewCountFlushPolicy creates a policy that flushes every n documents.
func NewCountFlushPolicy(threshold int) *CountFlushPolicy {
	if threshold <= 0 {
		threshold = 1000
	}
	return &CountFlushPolicy{threshold: int64(threshold)}
}

func (p *CountFlushPolicy) ShouldFlush() bool {
	return p.count.Load() >= p.threshold
}

func (p *CountFlushPolicy) RecordDoc(_ int) {
	p.count.Add(1)
}

func (p *CountFlushPolicy) RecordFlush() {
	p.count.Store(0)
}

func (p *CountFlushPolicy) Name() string {
	return "count"
}

// Count returns the current document count since last flush.
func (p *CountFlushPolicy) Count() int64 {
	return p.count.Load()
}

// Threshold returns the configured threshold.
func (p *CountFlushPolicy) Threshold() int64 {
	return p.threshold
}

// SizeFlushPolicy triggers a flush when accumulated data exceeds a byte limit.
type SizeFlushPolicy struct {
	maxBytes  int64
	currBytes atomic.Int64
}

// NewSizeFlushPolicy creates a policy that flushes when size exceeds maxBytes.
func NewSizeFlushPolicy(maxBytes int64) *SizeFlushPolicy {
	if maxBytes <= 0 {
		maxBytes = 64 * 1024 * 1024 // 64 MB default
	}
	return &SizeFlushPolicy{maxBytes: maxBytes}
}

func (p *SizeFlushPolicy) ShouldFlush() bool {
	return p.currBytes.Load() >= p.maxBytes
}

func (p *SizeFlushPolicy) RecordDoc(sizeBytes int) {
	p.currBytes.Add(int64(sizeBytes))
}

func (p *SizeFlushPolicy) RecordFlush() {
	p.currBytes.Store(0)
}

func (p *SizeFlushPolicy) Name() string {
	return "size"
}

// CurrentBytes returns the accumulated bytes since last flush.
func (p *SizeFlushPolicy) CurrentBytes() int64 {
	return p.currBytes.Load()
}

// MaxBytes returns the configured size threshold.
func (p *SizeFlushPolicy) MaxBytes() int64 {
	return p.maxBytes
}

// TimeFlushPolicy triggers a flush after a specified duration since the last flush.
type TimeFlushPolicy struct {
	mu        sync.Mutex
	interval  time.Duration
	lastFlush time.Time
	docCount  int64
}

// NewTimeFlushPolicy creates a policy that flushes every interval.
func NewTimeFlushPolicy(interval time.Duration) *TimeFlushPolicy {
	if interval <= 0 {
		interval = 30 * time.Second
	}
	return &TimeFlushPolicy{
		interval:  interval,
		lastFlush: time.Now(),
	}
}

func (p *TimeFlushPolicy) ShouldFlush() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.docCount > 0 && time.Since(p.lastFlush) >= p.interval
}

func (p *TimeFlushPolicy) RecordDoc(_ int) {
	p.mu.Lock()
	p.docCount++
	p.mu.Unlock()
}

func (p *TimeFlushPolicy) RecordFlush() {
	p.mu.Lock()
	p.lastFlush = time.Now()
	p.docCount = 0
	p.mu.Unlock()
}

func (p *TimeFlushPolicy) Name() string {
	return "time"
}

// TimeSinceFlush returns the duration since the last flush.
func (p *TimeFlushPolicy) TimeSinceFlush() time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	return time.Since(p.lastFlush)
}

// CompositeFlushPolicy combines multiple policies using OR logic:
// a flush is triggered if any sub-policy says to flush.
type CompositeFlushPolicy struct {
	policies []FlushPolicy
}

// NewCompositeFlushPolicy combines multiple flush policies.
func NewCompositeFlushPolicy(policies ...FlushPolicy) *CompositeFlushPolicy {
	return &CompositeFlushPolicy{policies: policies}
}

func (p *CompositeFlushPolicy) ShouldFlush() bool {
	for _, pol := range p.policies {
		if pol.ShouldFlush() {
			return true
		}
	}
	return false
}

func (p *CompositeFlushPolicy) RecordDoc(sizeBytes int) {
	for _, pol := range p.policies {
		pol.RecordDoc(sizeBytes)
	}
}

func (p *CompositeFlushPolicy) RecordFlush() {
	for _, pol := range p.policies {
		pol.RecordFlush()
	}
}

func (p *CompositeFlushPolicy) Name() string {
	return "composite"
}

// Policies returns the sub-policies.
func (p *CompositeFlushPolicy) Policies() []FlushPolicy {
	return p.policies
}