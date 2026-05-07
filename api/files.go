package api

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
)

func (s *Server) files(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "http method invalid", http.StatusMethodNotAllowed)
		return
	}
	if _, _, ok := s.requireSession(w, r); !ok {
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

		entry := DirectoryEntry{
			Name: fileName,
			Type: fileType,
			Size: fileSize,
		}
		directoryResponse.Contents = append(directoryResponse.Contents, entry)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(directoryResponse)

}
