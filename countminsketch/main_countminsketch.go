package countminsketch

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
)

type loginServer struct {
	sketch    *CountMinSketch
	userCache []string // Cache of seen users for top-k queries
	cacheSize int      // Maximum cache size
}

type loginRequest struct {
	UserID string `json:"user_id"`
}

type userCount struct {
	UserID string `json:"user_id"`
	Count  int    `json:"count"`
}

func main() {
	// Create sketch with error rate 1% and confidence 99%
	sketch, err := NewCountMinSketchWithErrorRate(0.01, 0.01)
	if err != nil {
		panic(err)
	}

	srv := &loginServer{
		sketch:    sketch,
		userCache: make([]string, 0, 10000), // Cache up to 10k users
		cacheSize: 10000,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/login", srv.handleLogin)
	mux.HandleFunc("/top-users", srv.handleTopUsers)
	mux.HandleFunc("/query", srv.handleQuery)
	http.ListenAndServe(":8080", mux)
}

func (s *loginServer) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == "" {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Update the sketch
	s.sketch.Update(req.UserID, 1)

	// Add to user cache if not already present
	s.addToCache(req.UserID)

	w.WriteHeader(http.StatusNoContent)
}

func (s *loginServer) handleTopUsers(w http.ResponseWriter, r *http.Request) {
	topN := 10
	if n := r.URL.Query().Get("n"); n != "" {
		if parsed, err := strconv.Atoi(n); err == nil && parsed > 0 {
			topN = parsed
		}
	}

	// Get top-k from cached users
	topItems := s.sketch.GetTopK(s.userCache, topN)

	// Convert to user list
	users := make([]string, len(topItems))
	for i, item := range topItems {
		users[i] = item.Item
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(users)
}

func (s *loginServer) handleQuery(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id parameter required", http.StatusBadRequest)
		return
	}

	count := s.sketch.Query(userID)

	response := userCount{
		UserID: userID,
		Count:  count,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

func (s *loginServer) addToCache(userID string) {
	// Check if user already exists in cache
	for _, cachedUser := range s.userCache {
		if cachedUser == userID {
			return
		}
	}

	// Add to cache if there's space
	if len(s.userCache) < s.cacheSize {
		s.userCache = append(s.userCache, userID)
	} else {
		// Replace a random user (simple eviction strategy)
		// In a real implementation, you might use LRU or other strategies
		s.userCache[len(s.userCache)%s.cacheSize] = userID
	}
}

// GetTopUsersWithCounts returns top users with their estimated counts
func (s *loginServer) GetTopUsersWithCounts(n int) []userCount {
	topItems := s.sketch.GetTopK(s.userCache, n)

	result := make([]userCount, len(topItems))
	for i, item := range topItems {
		result[i] = userCount{
			UserID: item.Item,
			Count:  item.Count,
		}
	}

	return result
}

// GetAllUserCounts returns counts for all cached users, sorted by count
func (s *loginServer) GetAllUserCounts() []userCount {
	result := make([]userCount, 0, len(s.userCache))

	for _, userID := range s.userCache {
		count := s.sketch.Query(userID)
		if count > 0 {
			result = append(result, userCount{
				UserID: userID,
				Count:  count,
			})
		}
	}

	// Sort by count (descending)
	sort.Slice(result, func(i, j int) bool {
		return result[i].Count > result[j].Count
	})

	return result
}
