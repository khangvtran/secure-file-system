package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestHello verifies that the hello endpoint returns 200 with the literal body "Hello".
func TestHello(t *testing.T) {
	s := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/hello", nil)
	rec := httptest.NewRecorder()
	s.hello(rec, req)

	assertStatus(t, rec, http.StatusOK)
	if got := rec.Body.String(); got != "Hello" {
		t.Errorf("body = %q, want %q", got, "Hello")
	}
}
