# Algorithm Details

This document provides detailed descriptions of the algorithms implemented in this repository.

## Space-Saving Algorithm

The Space-Saving algorithm, introduced by Metwally et al., provides deterministic error bounds for identifying the most frequent items in a data stream with bounded memory.

### Characteristics

- **Memory Complexity:** O(k) where k is the number of counters
- **Time Complexity:** O(1) per update operation
- **Error Type:** Deterministic bounds
- **Best For:** Top-k frequent item queries

### How It Works

1. Maintains k counters for the k most frequent items
2. When a new item arrives:
   - If already tracked, increment its count
   - If not tracked and space available, add it with count 1
   - If not tracked and full, evict the item with minimum count and replace it
3. Error bounds: For any tracked item, true count is between (Count - Error) and Count

### Error Bounds

The algorithm provides deterministic error bounds:
- Error for an item = count of the evicted item that was replaced
- True count ∈ [Count - Error, Count]

### Configuration

```go
// Create with k counters
summary := spacesaving.NewSummary(100)

// Create with error bound epsilon
summary, err := spacesaving.NewSummaryEpsilon(0.01) // 1% error
```

## Count-Min Sketch

Count-Min Sketch is a probabilistic data structure for frequency estimation with configurable accuracy and confidence.

### Characteristics

- **Memory Complexity:** O(log(1/δ)/ε) where ε is error rate and δ is failure probability
- **Time Complexity:** O(d) per update where d is depth (number of hash functions)
- **Error Type:** Probabilistic bounds
- **Best For:** Frequency queries, not ideal for top-k without known items

### How It Works

1. Uses d hash functions and w buckets per hash function
2. For each update:
   - Hash the item with each hash function
   - Increment the corresponding bucket in each row
3. For queries:
   - Hash the item with each hash function
   - Return the minimum count across all buckets

### Error Bounds

- With probability at least (1-δ), the estimated count is at most the true count + εN
- Where N is the total number of items processed

### Configuration

```go
// Create with width and depth
sketch := countminsketch.NewCountMinSketch(1000, 5)

// Create with error rate and confidence
sketch, err := countminsketch.NewCountMinSketchWithErrorRate(0.01, 0.01)
// ε=0.01 (1% error), δ=0.01 (99% confidence)
```

## Heap-based Top-K

A heap-based approach for finding the top-k items using a min-heap.

### Characteristics

- **Memory Complexity:** O(n) where n is number of unique items
- **Time Complexity:** O(n log k) for top-k query
- **Error Type:** Exact results
- **Best For:** Small to medium datasets with exact requirements

### How It Works

1. Maintains a map of all items and their counts
2. For top-k queries:
   - Build a min-heap of size k
   - Iterate through all items
   - Maintain the k items with highest counts in the heap
3. Returns exact top-k items

### Limitations

- Memory grows linearly with number of unique items
- Not suitable for high-cardinality streams
- Exact results but poor scalability

## Naive Exact Counting

A baseline implementation using exact counting and sorting.

### Characteristics

- **Memory Complexity:** O(n) where n is number of unique items
- **Time Complexity:** O(n log n) for top-k query
- **Error Type:** Exact results
- **Best For:** Baseline comparison, small datasets

### How It Works

1. Maintains exact counts for all items
2. For top-k queries:
   - Sort all items by count
   - Return top k items

### Limitations

- Memory grows linearly with unique items
- Sorting overhead for large datasets
- Not suitable for production high-cardinality systems

## Algorithm Comparison

| Feature | Space-Saving | Count-Min Sketch | Heap Top-K | Naive |
|---------|-------------|------------------|------------|-------|
| Memory | O(k) | O(log(1/δ)/ε) | O(n) | O(n) |
| Update Time | O(1) | O(d) | O(1) | O(1) |
| Query Time | O(k) | O(d) | O(n log k) | O(n log n) |
| Error Type | Deterministic | Probabilistic | Exact | Exact |
| Top-K Support | Yes | Limited | Yes | Yes |
| Mergeable | No | Yes | No | No |

## Choosing the Right Algorithm

### Use Space-Saving When:
- You need top-k queries
- Memory is constrained
- Deterministic error bounds are required
- Stream size is unknown or very large

### Use Count-Min Sketch When:
- You need frequency queries for known items
- Probabilistic bounds are acceptable
- You need mergeable sketches (distributed systems)
- Memory efficiency is critical

### Use Heap Top-K When:
- Dataset is small to medium
- Exact results are required
- Memory is not a constraint
- Simple implementation is preferred

### Use Naive When:
- Dataset is very small
- Exact results are required
- Simplicity is more important than performance
- Baseline for comparison

## References

- Metwally, A., Agrawal, D., & Abbadi, A. E. (2005). Efficient computation of frequent and top-k elements in data streams. ICDT.
- Cormode, G., & Muthukrishnan, S. (2005). An improved data stream summary: the count-min sketch and its applications. Journal of Algorithms.

