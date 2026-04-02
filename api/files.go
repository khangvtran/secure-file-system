package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
)

func (s *Server) files(w http.ResponseWriter, r *http.Request) {
	dirPath := r.PathValue("dirpath")
	dirPath = fmt.Sprintf("./%s", dirPath)
	fmt.Println("dirPath: %s", dirPath)

	files, err := os.ReadDir(dirPath)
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

		fi, err := os.Stat(dirPath + "/" + fileName)
		if err != nil {
			log.Fatal(err)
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
