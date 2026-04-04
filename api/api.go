package api

import (
	"io/fs"
	"net/http"
)

// Server serves the directory browser API and webapp.
type Server struct {
	handler  http.Handler
	users    map[string]string // username string -> hashed password string
	sessions map[string]string // sessionID string -> username string
}

// NewServer creates a directory browser server.
// It serves webassets from the provided filesystem.
func NewServer(webassets fs.FS) (*Server, error) {
	mux := http.NewServeMux()
	s := &Server{
		handler:  mux,
		users:    createHashedUsers(),
		sessions: make(map[string]string),
	}

	// API routes
	mux.Handle("/api/hello", http.HandlerFunc(s.hello))
	mux.Handle("/api/files/{dirpath...}", http.HandlerFunc(s.files))
	mux.Handle("/api/login", http.HandlerFunc(s.login))

	// web assets
	hfs := http.FS(webassets)
	files := http.FileServer(hfs)
	mux.Handle("/assets/", files)
	mux.Handle("/favicon.ico", files)

	// fall back to index.html for all unknown routes
	mux.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, webassets, "index.html")
	}))

	return s, nil
}

func (s *Server) ListenAndServe(addr string) error {
	return http.ListenAndServe(addr, s.handler)
}

func (s *Server) ListenAndServeTLS(addr string, cert string, key string) error {
	return http.ListenAndServeTLS(addr, cert, key, s.handler)

}
