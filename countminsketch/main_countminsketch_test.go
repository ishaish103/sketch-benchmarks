package countminsketch

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http/httptest"
	"testing"
)

// go test -bench=. -benchmem main_countminsketch.go main_countminsketch_test.go countminsketch.go

// Unit tests for the Count-Min Sketch algorithm

func TestNewCountMinSketch(t *testing.T) {
	cms := NewCountMinSketch(100, 5)

	width, depth := cms.GetDimensions()
	if width != 100 {
		t.Errorf("Expected width=100, got %d", width)
	}
	if depth != 5 {
		t.Errorf("Expected depth=5, got %d", depth)
	}

	// Check that table is initialized
	if len(cms.table) != 5 {
		t.Errorf("Expected table depth=5, got %d", len(cms.table))
	}
	for i, row := range cms.table {
		if len(row) != 100 {
			t.Errorf("Expected row %d width=100, got %d", i, len(row))
		}
	}
}

func TestNewCountMinSketchWithErrorRate(t *testing.T) {
	// Valid parameters
	cms, err := NewCountMinSketchWithErrorRate(0.01, 0.01)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}
	if cms == nil {
		t.Error("Expected non-nil sketch")
	}

	width, depth := cms.GetDimensions()
	expectedWidth := int(math.Ceil(math.E / 0.01))
	expectedDepth := int(math.Ceil(math.Log(1 / 0.01)))

	if width != expectedWidth {
		t.Errorf("Expected width=%d, got %d", expectedWidth, width)
	}
	if depth != expectedDepth {
		t.Errorf("Expected depth=%d, got %d", expectedDepth, depth)
	}

	// Invalid epsilon values
	invalidEpsilons := []float64{0, 1, -0.1, 1.1}
	for _, epsilon := range invalidEpsilons {
		_, err := NewCountMinSketchWithErrorRate(epsilon, 0.01)
		if err == nil {
			t.Errorf("Expected error for epsilon=%v, got nil", epsilon)
		}
	}

	// Invalid delta values
	invalidDeltas := []float64{0, 1, -0.1, 1.1}
	for _, delta := range invalidDeltas {
		_, err := NewCountMinSketchWithErrorRate(0.01, delta)
		if err == nil {
			t.Errorf("Expected error for delta=%v, got nil", delta)
		}
	}
}

func TestCountMinSketchPanic(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("Expected panic for invalid dimensions")
		}
	}()
	NewCountMinSketch(0, 5)
}

func TestCountMinSketchUpdate(t *testing.T) {
	cms := NewCountMinSketch(100, 5)

	// Test single update
	cms.Update("user1", 1)
	count := cms.Query("user1")
	if count != 1 {
		t.Errorf("Expected count=1 for user1, got %d", count)
	}

	// Test multiple updates
	cms.Update("user1", 5)
	count = cms.Query("user1")
	if count != 6 {
		t.Errorf("Expected count=6 for user1, got %d", count)
	}

	// Test different users
	cms.Update("user2", 3)
	count1 := cms.Query("user1")
	count2 := cms.Query("user2")

	if count1 != 6 {
		t.Errorf("Expected count=6 for user1, got %d", count1)
	}
	if count2 != 3 {
		t.Errorf("Expected count=3 for user2, got %d", count2)
	}
}

func TestCountMinSketchQuery(t *testing.T) {
	cms := NewCountMinSketch(100, 5)

	// Query non-existent item
	count := cms.Query("nonexistent")
	if count != 0 {
		t.Errorf("Expected count=0 for nonexistent item, got %d", count)
	}

	// Add items and query
	items := []string{"a", "b", "c", "d", "e"}
	expectedCounts := []int{10, 5, 15, 2, 8}

	for i, item := range items {
		cms.Update(item, expectedCounts[i])
	}

	for i, item := range items {
		count := cms.Query(item)
		// Count-Min Sketch may overestimate, so count >= expected
		if count < expectedCounts[i] {
			t.Errorf("Expected count>=%d for %s, got %d", expectedCounts[i], item, count)
		}
	}
}

func TestCountMinSketchGetTopK(t *testing.T) {
	cms := NewCountMinSketch(1000, 5) // Large width to reduce hash collisions

	// Add test data
	testData := map[string]int{
		"user1": 10,
		"user2": 5,
		"user3": 15,
		"user4": 2,
		"user5": 8,
	}

	items := make([]string, 0, len(testData))
	for item, count := range testData {
		cms.Update(item, count)
		items = append(items, item)
	}

	// Get top-3
	topK := cms.GetTopK(items, 3)
	if len(topK) != 3 {
		t.Errorf("Expected 3 items in top-k, got %d", len(topK))
	}

	// Check that results are sorted by count (descending)
	for i := 0; i < len(topK)-1; i++ {
		if topK[i].Count < topK[i+1].Count {
			t.Errorf("Top-k results not sorted: %d < %d", topK[i].Count, topK[i+1].Count)
		}
	}

	// Test with empty items list
	emptyTopK := cms.GetTopK([]string{}, 5)
	if len(emptyTopK) != 0 {
		t.Errorf("Expected empty result for empty items list, got %d items", len(emptyTopK))
	}

	// Test with k=0
	zeroTopK := cms.GetTopK(items, 0)
	if len(zeroTopK) != 0 {
		t.Errorf("Expected empty result for k=0, got %d items", len(zeroTopK))
	}
}

func TestCountMinSketchGetTotalCount(t *testing.T) {
	cms := NewCountMinSketch(100, 5)

	// Initially should be 0
	total := cms.GetTotalCount()
	if total != 0 {
		t.Errorf("Expected total=0 initially, got %d", total)
	}

	// Add some items
	cms.Update("user1", 5)
	cms.Update("user2", 3)
	cms.Update("user3", 7)

	total = cms.GetTotalCount()
	// Total should be at least the sum of updates (may be higher due to hash collisions)
	expectedMin := 5 + 3 + 7
	if total < expectedMin {
		t.Errorf("Expected total>=%d, got %d", expectedMin, total)
	}
}

func TestCountMinSketchReset(t *testing.T) {
	cms := NewCountMinSketch(100, 5)

	// Add some data
	cms.Update("user1", 10)
	cms.Update("user2", 5)

	// Verify data exists
	if cms.Query("user1") == 0 {
		t.Error("Expected non-zero count for user1 before reset")
	}

	// Reset
	cms.Reset()

	// Verify data is cleared
	if cms.Query("user1") != 0 {
		t.Errorf("Expected count=0 for user1 after reset, got %d", cms.Query("user1"))
	}
	if cms.Query("user2") != 0 {
		t.Errorf("Expected count=0 for user2 after reset, got %d", cms.Query("user2"))
	}
	if cms.GetTotalCount() != 0 {
		t.Errorf("Expected total=0 after reset, got %d", cms.GetTotalCount())
	}
}

func TestCountMinSketchMerge(t *testing.T) {
	cms1 := NewCountMinSketch(100, 5)
	cms2 := NewCountMinSketch(100, 5)

	// Add different data to each sketch
	cms1.Update("user1", 5)
	cms1.Update("user2", 3)

	cms2.Update("user2", 2) // Same user, different count
	cms2.Update("user3", 7)

	// Merge cms2 into cms1
	err := cms1.Merge(cms2)
	if err != nil {
		t.Errorf("Unexpected error during merge: %v", err)
	}

	// Check merged results
	count1 := cms1.Query("user1")
	count2 := cms1.Query("user2")
	count3 := cms1.Query("user3")

	if count1 < 5 {
		t.Errorf("Expected count>=5 for user1 after merge, got %d", count1)
	}
	if count2 < 5 { // 3 + 2
		t.Errorf("Expected count>=5 for user2 after merge, got %d", count2)
	}
	if count3 < 7 {
		t.Errorf("Expected count>=7 for user3 after merge, got %d", count3)
	}
}

func TestCountMinSketchMergeError(t *testing.T) {
	cms1 := NewCountMinSketch(100, 5)
	cms2 := NewCountMinSketch(200, 5) // Different width

	err := cms1.Merge(cms2)
	if err == nil {
		t.Error("Expected error when merging sketches with different dimensions")
	}
}

// HTTP endpoint tests

func TestLoginEndpoint(t *testing.T) {
	sketch, _ := NewCountMinSketchWithErrorRate(0.01, 0.01)
	srv := &loginServer{
		sketch:    sketch,
		userCache: make([]string, 0, 100),
		cacheSize: 100,
	}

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

	// Check that user was added to sketch
	count := srv.sketch.Query("user123")
	if count == 0 {
		t.Error("Expected non-zero count for user123 after login")
	}

	// Check that user was added to cache
	found := false
	for _, user := range srv.userCache {
		if user == "user123" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Expected user123 to be in cache")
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
	sketch, _ := NewCountMinSketchWithErrorRate(0.01, 0.01)
	srv := &loginServer{
		sketch:    sketch,
		userCache: make([]string, 0, 100),
		cacheSize: 100,
	}

	// Add some test data
	testUsers := []string{"user1", "user2", "user3"}
	for i, user := range testUsers {
		for j := 0; j < i+1; j++ {
			srv.sketch.Update(user, 1)
		}
		srv.addToCache(user)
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

	// Should return users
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

func TestQueryEndpoint(t *testing.T) {
	sketch, _ := NewCountMinSketchWithErrorRate(0.01, 0.01)
	srv := &loginServer{
		sketch:    sketch,
		userCache: make([]string, 0, 100),
		cacheSize: 100,
	}

	// Add test data
	srv.sketch.Update("user123", 5)

	// Valid query
	req := httptest.NewRequest("GET", "/query?user_id=user123", nil)
	w := httptest.NewRecorder()
	srv.handleQuery(w, req)

	if w.Code != 200 {
		t.Errorf("Expected status 200, got %d", w.Code)
	}

	var response userCount
	err := json.NewDecoder(w.Body).Decode(&response)
	if err != nil {
		t.Errorf("Failed to decode response: %v", err)
	}

	if response.UserID != "user123" {
		t.Errorf("Expected UserID=user123, got %s", response.UserID)
	}
	if response.Count < 5 {
		t.Errorf("Expected Count>=5, got %d", response.Count)
	}

	// Missing user_id parameter
	req = httptest.NewRequest("GET", "/query", nil)
	w = httptest.NewRecorder()
	srv.handleQuery(w, req)

	if w.Code != 400 {
		t.Errorf("Expected status 400 for missing parameter, got %d", w.Code)
	}
}

func TestAddToCache(t *testing.T) {
	srv := &loginServer{
		userCache: make([]string, 0, 3),
		cacheSize: 3,
	}

	// Add users to cache
	srv.addToCache("user1")
	srv.addToCache("user2")
	srv.addToCache("user3")

	if len(srv.userCache) != 3 {
		t.Errorf("Expected cache size=3, got %d", len(srv.userCache))
	}

	// Add duplicate user
	srv.addToCache("user1")
	if len(srv.userCache) != 3 {
		t.Errorf("Expected cache size=3 after duplicate, got %d", len(srv.userCache))
	}

	// Add user when cache is full (should replace)
	srv.addToCache("user4")
	if len(srv.userCache) != 3 {
		t.Errorf("Expected cache size=3 after overflow, got %d", len(srv.userCache))
	}
}

// Benchmark tests

func BenchmarkLoginRouteCountMinSketch(b *testing.B) {
	sketch, _ := NewCountMinSketchWithErrorRate(0.01, 0.01)
	srv := &loginServer{
		sketch:    sketch,
		userCache: make([]string, 0, 10000),
		cacheSize: 10000,
	}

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

func BenchmarkTopUsersRouteCountMinSketch(b *testing.B) {
	sketch, _ := NewCountMinSketchWithErrorRate(0.01, 0.01)
	srv := &loginServer{
		sketch:    sketch,
		userCache: make([]string, 0, 10000),
		cacheSize: 10000,
	}

	// Pre-populate with some data
	for i := 0; i < 1000; i++ {
		userID := fmt.Sprintf("user%d", i)
		srv.sketch.Update(userID, i%50+1)
		srv.addToCache(userID)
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

func BenchmarkQueryRouteCountMinSketch(b *testing.B) {
	sketch, _ := NewCountMinSketchWithErrorRate(0.01, 0.01)
	srv := &loginServer{
		sketch:    sketch,
		userCache: make([]string, 0, 10000),
		cacheSize: 10000,
	}

	// Pre-populate with some data
	srv.sketch.Update("user123", 100)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			req := httptest.NewRequest("GET", "/query?user_id=user123", nil)
			w := httptest.NewRecorder()

			srv.handleQuery(w, req)
		}
	})
}

func BenchmarkCountMinSketchScaling(b *testing.B) {
	dataSizes := []int{1000, 10000, 100000}

	for _, size := range dataSizes {
		b.Run(fmt.Sprintf("DataSize%d", size), func(b *testing.B) {
			// Skip very large datasets in short mode
			if testing.Short() && size > 10000 {
				b.Skip("Skipping large dataset in short mode")
			}

			sketch, _ := NewCountMinSketchWithErrorRate(0.01, 0.01)
			srv := &loginServer{
				sketch:    sketch,
				userCache: make([]string, 0, size),
				cacheSize: size,
			}

			// Pre-populate with data
			for i := 0; i < size; i++ {
				userID := fmt.Sprintf("user%d", i)
				srv.sketch.Update(userID, i%50+1)
				srv.addToCache(userID)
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

func BenchmarkConcurrentLoginAndTopUsersCountMinSketch(b *testing.B) {
	sketch, _ := NewCountMinSketchWithErrorRate(0.01, 0.01)
	srv := &loginServer{
		sketch:    sketch,
		userCache: make([]string, 0, 10000),
		cacheSize: 10000,
	}

	// Pre-populate with some initial data
	for i := 0; i < 100; i++ {
		userID := fmt.Sprintf("user%d", i)
		srv.sketch.Update(userID, 1)
		srv.addToCache(userID)
	}

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		userCounter := 0
		for pb.Next() {
			userCounter++

			// Alternate between login, top-users, and query requests
			switch userCounter % 3 {
			case 0:
				// Login request
				reqBody := loginRequest{UserID: fmt.Sprintf("user%d", userCounter)}
				jsonBody, _ := json.Marshal(reqBody)

				req := httptest.NewRequest("POST", "/login", bytes.NewReader(jsonBody))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()

				srv.handleLogin(w, req)
			case 1:
				// Top users request
				req := httptest.NewRequest("GET", "/top-users", nil)
				w := httptest.NewRecorder()

				srv.handleTopUsers(w, req)
			case 2:
				// Query request
				req := httptest.NewRequest("GET", fmt.Sprintf("/query?user_id=user%d", userCounter%100), nil)
				w := httptest.NewRecorder()

				srv.handleQuery(w, req)
			}
		}
	})
}

func BenchmarkCountMinSketchMemoryUsage(b *testing.B) {
	sketch, _ := NewCountMinSketchWithErrorRate(0.01, 0.01)
	srv := &loginServer{
		sketch:    sketch,
		userCache: make([]string, 0, 10000),
		cacheSize: 10000,
	}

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

		// Occasionally call other endpoints to measure their allocations
		if i%100 == 0 {
			req := httptest.NewRequest("GET", "/top-users", nil)
			w := httptest.NewRecorder()
			srv.handleTopUsers(w, req)
		}

		if i%50 == 0 {
			req := httptest.NewRequest("GET", fmt.Sprintf("/query?user_id=user%d", i%1000), nil)
			w := httptest.NewRecorder()
			srv.handleQuery(w, req)
		}
	}
}

func BenchmarkCountMinSketchAlgorithm(b *testing.B) {
	sketch, _ := NewCountMinSketchWithErrorRate(0.01, 0.01)

	b.Run("Update", func(b *testing.B) {
		b.ResetTimer()

		for i := 0; i < b.N; i++ {
			userID := fmt.Sprintf("user%d", i%10000)
			sketch.Update(userID, 1)
		}
	})

	b.Run("Query", func(b *testing.B) {
		// Pre-populate
		for i := 0; i < 10000; i++ {
			userID := fmt.Sprintf("user%d", i)
			sketch.Update(userID, i%50+1)
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			userID := fmt.Sprintf("user%d", i%10000)
			_ = sketch.Query(userID)
		}
	})

	b.Run("GetTopK", func(b *testing.B) {
		// Pre-populate
		items := make([]string, 1000)
		for i := 0; i < 1000; i++ {
			userID := fmt.Sprintf("user%d", i)
			sketch.Update(userID, i%50+1)
			items[i] = userID
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = sketch.GetTopK(items, 10)
		}
	})
}
