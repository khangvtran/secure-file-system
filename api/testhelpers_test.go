// Package api contains white-box handler tests for all API endpoints.
//
// # Test conventions
//
// Same package (package api): tests access unexported fields (e.g. s.sessions) to assert
// server-side state, not just HTTP responses. This is essential for security-critical checks
// such as verifying that logout actually evicts the session from memory.
//
// Table-driven subtests with t.Parallel(): each subtest constructs its own *Server so there
// is no shared mutable state between parallel runs.
//
// setup func(t, s): logout/session/files subtests accept a setup closure that receives the
// subtest's own *testing.T. This ensures t.Fatal in helpers like loginAndGetCookie targets
// the correct subtest rather than the parent.
//
// Handlers are invoked directly (no HTTP server): this removes network overhead and avoids
// TLS setup. req.SetPathValue is used where handlers read r.PathValue, replicating what
// http.ServeMux would do when matching a wildcard segment.
package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	testUser     = "user0"
	testPassword = "dummypassword0"
)

// newTestServer returns a Server with real bcrypt credentials and an empty session store.
func newTestServer(t *testing.T) *Server {
	t.Helper()
	return &Server{
		usersHashedPassword: createHashedUsers(),
		sessions:            make(map[string]Session),
	}
}

// loginAndGetCookie performs a valid login against s and returns the session_id cookie.
func loginAndGetCookie(t *testing.T, s *Server) *http.Cookie {
	t.Helper()
	body := `{"username":"` + testUser + `","password":"` + testPassword + `"}`
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
	rec := httptest.NewRecorder()
	s.login(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("setup login failed: status %d, body: %s", rec.Code, rec.Body.String())
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == "session_id" {
			return c
		}
	}
	t.Fatal("session_id cookie missing after login")
	return nil
}

// addExpiredSession inserts a pre-expired session directly into s.sessions and returns its ID.
// This avoids clock manipulation — the session is born already past its TTL.
func addExpiredSession(s *Server) string {
	const id = "expired-session-id"
	s.sessions[id] = Session{
		Username: testUser,
		Expiry:   time.Now().Add(-time.Hour),
	}
	return id
}

// sessionCookie returns a bare cookie with the given session ID value.
func sessionCookie(id string) *http.Cookie {
	return &http.Cookie{Name: "session_id", Value: id}
}

// assertStatus fails the test if the recorder's status code differs from want.
// The response body is included in the failure message for easier debugging.
func assertStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Errorf("status = %d, want %d (body: %q)", rec.Code, want, rec.Body.String())
	}
}
