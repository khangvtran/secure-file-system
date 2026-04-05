package api

import (
	"encoding/json"
	"net/http"
)

func (s *Server) session(w http.ResponseWriter, r *http.Request) {
	// check http method
	if r.Method != http.MethodGet {
		http.Error(w, "http method invalid", http.StatusMethodNotAllowed)
		return
	}

	// retrieve the cookie in the request
	c, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Unauthorized. Missing or invalid cookie", http.StatusUnauthorized)
		return
	}

	// retrieve the in-memory session from the sessionId (the cookie's value)
	sessionId := c.Value
	userSession, ok := s.sessions[sessionId]
	if !ok {
		http.Error(w, "Unauthorized. Session ID not found", http.StatusUnauthorized)
		return
	}

	// server side checking if the session token has not expired
	// as described in the design proposal, this step is for the server to independently check for session expiration
	if userSession.isExpired() {
		delete(s.sessions, sessionId)
		http.Error(w, "session expired", http.StatusUnauthorized)
		return
	}

	// session is still valid
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	sessionResponse := SessionResponse{Message: "Session is still valid"}
	_ = json.NewEncoder(w).Encode(sessionResponse)

}
