package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type BenchmarkResult struct {
	Name        string
	Algorithm   string
	Iterations  int64
	NsPerOp     float64
	BytesPerOp  int64
	AllocsPerOp int64
}

type AlgorithmComparison struct {
	Algorithm string
	Results   []BenchmarkResult
}

func main() {
	fmt.Println("🚀 Running Comprehensive Benchmark Comparison")
	fmt.Println(strings.Repeat("=", 60))

	algorithms := []string{"spacesaving", "topk", "naive", "countminsketch"}
	allResults := make(map[string][]BenchmarkResult)

	for _, algo := range algorithms {
		fmt.Printf("\n📊 Running benchmarks for %s...\n", algo)
		results, err := runBenchmarks(algo)
		if err != nil {
			fmt.Printf("❌ Error running %s benchmarks: %v\n", algo, err)
			continue
		}
		allResults[algo] = results
		fmt.Printf("✅ Completed %s benchmarks (%d tests)\n", algo, len(results))
	}

	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("📈 BENCHMARK COMPARISON RESULTS")
	fmt.Println(strings.Repeat("=", 60))

	// Generate comparison report
	generateComparisonReport(allResults)

	// Generate detailed analysis
	generateDetailedAnalysis(allResults)

	// Save results to file
	saveResultsToFile(allResults)
}

func runBenchmarks(algorithm string) ([]BenchmarkResult, error) {
	cmd := exec.Command("go", "test", "-bench=.", "-benchmem")
	cmd.Dir = algorithm

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run benchmarks: %v", err)
	}

	return parseBenchmarkOutput(string(output), algorithm)
}

func parseBenchmarkOutput(output, algorithm string) ([]BenchmarkResult, error) {
	var results []BenchmarkResult

	// Regex to match benchmark lines
	benchmarkRegex := regexp.MustCompile(`^Benchmark(\w+)-\d+\s+(\d+)\s+([\d.]+)\s+ns/op(?:\s+(\d+)\s+B/op)?(?:\s+(\d+)\s+allocs/op)?`)

	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		matches := benchmarkRegex.FindStringSubmatch(line)
		if len(matches) >= 4 {
			iterations, _ := strconv.ParseInt(matches[2], 10, 64)
			nsPerOp, _ := strconv.ParseFloat(matches[3], 64)

			var bytesPerOp, allocsPerOp int64
			if len(matches) > 4 && matches[4] != "" {
				bytesPerOp, _ = strconv.ParseInt(matches[4], 10, 64)
			}
			if len(matches) > 5 && matches[5] != "" {
				allocsPerOp, _ = strconv.ParseInt(matches[5], 10, 64)
			}

			result := BenchmarkResult{
				Name:        matches[1],
				Algorithm:   algorithm,
				Iterations:  iterations,
				NsPerOp:     nsPerOp,
				BytesPerOp:  bytesPerOp,
				AllocsPerOp: allocsPerOp,
			}

			results = append(results, result)
		}
	}

	return results, nil
}

func generateComparisonReport(allResults map[string][]BenchmarkResult) {
	// Group similar benchmarks across algorithms
	benchmarkGroups := make(map[string][]BenchmarkResult)

	for _, results := range allResults {
		for _, result := range results {
			// Normalize benchmark names for comparison
			normalizedName := normalizeBenchmarkName(result.Name)
			benchmarkGroups[normalizedName] = append(benchmarkGroups[normalizedName], result)
		}
	}

	// Sort benchmark groups
	var groupNames []string
	for name := range benchmarkGroups {
		groupNames = append(groupNames, name)
	}
	sort.Strings(groupNames)

	fmt.Println("\n🔍 PERFORMANCE COMPARISON BY OPERATION TYPE")
	fmt.Println(strings.Repeat("-", 60))

	for _, groupName := range groupNames {
		results := benchmarkGroups[groupName]
		if len(results) <= 1 {
			continue // Skip if only one algorithm has this benchmark
		}

		fmt.Printf("\n📋 %s\n", groupName)
		fmt.Printf("%-15s %-12s %-12s %-12s %-12s\n", "Algorithm", "Iterations", "ns/op", "B/op", "allocs/op")
		fmt.Printf("%-15s %-12s %-12s %-12s %-12s\n", "---------", "----------", "-----", "----", "---------")

		// Sort by performance (ns/op)
		sort.Slice(results, func(i, j int) bool {
			return results[i].NsPerOp < results[j].NsPerOp
		})

		fastest := results[0].NsPerOp

		for _, result := range results {
			speedup := result.NsPerOp / fastest
			speedupStr := ""
			if speedup > 1.1 {
				speedupStr = fmt.Sprintf(" (%.1fx slower)", speedup)
			} else if speedup == 1.0 {
				speedupStr = " (fastest)"
			}

			fmt.Printf("%-15s %-12d %-12.1f %-12d %-12d%s\n",
				result.Algorithm,
				result.Iterations,
				result.NsPerOp,
				result.BytesPerOp,
				result.AllocsPerOp,
				speedupStr)
		}
	}
}

func generateDetailedAnalysis(allResults map[string][]BenchmarkResult) {
	fmt.Println("\n\n🎯 DETAILED ALGORITHM ANALYSIS")
	fmt.Println(strings.Repeat("=", 60))

	for algorithm, results := range allResults {
		if len(results) == 0 {
			continue
		}

		fmt.Printf("\n🔧 %s Algorithm\n", strings.ToUpper(algorithm))
		fmt.Printf(strings.Repeat("-", 30) + "\n")

		// Calculate statistics
		var totalOps, totalBytes, totalAllocs int64
		var totalTime float64

		fmt.Printf("%-40s %-12s %-12s %-12s\n", "Benchmark", "ns/op", "B/op", "allocs/op")
		fmt.Printf("%-40s %-12s %-12s %-12s\n", "---------", "-----", "----", "---------")

		for _, result := range results {
			fmt.Printf("%-40s %-12.1f %-12d %-12d\n",
				result.Name,
				result.NsPerOp,
				result.BytesPerOp,
				result.AllocsPerOp)

			totalOps += result.Iterations
			totalTime += result.NsPerOp * float64(result.Iterations)
			totalBytes += result.BytesPerOp * result.Iterations
			totalAllocs += result.AllocsPerOp * result.Iterations
		}

		avgNsPerOp := totalTime / float64(totalOps)
		avgBytesPerOp := float64(totalBytes) / float64(totalOps)
		avgAllocsPerOp := float64(totalAllocs) / float64(totalOps)

		fmt.Printf("\n📊 Summary Statistics:\n")
		fmt.Printf("   • Average ns/op:     %.1f\n", avgNsPerOp)
		fmt.Printf("   • Average B/op:      %.1f\n", avgBytesPerOp)
		fmt.Printf("   • Average allocs/op: %.1f\n", avgAllocsPerOp)
		fmt.Printf("   • Total operations:  %d\n", totalOps)

		// Algorithm-specific insights
		generateAlgorithmInsights(algorithm, results)
	}
}

func generateAlgorithmInsights(algorithm string, results []BenchmarkResult) {
	fmt.Printf("\n💡 %s Insights:\n", strings.Title(algorithm))

	switch algorithm {
	case "spacesaving":
		fmt.Printf("   • Excellent for top-k queries with bounded memory O(k)\n")
		fmt.Printf("   • Consistent performance regardless of dataset size\n")
		fmt.Printf("   • Best choice for finding heavy hitters in streams\n")

	case "countminsketch":
		fmt.Printf("   • Probabilistic frequency estimation with error bounds\n")
		fmt.Printf("   • Fixed memory usage O(log(1/δ)/ε)\n")
		fmt.Printf("   • Ideal for frequency queries, not top-k without known items\n")

	case "topk":
		fmt.Printf("   • Heap-based top-k with O(n log k) complexity\n")
		fmt.Printf("   • Exact results but memory grows with unique items\n")
		fmt.Printf("   • Good for smaller datasets with exact requirements\n")

	case "naive":
		fmt.Printf("   • Simple sorting approach O(n log n)\n")
		fmt.Printf("   • Exact results but poor scalability\n")
		fmt.Printf("   • Baseline for comparison purposes\n")
	}
}

func normalizeBenchmarkName(name string) string {
	// Remove algorithm-specific suffixes and normalize names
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

func saveResultsToFile(allResults map[string][]BenchmarkResult) {
	filename := fmt.Sprintf("benchmark_results_%s.txt", time.Now().Format("2006-01-02_15-04-05"))

	file, err := os.Create(filename)
	if err != nil {
		fmt.Printf("❌ Error creating results file: %v\n", err)
		return
	}
	defer file.Close()

	fmt.Fprintf(file, "Benchmark Comparison Results\n")
	fmt.Fprintf(file, "Generated: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Fprintf(file, strings.Repeat("=", 60)+"\n\n")

	for algorithm, results := range allResults {
		fmt.Fprintf(file, "%s Algorithm Results:\n", strings.ToUpper(algorithm))
		fmt.Fprintf(file, strings.Repeat("-", 30)+"\n")

		for _, result := range results {
			fmt.Fprintf(file, "%-40s %12.1f ns/op %8d B/op %8d allocs/op\n",
				result.Name, result.NsPerOp, result.BytesPerOp, result.AllocsPerOp)
		}
		fmt.Fprintf(file, "\n")
	}

	fmt.Printf("\n💾 Results saved to: %s\n", filename)
}
