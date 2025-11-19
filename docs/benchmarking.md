# Benchmarking Methodology

This document describes the benchmarking approach, metrics, and methodology used in this repository.

## Overview

The benchmarking suite is designed to provide comprehensive, statistically significant performance analysis of different algorithms for high-cardinality data stream processing.

## Benchmark Types

### 1. Unit Benchmarks

Test individual operations in isolation:

- **Update operations** - Measure insertion/update latency
- **Query operations** - Measure query/retrieval latency
- **Memory allocations** - Track memory usage patterns

### 2. Integration Benchmarks

Test complete workflows:

- **HTTP endpoint benchmarks** - Simulate real-world API usage
- **Concurrent access patterns** - Test thread-safety and contention
- **Scaling benchmarks** - Measure performance at different scales

### 3. Statistical Benchmarks

Multiple runs with statistical analysis:

- **Confidence intervals** - 95% CI for all metrics
- **Percentiles** - P50, P95, P99 latency measurements
- **Variance analysis** - Standard deviation and coefficient of variation

## Metrics Collected

### Time Metrics

- **ns/op** - Nanoseconds per operation
- **Mean latency** - Average operation time
- **Percentiles** - P50 (median), P95, P99
- **Min/Max** - Best and worst case performance

### Memory Metrics

- **B/op** - Bytes allocated per operation
- **allocs/op** - Number of allocations per operation
- **Peak memory** - Maximum memory usage
- **Memory efficiency** - Memory per tracked item

### Throughput Metrics

- **Ops/sec** - Operations per second
- **Throughput scaling** - How throughput changes with load
- **Concurrent throughput** - Performance under concurrency

## Benchmark Workloads

### Login Route Simulation

Simulates a high-frequency login tracking system:

```go
// Simulates: POST /login with user_id
// Measures: Update operation latency and memory
```

### Top Users Query

Simulates querying for top-k users:

```go
// Simulates: GET /top-users?n=k
// Measures: Query latency and memory
```

### Scaling Workloads

Tests performance at different data sizes:

- 100 items
- 1,000 items
- 10,000 items
- 100,000 items
- 1,000,000 items

### Concurrent Workloads

Tests thread-safety and contention:

- Concurrent updates
- Concurrent queries
- Mixed read/write patterns
- High concurrency (100+ goroutines)

## Statistical Methodology

### Multiple Runs

Each benchmark is run multiple times (default: 20 runs) to account for:

- System noise
- GC pauses
- CPU scheduling variations
- Cache effects

### Confidence Intervals

95% confidence intervals are calculated using:

- t-distribution for small samples (< 30)
- Normal approximation for large samples (≥ 30)
- Standard error: SE = σ / √n

### Outlier Handling

- Percentiles (P95, P99) provide insight into tail latencies
- Min/Max values show best and worst cases
- Median (P50) is less affected by outliers than mean

## Running Benchmarks

### Quick Benchmarks

```bash
# Run all benchmarks for an algorithm
cd spacesaving
go test -bench=. -benchmem
```

### Comprehensive Comparison

```bash
# Compare all algorithms
go run benchmark_comparison.go
```

### Statistical Analysis

```bash
# Run with statistical analysis (20 runs)
go run statistical_benchmark.go -runs 20

# Run for specific algorithm
go run statistical_benchmark.go -algorithm spacesaving -runs 30
```

### Visualization

```bash
# Generate charts from results
python3 visualize_benchmarks.py benchmark_statistical_results_*.json
```

## Interpreting Results

### Performance Comparison

When comparing algorithms:

1. **Look at mean latency** - Average performance
2. **Check confidence intervals** - Statistical significance
3. **Consider percentiles** - Tail latency matters
4. **Compare memory usage** - Cost implications
5. **Analyze scaling behavior** - How it performs at scale

### Statistical Significance

- If confidence intervals don't overlap, difference is significant
- Larger sample sizes provide more reliable results
- Consider both mean and percentiles

### Memory Analysis

- Lower B/op is better for cost efficiency
- Fewer allocs/op reduces GC pressure
- Consider memory scaling with data size

## Best Practices

### For Benchmark Authors

1. **Use realistic workloads** - Reflect actual usage patterns
2. **Test multiple scales** - Small to large datasets
3. **Include concurrent tests** - Real systems are concurrent
4. **Measure memory** - Use `-benchmem` flag
5. **Run multiple times** - Account for variance
6. **Document methodology** - Explain what you're measuring

### For Benchmark Consumers

1. **Run on your hardware** - Results vary by system
2. **Use statistical benchmarks** - Single runs can be misleading
3. **Consider your workload** - Results depend on access patterns
4. **Look at percentiles** - Mean doesn't tell the whole story
5. **Consider memory costs** - CPU isn't the only factor

## Limitations

### System-Dependent Results

Benchmark results depend on:

- CPU architecture and speed
- Memory bandwidth
- Operating system
- Go version
- System load

### Workload-Dependent Results

Performance characteristics depend on:

- Data distribution
- Access patterns
- Update vs query ratio
- Concurrency level

### Measurement Overhead

- Benchmark framework adds overhead
- HTTP server simulation adds overhead
- Results are relative, not absolute

## Future Improvements

- [ ] Add more realistic workloads
- [ ] Include distributed system benchmarks
- [ ] Add cost analysis (CPU + memory)
- [ ] Benchmark merge operations
- [ ] Add latency distribution histograms
- [ ] Include energy consumption metrics

