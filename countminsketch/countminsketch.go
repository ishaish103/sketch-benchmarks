package countminsketch

import (
	"fmt"
	"hash/fnv"
	"math"
	"sync"
)

// CountMinSketch represents a probabilistic data structure for frequency estimation
type CountMinSketch struct {
	width int          // Number of buckets per hash function
	depth int          // Number of hash functions
	table [][]int      // 2D array of counters
	seeds []uint32     // Seeds for hash functions
	mu    sync.RWMutex // Mutex for thread safety
}

// NewCountMinSketch creates a new Count-Min Sketch with specified width and depth
func NewCountMinSketch(width, depth int) *CountMinSketch {
	if width <= 0 || depth <= 0 {
		panic("width and depth must be positive")
	}

	cms := &CountMinSketch{
		width: width,
		depth: depth,
		table: make([][]int, depth),
		seeds: make([]uint32, depth),
	}

	// Initialize the table
	for i := 0; i < depth; i++ {
		cms.table[i] = make([]int, width)
		cms.seeds[i] = uint32(i*31 + 17) // Simple seed generation
	}

	return cms
}

// NewCountMinSketchWithErrorRate creates a Count-Min Sketch with specified error rate and confidence
// epsilon: error rate (e.g., 0.01 for 1% error)
// delta: failure probability (e.g., 0.01 for 99% confidence)
func NewCountMinSketchWithErrorRate(epsilon, delta float64) (*CountMinSketch, error) {
	if epsilon <= 0 || epsilon >= 1 {
		return nil, fmt.Errorf("epsilon must be in (0,1), got %v", epsilon)
	}
	if delta <= 0 || delta >= 1 {
		return nil, fmt.Errorf("delta must be in (0,1), got %v", delta)
	}

	width := int(math.Ceil(math.E / epsilon))
	depth := int(math.Ceil(math.Log(1 / delta)))

	return NewCountMinSketch(width, depth), nil
}

// hash computes hash value for given string using specified seed
func (cms *CountMinSketch) hash(s string, seed uint32) uint32 {
	h := fnv.New32a()
	h.Write([]byte(s))
	hash := h.Sum32()

	// Mix with seed
	hash ^= seed
	hash *= 0x85ebca6b
	hash ^= hash >> 13
	hash *= 0xc2b2ae35
	hash ^= hash >> 16

	return hash
}

// Update increments the count for the given item
func (cms *CountMinSketch) Update(item string, count int) {
	cms.mu.Lock()
	defer cms.mu.Unlock()

	for i := 0; i < cms.depth; i++ {
		hash := cms.hash(item, cms.seeds[i])
		bucket := int(hash % uint32(cms.width))
		cms.table[i][bucket] += count
	}
}

// Query returns the estimated count for the given item
func (cms *CountMinSketch) Query(item string) int {
	cms.mu.RLock()
	defer cms.mu.RUnlock()

	minCount := math.MaxInt32
	for i := 0; i < cms.depth; i++ {
		hash := cms.hash(item, cms.seeds[i])
		bucket := int(hash % uint32(cms.width))
		count := cms.table[i][bucket]
		if count < minCount {
			minCount = count
		}
	}

	if minCount == math.MaxInt32 {
		return 0
	}
	return minCount
}

// GetTopK returns the top-k most frequent items (approximation)
// Note: This is not the primary use case for Count-Min Sketch
// For better top-k performance, use Space-Saving algorithm instead
func (cms *CountMinSketch) GetTopK(items []string, k int) []ItemCount {
	cms.mu.RLock()
	defer cms.mu.RUnlock()

	if k <= 0 || len(items) == 0 {
		return []ItemCount{}
	}

	// Get counts for all provided items
	itemCounts := make([]ItemCount, 0, len(items))
	for _, item := range items {
		count := cms.queryUnsafe(item) // Use unsafe version since we already have lock
		if count > 0 {
			itemCounts = append(itemCounts, ItemCount{
				Item:  item,
				Count: count,
			})
		}
	}

	// Sort by count (descending)
	for i := 0; i < len(itemCounts)-1; i++ {
		for j := i + 1; j < len(itemCounts); j++ {
			if itemCounts[j].Count > itemCounts[i].Count {
				itemCounts[i], itemCounts[j] = itemCounts[j], itemCounts[i]
			}
		}
	}

	// Return top-k
	if k > len(itemCounts) {
		k = len(itemCounts)
	}
	return itemCounts[:k]
}

// queryUnsafe is an internal method that doesn't acquire locks
func (cms *CountMinSketch) queryUnsafe(item string) int {
	minCount := math.MaxInt32
	for i := 0; i < cms.depth; i++ {
		hash := cms.hash(item, cms.seeds[i])
		bucket := int(hash % uint32(cms.width))
		count := cms.table[i][bucket]
		if count < minCount {
			minCount = count
		}
	}

	if minCount == math.MaxInt32 {
		return 0
	}
	return minCount
}

// ItemCount represents an item and its estimated count
type ItemCount struct {
	Item  string
	Count int
}

// GetDimensions returns the width and depth of the sketch
func (cms *CountMinSketch) GetDimensions() (width, depth int) {
	cms.mu.RLock()
	defer cms.mu.RUnlock()
	return cms.width, cms.depth
}

// GetTotalCount returns the total count across all buckets in the first row
// This gives an estimate of the total number of items processed
func (cms *CountMinSketch) GetTotalCount() int {
	cms.mu.RLock()
	defer cms.mu.RUnlock()

	total := 0
	for _, count := range cms.table[0] {
		total += count
	}
	return total
}

// Reset clears all counters in the sketch
func (cms *CountMinSketch) Reset() {
	cms.mu.Lock()
	defer cms.mu.Unlock()

	for i := 0; i < cms.depth; i++ {
		for j := 0; j < cms.width; j++ {
			cms.table[i][j] = 0
		}
	}
}

// Merge combines this sketch with another sketch of the same dimensions
func (cms *CountMinSketch) Merge(other *CountMinSketch) error {
	cms.mu.Lock()
	defer cms.mu.Unlock()
	other.mu.RLock()
	defer other.mu.RUnlock()

	if cms.width != other.width || cms.depth != other.depth {
		return fmt.Errorf("cannot merge sketches with different dimensions: (%d,%d) vs (%d,%d)",
			cms.width, cms.depth, other.width, other.depth)
	}

	for i := 0; i < cms.depth; i++ {
		for j := 0; j < cms.width; j++ {
			cms.table[i][j] += other.table[i][j]
		}
	}

	return nil
}
