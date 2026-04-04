package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (s *Server) files(w http.ResponseWriter, r *http.Request) {
	// check http method
	if r.Method != http.MethodGet {
		http.Error(w, "http method invalid", http.StatusMethodNotAllowed)
		return
	}

	// retriev the cookie in the request
	c, err := r.Cookie("session_id")
	if err != nil {
		http.Error(w, "Unauthorized. Missing or invalid cookie", http.StatusUnauthorized)
		return
	}

	// retrieve the in-memory session from the sessionId (the cookie's value)
	sessionId := c.Value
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

	// Path Traversal prevention
	//Set the highest directory for the API
	baseDir := "."
	// retrieve the directory path from the path params
	requestedPath := r.PathValue("dirpath")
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
		http.Error(w, "failed to resolve base directory", http.StatusInternalServerError)
		return
	}
	// "./web/src" -> /Users/KhangTran/teleport/int-fs-khangtran/web/src
	absDirPath, err := filepath.Abs(dirPath)
	if err != nil {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	// Final containment check:
	// absDirPath must be either exactly absBaseDir,
	// or a child path underneath absBaseDir.
	// This prevents traversal like ../../.. from escaping the project directory.
	if absDirPath != absBaseDir && !strings.HasPrefix(absDirPath, absBaseDir+string(os.PathSeparator)) {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	files, err := os.ReadDir(absDirPath)
	if err != nil {
		http.Error(w, "Directory not found", http.StatusNotFound)
		return
	}

	directoryResponse := DirectoryResponse{
		Name:     dirPath,
		Type:     EntryTypeDir,
		Size:     0, // dummy value.
		Contents: []DirectoryEntry{},
	}

	for _, file := range files {
		fileName := file.Name()
		fileType := EntryTypeFile
		if file.IsDir() {
			fileType = EntryTypeDir
		}

		// Use filepath.Join instead of string concatenation for safer path building.
		fileFullPath := filepath.Join(absDirPath, fileName)

		fi, err := os.Stat(fileFullPath)
		if err != nil {
			http.Error(w, "failed to read file metadata", http.StatusInternalServerError)
			return
		}
		fileSize := fi.Size()

		//fmt.Printf("fileName: %v, type: %v, size (bytes): %v\n", fileName, fileType, fileSize)
		entry := DirectoryEntry{
			Name: fileName,
			Type: fileType,
			Size: fileSize,
		}
		directoryResponse.Contents = append(directoryResponse.Contents, entry)
	}
	fmt.Printf("directoryResponse: %v\n", directoryResponse)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(directoryResponse)

}
