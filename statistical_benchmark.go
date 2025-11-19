package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// StatisticalResult holds mean, std dev, and confidence intervals
type StatisticalResult struct {
	Mean       float64 `json:"mean"`
	StdDev     float64 `json:"std_dev"`
	CI95Lower  float64 `json:"ci95_lower"`
	CI95Upper  float64 `json:"ci95_upper"`
	Min        float64 `json:"min"`
	Max        float64 `json:"max"`
	P50        float64 `json:"p50"`  // Median
	P95        float64 `json:"p95"`
	P99        float64 `json:"p99"`
	SampleSize int     `json:"sample_size"`
}

// BenchmarkResultWithStats extends BenchmarkResult with statistics
type BenchmarkResultWithStats struct {
	Name        string           `json:"name"`
	Algorithm   string           `json:"algorithm"`
	NsPerOp     StatisticalResult `json:"ns_per_op"`
	BytesPerOp  StatisticalResult `json:"bytes_per_op"`
	AllocsPerOp StatisticalResult `json:"allocs_per_op"`
}

func main() {
	numRuns := flag.Int("runs", 20, "Number of independent benchmark runs")
	algorithm := flag.String("algorithm", "", "Specific algorithm to benchmark (empty = all)")
	outputJSON := flag.Bool("json", true, "Output results as JSON")
	flag.Parse()

	algorithms := []string{"spacesaving", "topk", "naive", "countminsketch"}
	if *algorithm != "" {
		algorithms = []string{*algorithm}
	}

	fmt.Printf("🚀 Running Statistical Benchmarks (%d runs per algorithm)\n", *numRuns)
	fmt.Println(strings.Repeat("=", 60))

	allStatsResults := []BenchmarkResultWithStats{}

	for _, algo := range algorithms {
		fmt.Printf("\n📊 Processing %s...\n", algo)
		results, err := runBenchmarksWithStats(algo, *numRuns)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			continue
		}
		allStatsResults = append(allStatsResults, results...)
		fmt.Printf("✅ Completed %s (%d benchmarks)\n", algo, len(results))
	}

	if *outputJSON {
		// Output as JSON
		jsonData, err := json.MarshalIndent(allStatsResults, "", "  ")
		if err != nil {
			fmt.Printf("❌ Error marshaling JSON: %v\n", err)
			return
		}

		filename := fmt.Sprintf("benchmark_statistical_results_%s.json", time.Now().Format("2006-01-02_15-04-05"))
		err = os.WriteFile(filename, jsonData, 0644)
		if err != nil {
			fmt.Printf("❌ Error writing file: %v\n", err)
			return
		}

		fmt.Printf("\n💾 Statistical results saved to: %s\n", filename)

		// Also print summary table
		printSummaryTable(allStatsResults)
	} else {
		// Print human-readable format
		printDetailedResults(allStatsResults)
	}
}

func runBenchmarksWithStats(algorithm string, numRuns int) ([]BenchmarkResultWithStats, error) {
	// Collect all measurements across runs
	allMeasurements := make(map[string]struct {
		nsPerOp     []float64
		bytesPerOp  []int64
		allocsPerOp []int64
	})

	fmt.Printf("  Running %d independent benchmark runs...\n", numRuns)

	for run := 0; run < numRuns; run++ {
		cmd := exec.Command("go", "test", "-bench=.", "-benchmem", "-benchtime=1s")
		cmd.Dir = algorithm

		output, err := cmd.Output()
		if err != nil {
			// Some benchmarks might fail, continue
			fmt.Printf("  ⚠️  Run %d failed: %v\n", run+1, err)
			continue
		}

		// Parse this run's results
		results := parseBenchmarkOutputStats(string(output), algorithm)

		// Collect all measurements
		for _, result := range results {
			key := result.Name
			if allMeasurements[key].nsPerOp == nil {
				allMeasurements[key] = struct {
					nsPerOp     []float64
					bytesPerOp  []int64
					allocsPerOp []int64
				}{
					nsPerOp:     []float64{},
					bytesPerOp:  []int64{},
					allocsPerOp: []int64{},
				}
			}
			data := allMeasurements[key]
			data.nsPerOp = append(data.nsPerOp, result.NsPerOp)
			data.bytesPerOp = append(data.bytesPerOp, result.BytesPerOp)
			data.allocsPerOp = append(data.allocsPerOp, result.AllocsPerOp)
			allMeasurements[key] = data
		}

		if (run+1)%5 == 0 {
			fmt.Printf("    Completed %d/%d runs...\n", run+1, numRuns)
		}
	}

	// Calculate statistics for each benchmark
	var statsResults []BenchmarkResultWithStats
	for benchmarkName, measurements := range allMeasurements {
		if len(measurements.nsPerOp) < 3 {
			continue // Skip if not enough data
		}

		// Convert int64 slices to float64 for statistical calculations
		bytesFloats := make([]float64, len(measurements.bytesPerOp))
		allocsFloats := make([]float64, len(measurements.allocsPerOp))
		for i, v := range measurements.bytesPerOp {
			bytesFloats[i] = float64(v)
		}
		for i, v := range measurements.allocsPerOp {
			allocsFloats[i] = float64(v)
		}

		nsStats := calculateStatistics(measurements.nsPerOp)
		bytesStats := calculateStatistics(bytesFloats)
		allocsStats := calculateStatistics(allocsFloats)

		statsResults = append(statsResults, BenchmarkResultWithStats{
			Name:        benchmarkName,
			Algorithm:   algorithm,
			NsPerOp:     nsStats,
			BytesPerOp:  bytesStats,
			AllocsPerOp: allocsStats,
		})
	}

	return statsResults, nil
}

func calculateStatistics(values []float64) StatisticalResult {
	if len(values) == 0 {
		return StatisticalResult{}
	}

	// Sort for percentiles
	sorted := make([]float64, len(values))
	copy(sorted, values)
	sort.Float64s(sorted)

	// Calculate mean
	var sum float64
	for _, v := range values {
		sum += v
	}
	mean := sum / float64(len(values))

	// Calculate standard deviation
	var variance float64
	for _, v := range values {
		variance += (v - mean) * (v - mean)
	}
	stdDev := math.Sqrt(variance / float64(len(values)-1))

	// Calculate 95% confidence interval
	// Use t-distribution approximation
	tValue := 1.96 // For large n (n > 30), normal approximation
	if len(values) < 30 {
		// Approximate t-value for smaller samples
		if len(values) < 10 {
			tValue = 2.262 // For n=10, df=9
		} else if len(values) < 20 {
			tValue = 2.101 // For n=20, df=19
		} else {
			tValue = 2.045 // For n=30, df=29
		}
	}

	se := stdDev / math.Sqrt(float64(len(values))) // Standard error
	ci95Lower := mean - tValue*se
	ci95Upper := mean + tValue*se

	// Ensure CI doesn't go below 0 for non-negative metrics
	if ci95Lower < 0 {
		ci95Lower = 0
	}

	// Calculate percentiles
	p50 := percentile(sorted, 0.50)
	p95 := percentile(sorted, 0.95)
	p99 := percentile(sorted, 0.99)

	return StatisticalResult{
		Mean:       mean,
		StdDev:     stdDev,
		CI95Lower:  ci95Lower,
		CI95Upper:  ci95Upper,
		Min:        sorted[0],
		Max:        sorted[len(sorted)-1],
		P50:        p50,
		P95:        p95,
		P99:        p99,
		SampleSize: len(values),
	}
}

func percentile(sorted []float64, p float64) float64 {
	if len(sorted) == 0 {
		return 0
	}
	index := p * float64(len(sorted)-1)
	lower := int(index)
	upper := lower + 1
	if upper >= len(sorted) {
		return sorted[len(sorted)-1]
	}
	weight := index - float64(lower)
	return sorted[lower]*(1-weight) + sorted[upper]*weight
}

func parseBenchmarkOutputStats(output, algorithm string) []struct {
	Name        string
	NsPerOp     float64
	BytesPerOp  int64
	AllocsPerOp int64
} {
	var results []struct {
		Name        string
		NsPerOp     float64
		BytesPerOp  int64
		AllocsPerOp int64
	}

	// Regex to match benchmark lines
	benchmarkRegex := regexp.MustCompile(`^Benchmark(\w+)-\d+\s+(\d+)\s+([\d.]+)\s+ns/op(?:\s+(\d+)\s+B/op)?(?:\s+(\d+)\s+allocs/op)?`)

	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		matches := benchmarkRegex.FindStringSubmatch(line)
		if len(matches) >= 4 {
			nsPerOp, _ := strconv.ParseFloat(matches[3], 64)

			var bytesPerOp, allocsPerOp int64
			if len(matches) > 4 && matches[4] != "" {
				bytesPerOp, _ = strconv.ParseInt(matches[4], 10, 64)
			}
			if len(matches) > 5 && matches[5] != "" {
				allocsPerOp, _ = strconv.ParseInt(matches[5], 10, 64)
			}

			results = append(results, struct {
				Name        string
				NsPerOp     float64
				BytesPerOp  int64
				AllocsPerOp int64
			}{
				Name:        matches[1],
				NsPerOp:     nsPerOp,
				BytesPerOp:  bytesPerOp,
				AllocsPerOp: allocsPerOp,
			})
		}
	}

	return results
}

func printSummaryTable(results []BenchmarkResultWithStats) {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("📊 STATISTICAL SUMMARY TABLE")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Printf("%-20s %-15s %-25s %-25s\n", "Benchmark", "Algorithm", "Mean ± 95% CI (ns/op)", "Std Dev (ns/op)")
	fmt.Println(strings.Repeat("-", 80))

	// Group by normalized benchmark name
	benchmarkGroups := make(map[string][]BenchmarkResultWithStats)
	for _, result := range results {
		normalizedName := normalizeBenchmarkNameStats(result.Name)
		benchmarkGroups[normalizedName] = append(benchmarkGroups[normalizedName], result)
	}

	var groupNames []string
	for name := range benchmarkGroups {
		groupNames = append(groupNames, name)
	}
	sort.Strings(groupNames)

	for _, groupName := range groupNames {
		groupResults := benchmarkGroups[groupName]
		sort.Slice(groupResults, func(i, j int) bool {
			return groupResults[i].Algorithm < groupResults[j].Algorithm
		})

		for _, result := range groupResults {
			ciHalf := (result.NsPerOp.CI95Upper - result.NsPerOp.Mean)
			fmt.Printf("%-20s %-15s %10.1f ± %8.1f %15.1f\n",
				groupName,
				result.Algorithm,
				result.NsPerOp.Mean,
				ciHalf,
				result.NsPerOp.StdDev)
		}
		fmt.Println()
	}
}

func printDetailedResults(results []BenchmarkResultWithStats) {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("📊 DETAILED STATISTICAL RESULTS")
	fmt.Println(strings.Repeat("=", 80))

	for _, result := range results {
		fmt.Printf("\n🔧 %s - %s\n", strings.ToUpper(result.Algorithm), result.Name)
		fmt.Println(strings.Repeat("-", 60))
		fmt.Printf("  ns/op:     Mean=%.1f, StdDev=%.1f, CI95=[%.1f, %.1f], n=%d\n",
			result.NsPerOp.Mean, result.NsPerOp.StdDev,
			result.NsPerOp.CI95Lower, result.NsPerOp.CI95Upper, result.NsPerOp.SampleSize)
		fmt.Printf("  B/op:      Mean=%.1f, StdDev=%.1f, CI95=[%.1f, %.1f]\n",
			result.BytesPerOp.Mean, result.BytesPerOp.StdDev,
			result.BytesPerOp.CI95Lower, result.BytesPerOp.CI95Upper)
		fmt.Printf("  allocs/op: Mean=%.1f, StdDev=%.1f, CI95=[%.1f, %.1f]\n",
			result.AllocsPerOp.Mean, result.AllocsPerOp.StdDev,
			result.AllocsPerOp.CI95Lower, result.AllocsPerOp.CI95Upper)
	}
}

func normalizeBenchmarkNameStats(name string) string {
	// Remove algorithm-specific suffixes
	name = strings.TrimSuffix(name, "SpaceSaving")
	name = strings.TrimSuffix(name, "TopK")
	name = strings.TrimSuffix(name, "Naive")
	name = strings.TrimSuffix(name, "CountMinSketch")

	// Group similar operations
	if strings.Contains(name, "Login") {
		return "Login Route"
	}
	if strings.Contains(name, "TopUsers") {
		return "Top Users Route"
	}
	if strings.Contains(name, "Query") {
		return "Query Route"
	}
	if strings.Contains(name, "Update") {
		return "Update Operation"
	}
	if strings.Contains(name, "Concurrent") {
		return "Concurrent Operations"
	}
	if strings.Contains(name, "Memory") {
		return "Memory Usage"
	}
	if strings.Contains(name, "Scaling") || strings.Contains(name, "DataSize") {
		return "Scaling Performance"
	}
	if strings.Contains(name, "GetTopK") {
		return "Get Top-K"
	}

	return name
}
