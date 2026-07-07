package api

import (
	"net/http"

	"strmkit/engine"
)

type Server struct {
	eng  *engine.Engine
	addr string
}

func NewServer(eng *engine.Engine, addr string) *Server {
	return &Server{eng: eng, addr: addr}
}

func (s *Server) ListenAndServe() error {
	return http.ListenAndServe(s.addr, s.Handler())
}

// Handler returns the fully configured http.Handler with all middleware applied.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/tasks", s.handleCreate)
	mux.HandleFunc("GET /api/tasks", s.handleList)
	mux.HandleFunc("GET /api/tasks/{id}", s.handleGet)
	mux.HandleFunc("PUT /api/tasks/{id}", s.handleUpdate)
	mux.HandleFunc("DELETE /api/tasks/{id}", s.handleDelete)
	mux.HandleFunc("POST /api/tasks/{id}/run", s.handleRun)
	mux.HandleFunc("GET /api/tasks/{id}/logs", s.handleLogs)

	var handler http.Handler = mux
	handler = recoveryMiddleware(handler)
	handler = loggingMiddleware(handler)
	handler = corsMiddleware(handler)

	return handler
}
