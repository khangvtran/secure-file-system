package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestLogin covers the full input surface of the login handler:
// credential validity (correct, wrong password, unknown user), request body parsing
// (malformed JSON), and HTTP method enforcement (only POST is accepted).
// Each subtest creates its own server so sessions do not leak between cases.
func TestLogin(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
		wantCookie bool
	}{
		{
			name:       "valid credentials",
			method:     http.MethodPost,
			body:       `{"username":"user0","password":"dummypassword0"}`,
			wantStatus: http.StatusOK,
			wantCookie: true,
		},
		{
			name:       "wrong password",
			method:     http.MethodPost,
			body:       `{"username":"user0","password":"wrongpassword"}`,
			wantStatus: http.StatusUnauthorized,
			wantCookie: false,
		},
		{
			name:       "unknown user",
			method:     http.MethodPost,
			body:       `{"username":"nobody","password":"dummypassword0"}`,
			wantStatus: http.StatusUnauthorized,
			wantCookie: false,
		},
		{
			name:       "malformed json body",
			method:     http.MethodPost,
			body:       `not valid json`,
			wantStatus: http.StatusBadRequest,
			wantCookie: false,
		},
		{
			name:       "wrong http method GET",
			method:     http.MethodGet,
			body:       `{"username":"user0","password":"dummypassword0"}`,
			wantStatus: http.StatusMethodNotAllowed,
			wantCookie: false,
		},
		{
			name:       "wrong http method PUT",
			method:     http.MethodPut,
			body:       `{"username":"user0","password":"dummypassword0"}`,
			wantStatus: http.StatusMethodNotAllowed,
			wantCookie: false,
		},
		// Empty username is a valid JSON decode but maps to no entry in usersHashedPassword.
		{
			name:       "empty username",
			method:     http.MethodPost,
			body:       `{"username":"","password":"dummypassword0"}`,
			wantStatus: http.StatusUnauthorized,
			wantCookie: false,
		},
		// A body with no fields decodes to the zero value — empty username — same result.
		{
			name:       "empty body fields",
			method:     http.MethodPost,
			body:       `{}`,
			wantStatus: http.StatusUnauthorized,
			wantCookie: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := newTestServer(t)
			req := httptest.NewRequest(tc.method, "/api/login", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			s.login(rec, req)

			assertStatus(t, rec, tc.wantStatus)

			hasCookie := false
			for _, c := range rec.Result().Cookies() {
				if c.Name == "session_id" && c.Value != "" {
					hasCookie = true
				}
			}
			if hasCookie != tc.wantCookie {
				t.Errorf("hasCookie = %v, want %v", hasCookie, tc.wantCookie)
			}
		})
	}
}

// TestLogin_ResponseBody verifies the JSON shape and Content-Type of a successful login.
func TestLogin_ResponseBody(t *testing.T) {
	s := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(
		`{"username":"user0","password":"dummypassword0"}`,
	))
	rec := httptest.NewRecorder()
	s.login(rec, req)

	assertStatus(t, rec, http.StatusOK)

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json")
	}

	var resp LoginResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if resp.Username != testUser {
		t.Errorf("username = %q, want %q", resp.Username, testUser)
	}
	if resp.Message == "" {
		t.Error("expected non-empty message in login response")
	}
}

// TestLogin_CookieSecurityAttributes verifies that the session cookie returned on a
// successful login carries the security flags required by the design spec: HttpOnly
// (prevents JS access), Secure (HTTPS-only), SameSite=Lax (CSRF mitigation), and
// Path=/ (cookie is sent for all API routes).
func TestLogin_CookieSecurityAttributes(t *testing.T) {
	s := newTestServer(t)
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(
		`{"username":"user0","password":"dummypassword0"}`,
	))
	rec := httptest.NewRecorder()
	s.login(rec, req)

	assertStatus(t, rec, http.StatusOK)

	var cookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == "session_id" {
			cookie = c
			break
		}
	}
	if cookie == nil {
		t.Fatal("session_id cookie missing")
	}
	if !cookie.HttpOnly {
		t.Error("expected HttpOnly=true on session cookie")
	}
	if !cookie.Secure {
		t.Error("expected Secure=true on session cookie")
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, want %v", cookie.SameSite, http.SameSiteLaxMode)
	}
	if cookie.Path != "/" {
		t.Errorf("Path = %q, want %q", cookie.Path, "/")
	}
}

// TestLogin_DoubleLogin verifies that logging in twice with the same credentials
// creates two independent sessions rather than overwriting the first. Both session
// IDs must be present in server state simultaneously with distinct values.
func TestLogin_DoubleLogin(t *testing.T) {
	s := newTestServer(t)
	cookie1 := loginAndGetCookie(t, s)
	cookie2 := loginAndGetCookie(t, s)

	if cookie1.Value == cookie2.Value {
		t.Error("expected distinct session IDs for two logins, got same value")
	}
	if _, ok := s.sessions[cookie1.Value]; !ok {
		t.Errorf("first session %q missing from server state after second login", cookie1.Value)
	}
	if _, ok := s.sessions[cookie2.Value]; !ok {
		t.Errorf("second session %q missing from server state", cookie2.Value)
	}
}

// TestLogin_CreatesSession verifies that a successful login persists a session server-side.
func TestLogin_CreatesSession(t *testing.T) {
	s := newTestServer(t)
	cookie := loginAndGetCookie(t, s)

	if _, ok := s.sessions[cookie.Value]; !ok {
		t.Errorf("no server-side session found for ID %q after login", cookie.Value)
	}
}
