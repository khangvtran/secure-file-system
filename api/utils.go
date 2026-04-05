package api

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func (s Session) isExpired() bool {
	return s.Expiry.Before(time.Now())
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
