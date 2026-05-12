package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestLogout covers all session states the logout handler must handle:
// a valid live session (204), a missing cookie (401), an unknown session ID (401),
// a pre-expired session (401), and HTTP method enforcement (only POST is accepted).
// The setup closure receives the subtest's *testing.T so helper failures are attributed
// to the correct subtest.
func TestLogout(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		setup      func(t *testing.T, s *Server) *http.Cookie
		wantStatus int
	}{
		{
			name:   "valid session",
			method: http.MethodPost,
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return loginAndGetCookie(t, s)
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "no cookie",
			method:     http.MethodPost,
			setup:      func(t *testing.T, s *Server) *http.Cookie { return nil },
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:   "unknown session id",
			method: http.MethodPost,
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return sessionCookie("nonexistent-session-id")
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:   "expired session",
			method: http.MethodPost,
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return sessionCookie(addExpiredSession(s))
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:   "wrong http method GET",
			method: http.MethodGet,
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return loginAndGetCookie(t, s)
			},
			wantStatus: http.StatusMethodNotAllowed,
		},
		// Confirms that the method guard is not accidentally limited to rejecting only GET.
		{
			name:   "wrong http method PUT",
			method: http.MethodPut,
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return loginAndGetCookie(t, s)
			},
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := newTestServer(t)
			// Pass the subtest's t so t.Fatal in helpers targets the right test.
			cookie := tc.setup(t, s)

			req := httptest.NewRequest(tc.method, "/api/logout", nil)
			if cookie != nil {
				req.AddCookie(cookie)
			}
			rec := httptest.NewRecorder()
			s.logout(rec, req)

			assertStatus(t, rec, tc.wantStatus)
		})
	}
}

// TestLogout_DoubleLogout verifies that a second logout attempt with the same cookie returns
// 401. Once the session is deleted from server state the cookie no longer maps to a valid
// session, so it must be treated identically to an unknown session ID.
func TestLogout_DoubleLogout(t *testing.T) {
	s := newTestServer(t)
	cookie := loginAndGetCookie(t, s)

	// First logout — must succeed.
	req1 := httptest.NewRequest(http.MethodPost, "/api/logout", nil)
	req1.AddCookie(cookie)
	rec1 := httptest.NewRecorder()
	s.logout(rec1, req1)
	assertStatus(t, rec1, http.StatusNoContent)

	// Second logout with the same now-invalidated cookie — must be rejected.
	req2 := httptest.NewRequest(http.MethodPost, "/api/logout", nil)
	req2.AddCookie(cookie)
	rec2 := httptest.NewRecorder()
	s.logout(rec2, req2)
	assertStatus(t, rec2, http.StatusUnauthorized)
}

// TestLogout_ClearsSession verifies that a successful logout removes the session from server
// state and sends a cookie header that instructs the browser to delete the cookie (MaxAge < 0).
func TestLogout_ClearsSession(t *testing.T) {
	s := newTestServer(t)
	cookie := loginAndGetCookie(t, s)
	sessionID := cookie.Value

	req := httptest.NewRequest(http.MethodPost, "/api/logout", nil)
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	s.logout(rec, req)

	assertStatus(t, rec, http.StatusNoContent)

	if _, ok := s.sessions[sessionID]; ok {
		t.Error("session still present in server state after logout")
	}

	for _, c := range rec.Result().Cookies() {
		if c.Name == "session_id" && c.MaxAge >= 0 {
			t.Errorf("session_id cookie not invalidated: MaxAge = %d, want < 0", c.MaxAge)
		}
	}
}
