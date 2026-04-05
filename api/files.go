package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

func (s *Server) files(w http.ResponseWriter, r *http.Request) {
	// check http method
	if r.Method != http.MethodGet {
		http.Error(w, "http method invalid", http.StatusMethodNotAllowed)
		return
	}

	// retrieve the cookie in the request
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

	absDirPath, err := resolveSafeDir(baseDir, requestedPath)
	if err != nil {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	files, err := os.ReadDir(absDirPath)
	if err != nil {
		http.Error(w, "Directory not found", http.StatusNotFound)
		return
	}
	// End of Path Traversal prevention

	directoryResponse := DirectoryResponse{
		Name:     requestedPath,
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
