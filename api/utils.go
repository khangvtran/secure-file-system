package api

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (s Session) isExpired() bool {
	return s.Expiry.Before(time.Now())
}

// requireSession validates the session cookie on r and returns the session and
// its ID. On failure it writes a 401 response and returns false.
func (s *Server) requireSession(w http.ResponseWriter, r *http.Request) (Session, string, bool) {
	c, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Unauthorized. Missing or invalid cookie", http.StatusUnauthorized)
		return Session{}, "", false
	}
	sessionID := c.Value

	s.mu.RLock()
	sess, ok := s.sessions[sessionID]
	s.mu.RUnlock()

	if !ok {
		http.Error(w, "Unauthorized. Session ID not found", http.StatusUnauthorized)
		return Session{}, "", false
	}
	if sess.isExpired() {
		s.mu.Lock()
		// Re-check after lock upgrade: another goroutine may have already deleted it.
		if s2, still := s.sessions[sessionID]; still && s2.isExpired() {
			delete(s.sessions, sessionID)
		}
		s.mu.Unlock()
		http.Error(w, "session expired", http.StatusUnauthorized)
		return Session{}, "", false
	}
	return sess, sessionID, true
}

func resolveSafeDir(baseDir string, requestedPath string) (string, error) {
	// append / in front of the requestedPath, treat it like an absolute path
	// please notice that filepath.Clean() behaves differently between abs path and relative path
	// run clean so things like "../../foo becomes /foo
	// That means all the ".."  got cleaned away.
	cleanedPath := filepath.Clean("/" + requestedPath)
	// remove leading "/" to join it under baseDir later
	// e.g, "/web/src" -> "web/src"
	relativePath := strings.TrimPrefix(cleanedPath, "/")
	// Join the cleaned relative path to the allowed base directory
	// "." joins "web/src" -> "./web/src"
	dirPath := filepath.Join(baseDir, relativePath)
	// Resolve both paths to absolute form so we can reliably compare them.
	// from ".", we get absBaseDir = /Users/KhangTran/teleport/int-fs-khangtran
	absBaseDir, err := filepath.Abs(baseDir)
	if err != nil {
		//http.Error(w, "failed to resolve base directory", http.StatusInternalServerError)
		return "", fmt.Errorf("failed to resolve base directory: %w", err)
	}
	// "./web/src" -> /Users/KhangTran/teleport/int-fs-khangtran/web/src
	absDirPath, err := filepath.Abs(dirPath)
	if err != nil {
		//http.Error(w, "invalid path", http.StatusBadRequest)
		return "", fmt.Errorf("invalid path: %w", err)
	}
	// Final containment check:
	// absDirPath must be either exactly absBaseDir,
	// or a child path underneath absBaseDir.
	// This prevents traversal like ../../.. from escaping the project directory.
	if absDirPath != absBaseDir && !strings.HasPrefix(absDirPath, absBaseDir+string(os.PathSeparator)) {
		//http.Error(w, "invalid path", http.StatusBadRequest)
		return "", fmt.Errorf("invalid path: escapes base directory")
	}
	return absDirPath, nil
}
