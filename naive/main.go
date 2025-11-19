package naive

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"sync"
)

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

	users := s.snapshotCounts()
	sort.Slice(users, func(i, j int) bool {
		return users[i].Count > users[j].Count
	})

	if len(users) > topN {
		users = users[:topN]
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(users)
}

func (s *loginServer) increment(userID string) {
	actual, _ := s.counts.LoadOrStore(userID, 1)
	if count, ok := actual.(int); ok {
		s.counts.Store(userID, count+1)
	}
}

func (s *loginServer) snapshotCounts() []userCount {
	var result []userCount
	s.counts.Range(func(key, value any) bool {
		userID, _ := key.(string)
		count, _ := value.(int)
		result = append(result, userCount{UserID: userID, Count: count})
		return true
	})
	return result
}
