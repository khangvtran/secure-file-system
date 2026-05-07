package api

import "net/http"

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "http method invalid", http.StatusMethodNotAllowed)
		return
	}
	_, sessionID, ok := s.requireSession(w, r)
	if !ok {
		return
	}

	// requireSession's deferred unlock has already run; take a fresh write lock to delete.
	s.mu.Lock()
	delete(s.sessions, sessionID)
	s.mu.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	w.WriteHeader(http.StatusNoContent)
}
