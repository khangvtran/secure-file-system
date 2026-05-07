package api

import (
	"encoding/json"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"net/http"
	"time"
)

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	// check method POST
	if r.Method != http.MethodPost {
		http.Error(w, "http method invalid", http.StatusMethodNotAllowed)
		return
	}

	// check the request body
	var loginRequest LoginRequest
	err := json.NewDecoder(r.Body).Decode(&loginRequest)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// check against the memory storage to verify  if the user exists
	hashedPassword, ok := s.usersHashedPassword[loginRequest.Username]
	if !ok {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	// check the password of the user is matching with the corresponding password in memory
	// use bcrypt library, which is based on Blowfish algorithm
	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(loginRequest.Password))
	if err != nil {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	// create a sessions id for the cookie
	sessionID := uuid.NewString()
	ttl := time.Now().Add(120 * time.Minute)

	s.mu.Lock()
	s.sessions[sessionID] = Session{
		Username: loginRequest.Username,
		Expiry:   ttl,
	}
	s.mu.Unlock()

	// set the client cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		Expires:  ttl,
	})

	w.Header().Set("Content-Type", "application/json")
	loginResponse := LoginResponse{
		Username: loginRequest.Username,
		Message:  "Login successful",
	}
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(loginResponse)
}
