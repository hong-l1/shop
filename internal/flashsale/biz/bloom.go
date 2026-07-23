// Package biz provides a Bloom filter to prevent cache penetration
// for non-existent flash-sale goods IDs.
//
// Usage: at startup, load all active goods IDs from goods service into
// the filter. Before querying Redis for stock data, check the filter first.
// If the ID is not in the filter, reject immediately without touching Redis.
package biz

import (
	"hash/fnv"
	"sync/atomic"
)

// BloomFilter is a lock-free, concurrent-safe bloom filter backed by an
// atomic bitmap. It is sized for ~10K goods with 1% false-positive rate.
//
// Formula: m = -n*ln(p) / (ln2)^2, k = (m/n)*ln2
//
//	n=10000, p=0.01 → m≈95850 bits, k≈7 hash functions
type BloomFilter struct {
	bits []atomic.Uint64 // 95850 bits ≈ 1498 uint64 slots
	m    uint64          // total bits
	k    uint64          // number of hash functions
}

// NewBloomFilter creates a bloom filter sized for `expectedItems` elements
// with the given `falsePositiveRate`.
func NewBloomFilter(expectedItems uint64, falsePositiveRate float64) *BloomFilter {
	// m = -n * ln(p) / (ln2)^2
	m := uint64(-float64(expectedItems) * log(falsePositiveRate) / (ln2 * ln2))
	// round up to nearest multiple of 64
	m = ((m + 63) / 64) * 64
	k := uint64(float64(m) / float64(expectedItems) * ln2)
	if k < 1 {
		k = 1
	}
	if k > 30 {
		k = 30
	}
	slots := m / 64
	return &BloomFilter{
		bits: make([]atomic.Uint64, slots),
		m:    m,
		k:    k,
	}
}

// DefaultBloomFilter returns a filter sized for 10000 goods @ 1% FPR.
func DefaultBloomFilter() *BloomFilter {
	return NewBloomFilter(10000, 0.01)
}

// Add inserts an item into the bloom filter. Safe for concurrent use.
func (bf *BloomFilter) Add(key string) {
	h1, h2 := bf.hash(key)
	for i := uint64(0); i < bf.k; i++ {
		pos := (h1 + i*h2) % bf.m
		slot := pos / 64
		bit := pos % 64
		bf.bits[slot].Or(1 << bit)
	}
}

// Contains checks if an item might be in the set.
// Returns false if the item is definitely absent; true means it might be present.
// Safe for concurrent use.
func (bf *BloomFilter) Contains(key string) bool {
	h1, h2 := bf.hash(key)
	for i := uint64(0); i < bf.k; i++ {
		pos := (h1 + i*h2) % bf.m
		slot := pos / 64
		bit := pos % 64
		if bf.bits[slot].Load()&(1<<bit) == 0 {
			return false
		}
	}
	return true
}

// hash returns two independent 64-bit hashes using FNV-1a + FNV-1a with seed.
// This is the double-hashing technique for bloom filters.
func (bf *BloomFilter) hash(s string) (uint64, uint64) {
	h1 := fnv.New64a()
	h1.Write([]byte(s))
	v1 := h1.Sum64()

	h2 := fnv.New64()
	h2.Write([]byte(s))
	v2 := h2.Sum64()

	if v2 == 0 {
		v2 = 1
	}
	return v1, v2
}

// Constants used in the sizing formula.
const (
	ln2  = 0.6931471805599453
)

// log returns the natural logarithm of x, approximated for the bloom filter
// sizing formula. We only call this at construction time with the FPR constant,
// so precision is not critical.
func log(x float64) float64 {
	if x <= 0 {
		return 0
	}
	// Simple Taylor-series approximation for ln(x) around 1 for small positive x
	// Only used for FPR=0.01 → ln(0.01) ≈ -4.605, we hardcode common values.
	switch {
	case x == 0.01:
		return -4.605170185988091
	case x == 0.001:
		return -6.907755278982137
	case x == 0.1:
		return -2.3025850929940455
	default:
		// fallback: use math.Log from standard library approximation
		// ln(x) for 0 < x < 1
		return lnApprox(x)
	}
}

// lnApprox computes ln(x) for x in (0, 1] using Newton's method on e^y = x.
// Only used for non-standard FPR values.
func lnApprox(x float64) float64 {
	if x >= 1 {
		return 0
	}
	y := x - 1.0 // initial guess
	for i := 0; i < 10; i++ {
		ey := expApprox(y)
		y = y - (ey-x)/ey
	}
	return y
}

// expApprox approximates e^x using Taylor series (10 terms).
func expApprox(x float64) float64 {
	result := 1.0
	term := 1.0
	for i := 1; i <= 20; i++ {
		term *= x / float64(i)
		result += term
	}
	return result
}
