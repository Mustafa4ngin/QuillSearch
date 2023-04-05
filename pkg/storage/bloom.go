package storage

import (
	"math"
	"sync"
)

// BloomFilter is a space-efficient probabilistic data structure for
// testing whether a term is a member of a set. False positives are
// possible, but false negatives are not. Used for quick "term not in
// segment" checks to avoid unnecessary disk reads.
type BloomFilter struct {
	mu       sync.RWMutex
	bitset   []uint64
	numBits  uint
	numHash  uint
	count    uint
}

// NewBloomFilter creates a bloom filter sized for the expected number
// of items and desired false positive rate.
//   - expectedItems: estimated number of items to insert
//   - fpRate: desired false positive rate (e.g. 0.01 for 1%)
func NewBloomFilter(expectedItems uint, fpRate float64) *BloomFilter {
	if expectedItems == 0 {
		expectedItems = 1
	}
	if fpRate <= 0 || fpRate >= 1 {
		fpRate = 0.01
	}

	// Optimal number of bits: m = -n*ln(p) / (ln2)^2
	m := uint(math.Ceil(-float64(expectedItems) * math.Log(fpRate) / (math.Ln2 * math.Ln2)))
	if m == 0 {
		m = 64
	}

	// Optimal number of hash functions: k = (m/n) * ln2
	k := uint(math.Ceil(float64(m) / float64(expectedItems) * math.Ln2))
	if k == 0 {
		k = 1
	}
	if k > 30 {
		k = 30
	}

	// Round up to multiple of 64
	words := (m + 63) / 64
	m = words * 64

	return &BloomFilter{
		bitset:  make([]uint64, words),
		numBits: m,
		numHash: k,
	}
}

// NewBloomFilterFromBits creates a bloom filter with explicit bit count and hash count.
func NewBloomFilterFromBits(numBits, numHash uint) *BloomFilter {
	if numBits == 0 {
		numBits = 64
	}
	if numHash == 0 {
		numHash = 1
	}
	words := (numBits + 63) / 64
	numBits = words * 64
	return &BloomFilter{
		bitset:  make([]uint64, words),
		numBits: numBits,
		numHash: numHash,
	}
}

// Insert adds a term to the bloom filter.
func (bf *BloomFilter) Insert(term string) {
	bf.mu.Lock()
	defer bf.mu.Unlock()

	h1, h2 := bloomHash(term)
	for i := uint(0); i < bf.numHash; i++ {
		pos := (uint(h1) + i*uint(h2)) % bf.numBits
		word := pos / 64
		bit := pos % 64
		bf.bitset[word] |= 1 << bit
	}
	bf.count++
}

// Contains tests whether a term might be in the set.
// Returns true if the term is possibly present, false if definitely absent.
func (bf *BloomFilter) Contains(term string) bool {
	bf.mu.RLock()
	defer bf.mu.RUnlock()

	h1, h2 := bloomHash(term)
	for i := uint(0); i < bf.numHash; i++ {
		pos := (uint(h1) + i*uint(h2)) % bf.numBits
		word := pos / 64
		bit := pos % 64
		if bf.bitset[word]&(1<<bit) == 0 {
			return false
		}
	}
	return true
}

// FalsePositiveRate returns the estimated false positive rate based on
// the current fill ratio.
func (bf *BloomFilter) FalsePositiveRate() float64 {
	bf.mu.RLock()
	defer bf.mu.RUnlock()

	if bf.count == 0 {
		return 0
	}

	// Estimated FP rate: (1 - e^(-kn/m))^k
	k := float64(bf.numHash)
	n := float64(bf.count)
	m := float64(bf.numBits)

	return math.Pow(1-math.Exp(-k*n/m), k)
}

// Count returns the number of items inserted.
func (bf *BloomFilter) Count() uint {
	bf.mu.RLock()
	defer bf.mu.RUnlock()
	return bf.count
}

// NumBits returns the total number of bits in the filter.
func (bf *BloomFilter) NumBits() uint {
	return bf.numBits
}

// NumHash returns the number of hash functions used.
func (bf *BloomFilter) NumHash() uint {
	return bf.numHash
}

// FillRatio returns the fraction of bits that are set.
func (bf *BloomFilter) FillRatio() float64 {
	bf.mu.RLock()
	defer bf.mu.RUnlock()

	set := uint(0)
	for _, word := range bf.bitset {
		set += uint(popcount64(word))
	}
	return float64(set) / float64(bf.numBits)
}

// Reset clears all bits and resets the count.
func (bf *BloomFilter) Reset() {
	bf.mu.Lock()
	defer bf.mu.Unlock()

	for i := range bf.bitset {
		bf.bitset[i] = 0
	}
	bf.count = 0
}

// Merge combines another bloom filter into this one (OR of bitsets).
// Both filters must have the same dimensions.
func (bf *BloomFilter) Merge(other *BloomFilter) bool {
	if bf.numBits != other.numBits || bf.numHash != other.numHash {
		return false
	}

	bf.mu.Lock()
	other.mu.RLock()
	defer bf.mu.Unlock()
	defer other.mu.RUnlock()

	for i := range bf.bitset {
		bf.bitset[i] |= other.bitset[i]
	}
	bf.count += other.count
	return true
}

// bloomHash computes two independent hashes using FNV-1a variants,
// which are then combined via enhanced double hashing for k functions.
func bloomHash(s string) (uint64, uint64) {
	// FNV-1a 64-bit
	const offset64 uint64 = 14695981039346656037
	const prime64 uint64 = 1099511628211

	h1 := offset64
	for i := 0; i < len(s); i++ {
		h1 ^= uint64(s[i])
		h1 *= prime64
	}

	// Second hash: rotate seed
	const offset2 uint64 = 2166136261
	const prime2 uint64 = 16777619
	h2 := offset2
	for i := len(s) - 1; i >= 0; i-- {
		h2 ^= uint64(s[i])
		h2 *= uint64(prime2)
	}

	// Ensure h2 is odd for better distribution
	if h2%2 == 0 {
		h2++
	}

	return h1, h2
}

// popcount64 counts the number of set bits in a uint64.
func popcount64(x uint64) int {
	x = x - ((x >> 1) & 0x5555555555555555)
	x = (x & 0x3333333333333333) + ((x >> 2) & 0x3333333333333333)
	x = (x + (x >> 4)) & 0x0f0f0f0f0f0f0f0f
	return int((x * 0x0101010101010101) >> 56)
}
