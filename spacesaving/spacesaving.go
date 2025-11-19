package spacesaving

import (
	"container/heap"
	"fmt"
	"sync"
)

type MinHeap []*Item

func (h MinHeap) Len() int           { return len(h) }
func (h MinHeap) Less(i, j int) bool { return h[i].Count < h[j].Count }
func (h MinHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

func (h *MinHeap) Push(x interface{}) {
	item := x.(*Item)
	item.index = len(*h)
	*h = append(*h, item)
}

func (h *MinHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

// Item holds a value, its estimated count, and the maximum possible overcount (error).
//
// For any item, the true count is between (Count - Error) and Count.
type Item struct {
	Value string // The item value
	Count int    // The estimated count
	Error int    // The maximum possible overcount
	index int    // Internal: index in the heap
}

func (i *Item) GetCount() int {
	return i.Count
}

// Summary holds the Space Saving sketch for tracking the most frequent items in a stream.
//
// Use NewSummaryEpsilon to create a Summary with a specified error bound.
type Summary struct {
	k     int
	items map[string]*Item
	heap  MinHeap
	mu    sync.RWMutex
}

// NewSummary creates a new Summary with k counters.
//
// Most users should prefer NewSummaryEpsilon for error-bound configuration.
func NewSummary(k int) *Summary {
	return &Summary{
		k:     k,
		items: make(map[string]*Item),
		heap:  make(MinHeap, 0, k),
	}
}

// NewSummaryEpsilon creates a Summary with error bound epsilon.
//
// Epsilon must be in (0,1). The number of counters is set to ceil(1/epsilon).
// For example, epsilon=0.01 gives at most 1% error in frequency estimates.
// Returns an error if epsilon is not in (0,1).
func NewSummaryEpsilon(epsilon float64) (*Summary, error) {
	if epsilon <= 0 || epsilon >= 1 {
		return nil, fmt.Errorf("epsilon must be in (0,1), got %v", epsilon)
	}
	k := int(1/epsilon + 0.9999999) // ceil(1/epsilon)
	return NewSummary(k), nil
}

// Update inserts or increments an item in the summary.
//
// If the item is already tracked, its count is incremented.
// If not and there is space, a new counter is created.
// If not and full, the item with the minimum count is evicted, and the new item is inserted with:
//   - Count = evicted item's count + inc
//   - Error = evicted item's count
func (s *Summary) Update(val string, inc int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if item, ok := s.items[val]; ok {
		item.Count += inc
		heap.Fix(&s.heap, item.index)
		return
	}

	if len(s.items) < s.k {
		item := &Item{Value: val, Count: inc, Error: 0}
		heap.Push(&s.heap, item)
		s.items[val] = item
	} else {
		// Evict min
		min := heap.Pop(&s.heap).(*Item)
		delete(s.items, min.Value)

		item := min
		item.Value = val
		item.Error = min.Count       // Set error to evicted count
		item.Count = min.Count + inc // Per paper: count = min.count + inc
		s.items[val] = item
		heap.Push(&s.heap, item)
	}
}

// TopK returns a slice of all tracked items, each with its value, estimated count, and error.
//
// The true count of each item is between (Count - Error) and Count.
func (s *Summary) TopK() []Item {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]Item, 0, len(s.items))
	for _, item := range s.items {
		out = append(out, *item)
	}
	return out
}

func (s *Summary) IsFull() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.items) >= s.k
}

func (s *Summary) Peek() *Item {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.heap) == 0 {
		return nil
	}
	return s.heap[0]
}

func (s *Summary) Pop() *Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.heap) == 0 {
		return nil
	}
	return heap.Pop(&s.heap).(*Item)
}
