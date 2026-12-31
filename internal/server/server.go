package server

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/fingernailz/controller/internal/store"
)

const maxReportBodyBytes = 1 << 20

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
	s.mux.HandleFunc("POST /report", s.handleReport)
	s.mux.HandleFunc("GET /state", s.handleState)

	return requestLogger(logger, s.mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "controller",
	})
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxReportBodyBytes)

	report, vErr := store.DecodeReport(r.Body, "")
	if vErr != nil {
		attrs := []any{"reason", vErr.Reason}
		if vErr.Field != "" {
			attrs = append(attrs, "field", vErr.Field)
		}
		if vErr.EdgeID != "" {
			attrs = append(attrs, "edge_id", vErr.EdgeID)
		}
		s.logger.Warn("report rejected", attrs...)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": vErr.Msg})
		return
	}

	if err := s.store.UpdateReport(report); err != nil {
		if errors.Is(err, store.ErrUnknownEdge) {
			s.logger.Warn("report rejected", "reason", "unknown edge_id", "edge_id", report.EdgeID)
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown edge_id"})
			return
		}
		s.logger.Error("failed to store report", "edge_id", report.EdgeID, "error", err.Error())
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal error"})
		return
	}

	s.logger.Debug("report accepted",
		"edge_id", report.EdgeID,
		"queue_len", report.QueueLen,
		"cpu_util", report.CPUUtil,
	)
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "accepted"})
}

func (s *Server) handleState(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.store.Snapshot())
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
