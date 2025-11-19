package topk

import (
	"container/heap"
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
)

type MinHeap []userCount

func (h MinHeap) Len() int           { return len(h) }
func (h MinHeap) Less(i, j int) bool { return h[i].Count < h[j].Count }
func (h MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *MinHeap) Push(x interface{}) {
	*h = append(*h, x.(userCount))
}

func (h *MinHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

type loginServer struct {
	counts sync.Map // map[string]int
}

type loginRequest struct {
	UserID string `json:"user_id"`
}

type userCount struct {
	UserID string `json:"user_id"`
	Count  int    `json:"count"`
}

func (u *userCount) GetCount() int {
	return u.Count
}

func main() {
	srv := &loginServer{}
	mux := http.NewServeMux()
	mux.HandleFunc("/login", srv.handleLogin)
	mux.HandleFunc("/top-users", srv.handleTopUsers)
	http.ListenAndServe(":8080", mux)
}

func (s *loginServer) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UserID == "" {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	s.increment(req.UserID)
	w.WriteHeader(http.StatusNoContent)
}

func (s *loginServer) handleTopUsers(w http.ResponseWriter, r *http.Request) {
	topN := 10
	if n := r.URL.Query().Get("n"); n != "" {
		if parsed, err := strconv.Atoi(n); err == nil && parsed > 0 {
			topN = parsed
		}
	}

	users := s.getTopKUsers(topN)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(users)
}

func (s *loginServer) increment(userID string) {
	actual, loaded := s.counts.LoadOrStore(userID, 1)
	if loaded {
		// User already existed, increment the count
		if count, ok := actual.(int); ok {
			s.counts.Store(userID, count+1)
		}
	}
	// If not loaded, the user was new and we already stored 1
}

// getTopKUsers uses a min-heap to efficiently find the top k users
// Time complexity: O(n log k) where n is total users and k is the requested top count
// Space complexity: O(k)
func (s *loginServer) getTopKUsers(k int) []userCount {
	if k <= 0 {
		return []userCount{}
	}

	h := &MinHeap{}
	heap.Init(h)

	// Iterate through all users and maintain a min-heap of size k
	s.counts.Range(func(key, value any) bool {
		userID, _ := key.(string)
		count, _ := value.(int)
		user := userCount{UserID: userID, Count: count}

		if h.Len() < k {
			// Heap not full, just add the element
			heap.Push(h, user)
		} else if count > (*h)[0].Count {
			// Current user has higher count than the minimum in heap
			// Replace the minimum with current user
			heap.Pop(h)
			heap.Push(h, user)
		}
		return true
	})

	// Extract all elements from heap and reverse to get descending order
	result := make([]userCount, h.Len())
	for i := len(result) - 1; i >= 0; i-- {
		result[i] = heap.Pop(h).(userCount)
	}

	return result
}
