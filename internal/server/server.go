package server

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/fingernailz/controller/internal/store"
)

type Server struct {
	store  *store.Store
	logger *slog.Logger
	mux    *http.ServeMux
}

func New(edgeStore *store.Store, logger *slog.Logger) http.Handler {
	s := &Server{
		store:  edgeStore,
		logger: logger,
		mux:    http.NewServeMux(),
	}

	s.mux.HandleFunc("GET /health", s.handleHealth)

	return requestLogger(logger, s.mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "controller",
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
