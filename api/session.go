package api

import (
	"encoding/json"
	"net/http"
)

func (s *Server) session(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "http method invalid", http.StatusMethodNotAllowed)
		return
	}
	if _, _, ok := s.requireSession(w, r); !ok {
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(SessionResponse{Message: "Session is still valid"})
}
