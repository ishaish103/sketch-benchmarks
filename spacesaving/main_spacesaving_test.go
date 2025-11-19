package spacesaving

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"sort"
	"testing"
)

// go test -bench=. -benchmem main_spacesaving.go main_spacesaving_test.go spacesaving.go

// Unit tests for the spacesaving algorithm

func TestNewSummary(t *testing.T) {
	s := NewSummary(5)
	if s.k != 5 {
		t.Errorf("Expected k=5, got %d", s.k)
	}
	if len(s.items) != 0 {
		t.Errorf("Expected empty items map, got %d items", len(s.items))
	}
}

func TestNewSummaryEpsilon(t *testing.T) {
	// Valid epsilon
	s, err := NewSummaryEpsilon(0.01)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if s.k != 100 {
		t.Errorf("Expected k=100 for epsilon=0.01, got %d", s.k)
	}

	// Invalid epsilon values
	testCases := []float64{0, 1, -0.1, 1.1}
	for _, epsilon := range testCases {
		_, err := NewSummaryEpsilon(epsilon)
		if err == nil {
			t.Errorf("Expected error for epsilon=%v, got nil", epsilon)
		}
	}
}

func TestSummaryUpdate(t *testing.T) {
	s := NewSummary(3)

	// Test adding items when not full
	s.Update("a", 1)
	s.Update("b", 2)
	s.Update("c", 3)

	if len(s.items) != 3 {
		t.Errorf("Expected 3 items, got %d", len(s.items))
	}

	// Check counts
	if s.items["a"].Count != 1 {
		t.Errorf("Expected count 1 for 'a', got %d", s.items["a"].Count)
	}
	if s.items["b"].Count != 2 {
		t.Errorf("Expected count 2 for 'b', got %d", s.items["b"].Count)
	}
	if s.items["c"].Count != 3 {
		t.Errorf("Expected count 3 for 'c', got %d", s.items["c"].Count)
	}

	// Test incrementing existing item
	s.Update("a", 2)
	if s.items["a"].Count != 3 {
		t.Errorf("Expected count 3 for 'a' after increment, got %d", s.items["a"].Count)
	}

	// Test eviction when full
	s.Update("d", 1)
	if len(s.items) != 3 {
		t.Errorf("Expected 3 items after eviction, got %d", len(s.items))
	}

	// The item with minimum count should be evicted
	// and 'd' should have count = min_count + 1
	if item, exists := s.items["d"]; !exists {
		t.Error("Expected 'd' to exist after eviction")
	} else if item.Count < 2 {
		t.Errorf("Expected 'd' count >= 2 after eviction, got %d", item.Count)
	}
}

func TestSummaryTopK(t *testing.T) {
	s := NewSummary(3)
	s.Update("a", 5)
	s.Update("b", 3)
	s.Update("c", 7)

	topK := s.TopK()
	if len(topK) != 3 {
		t.Errorf("Expected 3 items in TopK, got %d", len(topK))
	}

	// Sort by count to verify
	sort.Slice(topK, func(i, j int) bool {
		return topK[i].Count > topK[j].Count
	})

	expected := []struct {
		value string
		count int
	}{
		{"c", 7},
		{"a", 5},
		{"b", 3},
	}

	for i, exp := range expected {
		if topK[i].Value != exp.value || topK[i].Count != exp.count {
			t.Errorf("Expected item %d to be {%s, %d}, got {%s, %d}",
				i, exp.value, exp.count, topK[i].Value, topK[i].Count)
		}
	}
}

func TestSummaryErrorBounds(t *testing.T) {
	s := NewSummary(2)

	// Fill the summary
	s.Update("a", 10)
	s.Update("b", 5)

	// Force eviction
	s.Update("c", 1)

	// Check that error bounds are set correctly
	if item, exists := s.items["c"]; exists {
		if item.Error != 5 { // Should be the evicted item's count
			t.Errorf("Expected error=5 for evicted replacement, got %d", item.Error)
		}
		if item.Count != 6 { // Should be evicted_count + increment
			t.Errorf("Expected count=6 for evicted replacement, got %d", item.Count)
		}
	}
}

// HTTP endpoint tests

func TestLoginEndpoint(t *testing.T) {
	srv := &loginServer{summary: NewSummary(10)}

	// Valid request
	reqBody := loginRequest{UserID: "user123"}
	jsonBody, _ := json.Marshal(reqBody)
	req := httptest.NewRequest("POST", "/login", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	srv.handleLogin(w, req)

	if w.Code != 204 {
		t.Errorf("Expected status 204, got %d", w.Code)
	}

	// Check that user was added to summary
	topK := srv.summary.TopK()
	found := false
	for _, item := range topK {
		if item.Value == "user123" && item.Count == 1 {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected user123 to be in summary with count 1")
	}

	// Invalid request (empty UserID)
	reqBody = loginRequest{UserID: ""}
	jsonBody, _ = json.Marshal(reqBody)
	req = httptest.NewRequest("POST", "/login", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()

	srv.handleLogin(w, req)

	if w.Code != 400 {
		t.Errorf("Expected status 400 for invalid request, got %d", w.Code)
	}
}

func TestTopUsersEndpoint(t *testing.T) {
	srv := &loginServer{summary: NewSummary(10)}

	// Add some test data
	testUsers := []string{"user1", "user2", "user3"}
	for i, user := range testUsers {
		for j := 0; j < i+1; j++ {
			srv.summary.Update(user, 1)
		}
	}

	// Test default top-users
	req := httptest.NewRequest("GET", "/top-users", nil)
	w := httptest.NewRecorder()
	srv.handleTopUsers(w, req)

	if w.Code != 200 {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var users []string
	err := json.NewDecoder(w.Body).Decode(&users)
	if err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	// Should return users (order may vary due to spacesaving algorithm)
	if len(users) == 0 {
		t.Error("Expected non-empty users list")
	}

	// Test with n parameter
	req = httptest.NewRequest("GET", "/top-users?n=2", nil)
	w = httptest.NewRecorder()
	srv.handleTopUsers(w, req)

	if w.Code != 200 {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

// Benchmark tests

func BenchmarkLoginRouteSpaceSaving(b *testing.B) {
	srv := &loginServer{summary: NewSummary(100)}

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

func BenchmarkTopUsersRouteSpaceSaving(b *testing.B) {
	srv := &loginServer{summary: NewSummary(100)}

	// Pre-populate with some data
	for i := 0; i < 1000; i++ {
		userID := fmt.Sprintf("user%d", i)
		srv.summary.Update(userID, i%50+1)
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

func BenchmarkSpaceSavingScaling(b *testing.B) {
	dataSizes := []int{1000, 10000, 100000, 1000000}
	summarySize := 100

	for _, size := range dataSizes {
		b.Run(fmt.Sprintf("DataSize%d", size), func(b *testing.B) {
			srv := &loginServer{summary: NewSummary(summarySize)}

			// Pre-populate with data
			for i := 0; i < size; i++ {
				userID := fmt.Sprintf("user%d", i)
				srv.summary.Update(userID, i%50+1)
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

func BenchmarkConcurrentLoginAndTopUsersSpaceSaving(b *testing.B) {
	srv := &loginServer{summary: NewSummary(100)}

	// Pre-populate with some initial data
	for i := 0; i < 100; i++ {
		userID := fmt.Sprintf("user%d", i)
		srv.summary.Update(userID, 1)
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

func BenchmarkSpaceSavingMemoryUsage(b *testing.B) {
	srv := &loginServer{summary: NewSummary(100)}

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

func BenchmarkSpaceSavingAlgorithm(b *testing.B) {
	summarySize := 100

	b.Run("Update", func(b *testing.B) {
		s := NewSummary(summarySize)
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			userID := fmt.Sprintf("user%d", i%10000)
			s.Update(userID, 1)
		}
	})

	b.Run("TopK", func(b *testing.B) {
		s := NewSummary(summarySize)
		// Pre-populate
		for i := 0; i < 10000; i++ {
			userID := fmt.Sprintf("user%d", i)
			s.Update(userID, i%50+1)
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = s.TopK()
		}
	})
}
