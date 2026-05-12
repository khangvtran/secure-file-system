package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestSession covers all session-validation paths of the session handler:
// a valid live session (200), a missing cookie (401), an unknown session ID (401),
// a pre-expired session (401), and HTTP method enforcement (only GET is accepted).
func TestSession(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		setup      func(t *testing.T, s *Server) *http.Cookie
		wantStatus int
	}{
		{
			name:   "valid session",
			method: http.MethodGet,
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return loginAndGetCookie(t, s)
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "no cookie",
			method:     http.MethodGet,
			setup:      func(t *testing.T, s *Server) *http.Cookie { return nil },
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:   "unknown session id",
			method: http.MethodGet,
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return sessionCookie("nonexistent-session-id")
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:   "expired session",
			method: http.MethodGet,
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return sessionCookie(addExpiredSession(s))
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:   "wrong http method POST",
			method: http.MethodPost,
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return loginAndGetCookie(t, s)
			},
			wantStatus: http.StatusMethodNotAllowed,
		},
		// Confirms that the method guard rejects all non-GET methods, not just POST.
		{
			name:   "wrong http method PUT",
			method: http.MethodPut,
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return loginAndGetCookie(t, s)
			},
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:   "wrong http method DELETE",
			method: http.MethodDelete,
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
			cookie := tc.setup(t, s)

			req := httptest.NewRequest(tc.method, "/api/session", nil)
			if cookie != nil {
				req.AddCookie(cookie)
			}
			rec := httptest.NewRecorder()
			s.session(rec, req)

			assertStatus(t, rec, tc.wantStatus)
		})
	}
}

// TestSession_ResponseBody verifies the Content-Type and JSON shape of a valid session check.
func TestSession_ResponseBody(t *testing.T) {
	s := newTestServer(t)
	cookie := loginAndGetCookie(t, s)

	req := httptest.NewRequest(http.MethodGet, "/api/session", nil)
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	s.session(rec, req)

	assertStatus(t, rec, http.StatusOK)

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json")
	}

	var resp SessionResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if resp.Message == "" {
		t.Error("expected non-empty message in session response")
	}
}

// TestSession_ExpiredSessionIsEvicted verifies that accessing an expired session removes it
// from server state — preventing the session map from accumulating stale entries.
func TestSession_ExpiredSessionIsEvicted(t *testing.T) {
	s := newTestServer(t)
	id := addExpiredSession(s)

	req := httptest.NewRequest(http.MethodGet, "/api/session", nil)
	req.AddCookie(sessionCookie(id))
	rec := httptest.NewRecorder()
	s.session(rec, req)

	assertStatus(t, rec, http.StatusUnauthorized)

	if _, ok := s.sessions[id]; ok {
		t.Error("expired session should have been evicted from server state on access")
	}
}
