.PHONY: help test bench bench-all bench-stat visualize clean fmt lint

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

test: ## Run all tests
	@echo "Running tests..."
	@go test ./...

test-verbose: ## Run all tests with verbose output
	@echo "Running tests with verbose output..."
	@go test -v ./...

bench: ## Run benchmarks for all algorithms
	@echo "Running benchmarks..."
	@cd spacesaving && go test -bench=. -benchmem
	@cd ../countminsketch && go test -bench=. -benchmem
	@cd ../topk && go test -bench=. -benchmem
	@cd ../naive && go test -bench=. -benchmem

bench-all: ## Run comprehensive benchmark comparison
	@echo "Running comprehensive benchmark comparison..."
	@go run benchmark_comparison.go

bench-stat: ## Run statistical benchmarks (20 runs)
	@echo "Running statistical benchmarks..."
	@go run statistical_benchmark.go -runs 20

bench-stat-verbose: ## Run statistical benchmarks with JSON output
	@echo "Running statistical benchmarks..."
	@go run statistical_benchmark.go -runs 20 -json

visualize: ## Generate visualization charts from latest benchmark results
	@echo "Generating visualization charts..."
	@python3 visualize_benchmarks.py benchmark_statistical_results_*.json || \
	 python3 visualize_benchmarks.py benchmark_results_*.txt || \
	 echo "No benchmark results found. Run 'make bench-stat' first."

clean: ## Clean generated files
	@echo "Cleaning generated files..."
	@rm -f benchmark_results_*.txt
	@rm -f benchmark_statistical_results_*.json
	@find . -name "*.test" -delete
	@find . -name "*.out" -delete

fmt: ## Format all Go code
	@echo "Formatting Go code..."
	@go fmt ./...

lint: ## Run linter (requires golangci-lint)
	@echo "Running linter..."
	@golangci-lint run || echo "golangci-lint not installed. Install with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"

install-deps: ## Install Python dependencies
	@echo "Installing Python dependencies..."
	@pip install -r requirements.txt

check: fmt test ## Format code and run tests

all: check bench-all ## Run all checks and benchmarks

