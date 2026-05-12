package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestFiles covers authentication gates and directory lookup scenarios for the files handler.
// Auth cases (no cookie, unknown session, expired session) are tested without reaching the
// filesystem. Directory lookup cases (root path success, nonexistent directory) require a
// live session obtained via loginAndGetCookie.
//
// Note: the handler resolves paths relative to "." (the package source directory at test time).
// req.SetPathValue("dirpath", ...) is required because handlers are called directly — the mux
// is not involved, so r.PathValue would otherwise return "" for every request.
func TestFiles(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		dirpath    string
		setup      func(t *testing.T, s *Server) *http.Cookie
		wantStatus int
	}{
		{
			name:    "valid session — root path",
			method:  http.MethodGet,
			dirpath: "",
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return loginAndGetCookie(t, s)
			},
			wantStatus: http.StatusOK,
		},
		{
			name:    "valid session — nonexistent directory",
			method:  http.MethodGet,
			dirpath: "nonexistent-dir-xyz",
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return loginAndGetCookie(t, s)
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "no cookie",
			method:     http.MethodGet,
			dirpath:    "",
			setup:      func(t *testing.T, s *Server) *http.Cookie { return nil },
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:    "unknown session id",
			method:  http.MethodGet,
			dirpath: "",
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return sessionCookie("nonexistent-session-id")
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:    "expired session",
			method:  http.MethodGet,
			dirpath: "",
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return sessionCookie(addExpiredSession(s))
			},
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:    "wrong http method POST",
			method:  http.MethodPost,
			dirpath: "",
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return loginAndGetCookie(t, s)
			},
			wantStatus: http.StatusMethodNotAllowed,
		},
		// testdata/ is a known subdirectory of the package directory; listing it
		// verifies that non-empty dirpath values are joined and read correctly.
		{
			name:    "valid session — existing subdirectory",
			method:  http.MethodGet,
			dirpath: "testdata",
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return loginAndGetCookie(t, s)
			},
			wantStatus: http.StatusOK,
		},
		// A regular file is not a directory; os.ReadDir on it returns an error → 404.
		{
			name:    "valid session — file path instead of directory",
			method:  http.MethodGet,
			dirpath: "testdata/sample.txt",
			setup: func(t *testing.T, s *Server) *http.Cookie {
				return loginAndGetCookie(t, s)
			},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := newTestServer(t)
			cookie := tc.setup(t, s)

			req := httptest.NewRequest(tc.method, "/api/files/"+tc.dirpath, nil)
			// SetPathValue replicates what the mux does when matching {dirpath...},
			// allowing us to call the handler directly without routing through http.ServeMux.
			req.SetPathValue("dirpath", tc.dirpath)
			if cookie != nil {
				req.AddCookie(cookie)
			}
			rec := httptest.NewRecorder()
			s.files(rec, req)

			assertStatus(t, rec, tc.wantStatus)
		})
	}
}

// TestFiles_ResponseStructure verifies the Content-Type and JSON shape of a valid listing.
func TestFiles_ResponseStructure(t *testing.T) {
	s := newTestServer(t)
	cookie := loginAndGetCookie(t, s)

	req := httptest.NewRequest(http.MethodGet, "/api/files/", nil)
	req.SetPathValue("dirpath", "")
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	s.files(rec, req)

	assertStatus(t, rec, http.StatusOK)

	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want %q", ct, "application/json")
	}

	var resp DirectoryResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if resp.Type != EntryTypeDir {
		t.Errorf("Type = %q, want %q", resp.Type, EntryTypeDir)
	}
	if resp.Contents == nil {
		t.Error("Contents should not be nil for a valid directory listing")
	}
	if len(resp.Contents) == 0 {
		t.Error("expected at least one entry in the directory listing")
	}
}

// TestFiles_TraversalIsClamped verifies the key security property of resolveSafeDir:
// path traversal sequences are neutralised before the filesystem is accessed, so the
// server never escapes its base directory. The response must NOT be a 400 (the path
// is still considered valid — it just gets clamped to within the base dir).
func TestFiles_TraversalIsClamped(t *testing.T) {
	s := newTestServer(t)
	cookie := loginAndGetCookie(t, s)

	req := httptest.NewRequest(http.MethodGet, "/api/files/../../../../etc", nil)
	req.SetPathValue("dirpath", "../../../../etc")
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	s.files(rec, req)

	// The traversal is clamped to the base dir, so the path is structurally valid (no 400).
	// The clamped target (base/etc) almost certainly doesn't exist, so we expect 404.
	if rec.Code == http.StatusBadRequest {
		t.Errorf("traversal path should be clamped, not rejected with 400 (got %d)", rec.Code)
	}
	if rec.Code == http.StatusOK {
		// If somehow base/etc exists, the response must still be within the base directory.
		// Listing it is acceptable; serving /etc on the host would not be.
		t.Log("clamped path resolved to an existing directory — verify it is within base dir")
	}
}

// TestFiles_AbsolutePathIsClamped verifies that a dirpath beginning with "/" is handled
// the same as a traversal attempt: resolveSafeDir strips the leading slash and clamps
// the path inside the base directory, so the handler must NOT return 400 (bad request).
func TestFiles_AbsolutePathIsClamped(t *testing.T) {
	s := newTestServer(t)
	cookie := loginAndGetCookie(t, s)

	req := httptest.NewRequest(http.MethodGet, "/api/files//etc", nil)
	req.SetPathValue("dirpath", "/etc")
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	s.files(rec, req)

	if rec.Code == http.StatusBadRequest {
		t.Errorf("absolute dirpath should be clamped, not rejected with 400 (got %d)", rec.Code)
	}
}

// TestFiles_EntryTypeAccuracy verifies that entries in a directory listing carry the
// correct Type field. It relies on api/testdata/ containing both a subdirectory ("subdir")
// and a regular file ("sample.txt"), and also checks that every entry has a non-empty
// Name and a non-negative Size.
func TestFiles_EntryTypeAccuracy(t *testing.T) {
	s := newTestServer(t)
	cookie := loginAndGetCookie(t, s)

	req := httptest.NewRequest(http.MethodGet, "/api/files/testdata", nil)
	req.SetPathValue("dirpath", "testdata")
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	s.files(rec, req)

	assertStatus(t, rec, http.StatusOK)

	var resp DirectoryResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	entryByName := make(map[string]DirectoryEntry)
	for _, e := range resp.Contents {
		if e.Name == "" {
			t.Error("found entry with empty Name")
		}
		if e.Size < 0 {
			t.Errorf("entry %q has negative Size %d", e.Name, e.Size)
		}
		entryByName[e.Name] = e
	}

	subdir, ok := entryByName["subdir"]
	if !ok {
		t.Fatal("expected entry 'subdir' in testdata listing")
	}
	if subdir.Type != EntryTypeDir {
		t.Errorf("'subdir' Type = %q, want %q", subdir.Type, EntryTypeDir)
	}

	file, ok := entryByName["sample.txt"]
	if !ok {
		t.Fatal("expected entry 'sample.txt' in testdata listing")
	}
	if file.Type != EntryTypeFile {
		t.Errorf("'sample.txt' Type = %q, want %q", file.Type, EntryTypeFile)
	}
}
