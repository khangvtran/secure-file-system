package api

import (
	"crypto/tls"
	"io/fs"
	"net/http"
)

// NewServer creates a directory browser server.
// It serves webassets from the provided filesystem.
func NewServer(webassets fs.FS) (*Server, error) {
	mux := http.NewServeMux()
	s := &Server{
		handler:             mux,
		usersHashedPassword: createHashedUsers(),
		sessions:            make(map[string]Session),
	}

	// API routes
	mux.Handle("/api/hello", http.HandlerFunc(s.hello))
	mux.Handle("/api/login", http.HandlerFunc(s.login))
	mux.Handle("/api/session", http.HandlerFunc(s.session))
	mux.Handle("/api/logout", http.HandlerFunc(s.logout))
	mux.Handle("/api/files/{dirpath...}", http.HandlerFunc(s.files))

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
	srv := &http.Server{
		Addr:    addr,
		Handler: s.handler,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS13,
		},
	}
	return srv.ListenAndServeTLS(cert, key)
}
