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

// TestLogin_CreatesSession verifies that a successful login persists a session server-side.
func TestLogin_CreatesSession(t *testing.T) {
	s := newTestServer(t)
	cookie := loginAndGetCookie(t, s)

	if _, ok := s.sessions[cookie.Value]; !ok {
		t.Errorf("no server-side session found for ID %q after login", cookie.Value)
	}
}
