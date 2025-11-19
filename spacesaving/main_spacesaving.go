package spacesaving

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type loginServer struct {
	summary *Summary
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
	srv.summary = NewSummary(10)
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

	s.summary.Update(req.UserID, 1)
	w.WriteHeader(http.StatusNoContent)
}

func (s *loginServer) handleTopUsers(w http.ResponseWriter, r *http.Request) {
	topN := 10
	if n := r.URL.Query().Get("n"); n != "" {
		if parsed, err := strconv.Atoi(n); err == nil && parsed > 0 {
			topN = parsed
		}
	}

	topKItems := s.summary.TopK()

	// Limit to the smaller of topN or actual number of items
	limit := topN
	if len(topKItems) < limit {
		limit = len(topKItems)
	}

	users := make([]string, limit)
	for i := 0; i < limit; i++ {
		users[i] = topKItems[i].Value
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(users)
}
