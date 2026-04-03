package api

import (
	"net/http"
)

// hello is an example API endpoint
func (s *Server) hello(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello"))
}
