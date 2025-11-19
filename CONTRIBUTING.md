# Contributing to Sketch Benchmarks

Thank you for your interest in contributing to Sketch Benchmarks! This document provides guidelines and instructions for contributing.

## Code of Conduct

This project adheres to a code of conduct that all contributors are expected to follow. Please be respectful and constructive in all interactions.

## How to Contribute

### Reporting Issues

If you find a bug or have a suggestion for improvement:

1. Check if the issue already exists in the issue tracker
2. Create a new issue with:
   - Clear description of the problem or feature
   - Steps to reproduce (for bugs)
   - Expected vs actual behavior
   - Environment details (Go version, OS, etc.)

### Submitting Pull Requests

1. **Fork the repository** and create a feature branch
2. **Make your changes** following the coding standards
3. **Add tests** for new functionality
4. **Update documentation** as needed
5. **Run tests and benchmarks** to ensure everything works
6. **Submit a pull request** with a clear description

### Development Setup

```bash
# Clone your fork
git clone https://github.com/YOUR_USERNAME/sketch-benchmarks.git
cd sketch-benchmarks

# Create a branch
git checkout -b feature/your-feature-name

# Make changes and test
go test ./...
go test -bench=. -benchmem ./...

# Commit and push
git commit -m "Add feature: description"
git push origin feature/your-feature-name
```

## Coding Standards

### Go Code Style

- Follow [Effective Go](https://golang.org/doc/effective_go.html) guidelines
- Use `gofmt` to format code
- Write clear, self-documenting code
- Add comments for exported functions and types
- Keep functions focused and small

### Testing Requirements

- All new code must include tests
- Aim for high test coverage
- Include both unit tests and integration tests
- Add benchmark tests for performance-critical code
- Follow existing test patterns

### Documentation

- Update README.md for user-facing changes
- Add inline comments for complex logic
- Document exported APIs
- Include usage examples

## Areas for Contribution

### High Priority

- **Performance optimizations** - Improve algorithm efficiency
- **Additional algorithms** - Implement other probabilistic data structures
- **Benchmark improvements** - Add more realistic workloads
- **Documentation** - Improve clarity and completeness

### Medium Priority

- **Visualization enhancements** - Better charts and analysis tools
- **Error handling** - More robust error handling and recovery
- **Concurrency improvements** - Better thread-safety and performance
- **CI/CD** - Automated testing and benchmarking

### Low Priority

- **Code cleanup** - Refactoring and simplification
- **Examples** - More usage examples and tutorials
- **Tooling** - Development and debugging tools

## Adding New Algorithms

If you want to add a new algorithm implementation:

1. Create a new directory (e.g., `hyperloglog/`)
2. Implement the core data structure
3. Add HTTP server for workload simulation (following existing patterns)
4. Create comprehensive test suite
5. Add benchmark tests
6. Update `benchmark_comparison.go` to include the new algorithm
7. Update README.md with algorithm description

### Algorithm Implementation Template

```go
package youralgorithm

import (
    "sync"
)

// YourDataStructure represents the algorithm
type YourDataStructure struct {
    // fields
    mu sync.RWMutex
}

// NewYourDataStructure creates a new instance
func NewYourDataStructure(params) *YourDataStructure {
    // implementation
}

// Update processes a new item
func (d *YourDataStructure) Update(item string, count int) {
    // implementation
}

// Query retrieves information
func (d *YourDataStructure) Query(item string) int {
    // implementation
}
```

## Benchmark Guidelines

When adding or modifying benchmarks:

- Use realistic workloads
- Test multiple data sizes
- Include concurrent access patterns
- Measure memory allocations
- Run multiple iterations for statistical significance
- Document benchmark methodology

## Commit Messages

Write clear, descriptive commit messages:

```
Add Space-Saving algorithm implementation

- Implement core Space-Saving data structure
- Add HTTP server for workload simulation
- Include comprehensive test suite
- Add benchmark tests for performance analysis
```

## Review Process

1. All pull requests require review
2. Address review comments promptly
3. Keep pull requests focused and small
4. Update your branch if the main branch changes
5. Ensure all tests pass before requesting review

## Questions?

If you have questions about contributing, please:

- Open an issue with the `question` label
- Check existing documentation
- Review existing code for examples

Thank you for contributing to Sketch Benchmarks!

