package storage

import (
	"fmt"
	"testing"
)

func TestBloomFilter_InsertAndContains(t *testing.T) {
	bf := NewBloomFilter(1000, 0.01)

	terms := []string{"hello", "world", "search", "engine", "bloom", "filter"}
	for _, term := range terms {
		bf.Insert(term)
	}

	for _, term := range terms {
		if !bf.Contains(term) {
			t.Errorf("expected bloom filter to contain %q", term)
		}
	}

	if bf.Count() != uint(len(terms)) {
		t.Errorf("expected count %d, got %d", len(terms), bf.Count())
	}
}

func TestBloomFilter_DefinitelyAbsent(t *testing.T) {
	bf := NewBloomFilter(100, 0.01)

	bf.Insert("hello")
	bf.Insert("world")

	// These should almost certainly not be present
	absent := []string{"xyz123", "nothere", "missing_term_99"}
	for _, term := range absent {
		if bf.Contains(term) {
			// This is a probabilistic test; FP is possible but very unlikely
			t.Logf("warning: possible false positive for %q", term)
		}
	}
}

func TestBloomFilter_EmptyFilter(t *testing.T) {
	bf := NewBloomFilter(100, 0.01)

	if bf.Contains("anything") {
		t.Error("empty bloom filter should not contain any term")
	}
	if bf.Count() != 0 {
		t.Errorf("expected count 0, got %d", bf.Count())
	}
}

func TestBloomFilter_FalsePositiveRate(t *testing.T) {
	bf := NewBloomFilter(1000, 0.01)

	// Insert 1000 items
	for i := 0; i < 1000; i++ {
		bf.Insert(fmt.Sprintf("term_%d", i))
	}

	fpRate := bf.FalsePositiveRate()
	if fpRate <= 0 {
		t.Error("expected positive false positive rate after insertions")
	}
	if fpRate > 0.05 {
		t.Errorf("false positive rate %f seems too high for 1%% target", fpRate)
	}
}

func TestBloomFilter_FalsePositiveRate_Empty(t *testing.T) {
	bf := NewBloomFilter(100, 0.01)
	if bf.FalsePositiveRate() != 0 {
		t.Error("expected 0 FP rate for empty filter")
	}
}

func TestBloomFilter_FillRatio(t *testing.T) {
	bf := NewBloomFilter(100, 0.01)

	if bf.FillRatio() != 0 {
		t.Error("expected 0 fill ratio for empty filter")
	}

	for i := 0; i < 50; i++ {
		bf.Insert(fmt.Sprintf("term_%d", i))
	}

	ratio := bf.FillRatio()
	if ratio <= 0 || ratio > 1 {
		t.Errorf("fill ratio %f out of expected range (0, 1]", ratio)
	}
}

func TestBloomFilter_Reset(t *testing.T) {
	bf := NewBloomFilter(100, 0.01)
	bf.Insert("hello")
	bf.Insert("world")

	bf.Reset()

	if bf.Count() != 0 {
		t.Errorf("expected count 0 after reset, got %d", bf.Count())
	}
	if bf.Contains("hello") {
		t.Error("expected no terms after reset")
	}
	if bf.FillRatio() != 0 {
		t.Error("expected 0 fill ratio after reset")
	}
}

func TestBloomFilter_Merge(t *testing.T) {
	bf1 := NewBloomFilter(100, 0.01)
	bf2 := NewBloomFilter(100, 0.01)

	bf1.Insert("hello")
	bf1.Insert("world")
	bf2.Insert("search")
	bf2.Insert("engine")

	ok := bf1.Merge(bf2)
	if !ok {
		t.Fatal("merge should succeed for same-size filters")
	}

	if !bf1.Contains("hello") || !bf1.Contains("world") {
		t.Error("merged filter should contain bf1 terms")
	}
	if !bf1.Contains("search") || !bf1.Contains("engine") {
		t.Error("merged filter should contain bf2 terms")
	}
}

func TestBloomFilter_MergeDifferentSizes(t *testing.T) {
	bf1 := NewBloomFilter(100, 0.01)
	bf2 := NewBloomFilter(1000, 0.01)

	ok := bf1.Merge(bf2)
	if ok {
		t.Error("merge should fail for different-size filters")
	}
}

func TestBloomFilter_FromBits(t *testing.T) {
	bf := NewBloomFilterFromBits(512, 7)

	if bf.NumBits() != 512 {
		t.Errorf("expected 512 bits, got %d", bf.NumBits())
	}
	if bf.NumHash() != 7 {
		t.Errorf("expected 7 hash functions, got %d", bf.NumHash())
	}

	bf.Insert("test")
	if !bf.Contains("test") {
		t.Error("should contain inserted term")
	}
}

func TestBloomFilter_LargeScale(t *testing.T) {
	n := uint(10000)
	bf := NewBloomFilter(n, 0.001)

	for i := uint(0); i < n; i++ {
		bf.Insert(fmt.Sprintf("item_%d", i))
	}

	// All inserted items must be found
	for i := uint(0); i < n; i++ {
		if !bf.Contains(fmt.Sprintf("item_%d", i)) {
			t.Fatalf("false negative at item_%d", i)
		}
	}

	// Count false positives from non-inserted items
	fpCount := 0
	testCount := 10000
	for i := 0; i < testCount; i++ {
		if bf.Contains(fmt.Sprintf("notinserted_%d", i)) {
			fpCount++
		}
	}

	actualFP := float64(fpCount) / float64(testCount)
	if actualFP > 0.01 {
		t.Errorf("actual FP rate %f exceeds 1%% target (expected ~0.1%%)", actualFP)
	}
}

func TestPopcount64(t *testing.T) {
	tests := []struct {
		input uint64
		want  int
	}{
		{0, 0},
		{1, 1},
		{0xFF, 8},
		{0xFFFFFFFFFFFFFFFF, 64},
		{0xAAAAAAAAAAAAAAAA, 32},
	}
	for _, tt := range tests {
		got := popcount64(tt.input)
		if got != tt.want {
			t.Errorf("popcount64(%x) = %d, want %d", tt.input, got, tt.want)
		}
	}
}
