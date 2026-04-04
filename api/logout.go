package api

import "net/http"

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	// check for HTTP method POST
	if r.Method != "POST" {
		http.Error(w, "http method invalid", http.StatusMethodNotAllowed)
		return
	}

	// retrieve the cookie in the request
	cookie, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Unauthorized. Missing or invalid cookie", http.StatusUnauthorized)
		return
	}

	// retrieve the in-memory session from the sessionId (the cookie's value)
	sessionId := cookie.Value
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

	// Delete session from backend memory
	delete(s.sessions, sessionId)

	// Unset cookie in browser
	// Important: Cookies are per browser, not per user, no need to sessionId here
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   true, // must match login cookie
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1, // tells browser to delete cookie immediately
	})

	w.WriteHeader(http.StatusNoContent)
}
