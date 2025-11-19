package naive

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"sync"
	"testing"
)

// BenchmarkLoginRoute benchmarks the /login endpoint
func BenchmarkLoginRoute(b *testing.B) {
	srv := &loginServer{}

	// Prepare request body
	reqBody := loginRequest{UserID: "user123"}
	jsonBody, _ := json.Marshal(reqBody)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			req := httptest.NewRequest("POST", "/login", bytes.NewReader(jsonBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			srv.handleLogin(w, req)
		}
	})
}

// BenchmarkLoginRouteMultipleUsers benchmarks /login with different users
func BenchmarkLoginRouteMultipleUsers(b *testing.B) {
	srv := &loginServer{}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		userCounter := 0
		for pb.Next() {
			userCounter++
			reqBody := loginRequest{UserID: fmt.Sprintf("user%d", userCounter)}
			jsonBody, _ := json.Marshal(reqBody)

			req := httptest.NewRequest("POST", "/login", bytes.NewReader(jsonBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			srv.handleLogin(w, req)
		}
	})
}

// BenchmarkTopUsersRoute benchmarks the /top-users endpoint
func BenchmarkTopUsersRoute(b *testing.B) {
	srv := &loginServer{}

	// Pre-populate with some data
	for i := 0; i < 1000; i++ {
		userID := fmt.Sprintf("user%d", i)
		for j := 0; j < i%50+1; j++ { // Varying login counts
			srv.increment(userID)
		}
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			req := httptest.NewRequest("GET", "/top-users", nil)
			w := httptest.NewRecorder()

			srv.handleTopUsers(w, req)
		}
	})
}

// BenchmarkTopUsersRouteWithParam benchmarks /top-users with different n values
func BenchmarkTopUsersRouteWithParam(b *testing.B) {
	srv := &loginServer{}

	// Pre-populate with data
	for i := 0; i < 1000; i++ {
		userID := fmt.Sprintf("user%d", i)
		for j := 0; j < i%50+1; j++ {
			srv.increment(userID)
		}
	}

	testCases := []struct {
		name string
		n    string
	}{
		{"Top5", "5"},
		{"Top10", "10"},
		{"Top50", "50"},
		{"Top100", "100"},
	}

	for _, tc := range testCases {
		b.Run(tc.name, func(b *testing.B) {
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					req := httptest.NewRequest("GET", "/top-users?n="+tc.n, nil)
					w := httptest.NewRecorder()

					srv.handleTopUsers(w, req)
				}
			})
		})
	}
}

// BenchmarkConcurrentLoginAndTopUsers benchmarks concurrent access to both endpoints
func BenchmarkConcurrentLoginAndTopUsers(b *testing.B) {
	srv := &loginServer{}

	// Pre-populate with some initial data
	for i := 0; i < 100; i++ {
		userID := fmt.Sprintf("user%d", i)
		srv.increment(userID)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		userCounter := 0
		for pb.Next() {
			userCounter++

			// Alternate between login and top-users requests
			if userCounter%2 == 0 {
				// Login request
				reqBody := loginRequest{UserID: fmt.Sprintf("user%d", userCounter)}
				jsonBody, _ := json.Marshal(reqBody)

				req := httptest.NewRequest("POST", "/login", bytes.NewReader(jsonBody))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()

				srv.handleLogin(w, req)
			} else {
				// Top users request
				req := httptest.NewRequest("GET", "/top-users", nil)
				w := httptest.NewRecorder()

				srv.handleTopUsers(w, req)
			}
		}
	})
}

// BenchmarkLoginRouteScaling benchmarks login performance with increasing data size
func BenchmarkLoginRouteScaling(b *testing.B) {
	dataSizes := []int{100, 1000, 10000, 100000}

	for _, size := range dataSizes {
		b.Run(fmt.Sprintf("DataSize%d", size), func(b *testing.B) {
			srv := &loginServer{}

			// Pre-populate with data
			for i := 0; i < size; i++ {
				userID := fmt.Sprintf("user%d", i)
				srv.increment(userID)
			}

			reqBody := loginRequest{UserID: "newuser"}
			jsonBody, _ := json.Marshal(reqBody)

			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					req := httptest.NewRequest("POST", "/login", bytes.NewReader(jsonBody))
					req.Header.Set("Content-Type", "application/json")
					w := httptest.NewRecorder()

					srv.handleLogin(w, req)
				}
			})
		})
	}
}

// BenchmarkTopUsersRouteScaling benchmarks top-users performance with increasing data size
func BenchmarkTopUsersRouteScaling(b *testing.B) {
	dataSizes := []int{100, 1000, 10000, 100000}

	for _, size := range dataSizes {
		b.Run(fmt.Sprintf("DataSize%d", size), func(b *testing.B) {
			srv := &loginServer{}

			// Pre-populate with data
			for i := 0; i < size; i++ {
				userID := fmt.Sprintf("user%d", i)
				for j := 0; j < i%50+1; j++ {
					srv.increment(userID)
				}
			}

			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				for pb.Next() {
					req := httptest.NewRequest("GET", "/top-users", nil)
					w := httptest.NewRecorder()

					srv.handleTopUsers(w, req)
				}
			})
		})
	}
}

// BenchmarkMemoryUsage benchmarks memory allocation patterns
func BenchmarkMemoryUsage(b *testing.B) {
	srv := &loginServer{}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		// Login operation
		reqBody := loginRequest{UserID: fmt.Sprintf("user%d", i)}
		jsonBody, _ := json.Marshal(reqBody)

		req := httptest.NewRequest("POST", "/login", bytes.NewReader(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		srv.handleLogin(w, req)

		// Occasionally call top-users to measure its allocations
		if i%100 == 0 {
			req := httptest.NewRequest("GET", "/top-users", nil)
			w := httptest.NewRecorder()
			srv.handleTopUsers(w, req)
		}
	}
}

// BenchmarkHighConcurrency tests performance under high concurrent load
func BenchmarkHighConcurrency(b *testing.B) {
	srv := &loginServer{}

	// Number of concurrent goroutines
	concurrency := 100

	b.ResetTimer()

	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for j := 0; j < b.N/concurrency; j++ {
				// Mix of login and top-users requests
				if j%3 == 0 {
					// Top users request
					req := httptest.NewRequest("GET", "/top-users", nil)
					w := httptest.NewRecorder()
					srv.handleTopUsers(w, req)
				} else {
					// Login request
					reqBody := loginRequest{UserID: fmt.Sprintf("worker%d_user%d", workerID, j)}
					jsonBody, _ := json.Marshal(reqBody)

					req := httptest.NewRequest("POST", "/login", bytes.NewReader(jsonBody))
					req.Header.Set("Content-Type", "application/json")
					w := httptest.NewRecorder()

					srv.handleLogin(w, req)
				}
			}
		}(i)
	}

	wg.Wait()
}
