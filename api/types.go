package api

// Login
type LoginRequest struct {
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

type LoginResponse struct {
	Username string `json:"username,omitempty"`
	Message  string `json:"message,omitempty"`
}

// Types for Entry of the directories
type EntryType string

const (
	EntryTypeFile EntryType = "file"
	EntryTypeDir  EntryType = "dir"
)

type DirectoryEntry struct {
	Name string    `json:"name"`
	Type EntryType `json:"type"`
	Size int64     `json:"size"`
}

type DirectoryResponse struct {
	Name     string           `json:"name"`
	Type     EntryType        `json:"type"`
	Size     int64            `json:"size"`
	Contents []DirectoryEntry `json:"contents"`
}
