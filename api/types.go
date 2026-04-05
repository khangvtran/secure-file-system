package api

import (
	"net/http"
	"time"
)

// Cookie Session and Server
type Session struct {
	Username string
	Expiry   time.Time
}

// Server serves the directory browser API and webapp.
type Server struct {
	handler             http.Handler
	usersHashedPassword map[string]string  // username string -> hashed password string
	sessions            map[string]Session // sessionID string -> Session{} instance
	//sessions map[string]string // sessionID string -> username string
}

// Login
type LoginRequest struct {
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

type LoginResponse struct {
	Username string `json:"username,omitempty"`
	Message  string `json:"message,omitempty"`
}

// Session
type SessionResponse struct {
	Message string `json:"message,omitempty"`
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
