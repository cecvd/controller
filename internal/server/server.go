package server

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/fingernailz/controller/internal/store"
)

const maxReportBodyBytes = 1 << 20

type reportPayload struct {
	EdgeID   *string  `json:"edge_id"`
	QueueLen *int     `json:"queue_len"`
	CPUUtil  *float64 `json:"cpu_util"`
	TS       *int64   `json:"ts"`
}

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

	var p reportPayload
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&p); err != nil {
		s.logger.Warn("report rejected", "reason", "invalid JSON")
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		s.logger.Warn("report rejected", "reason", "invalid JSON")
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	edgeID := ""
	if p.EdgeID != nil {
		edgeID = strings.TrimSpace(*p.EdgeID)
	}
	if edgeID == "" {
		s.logger.Warn("report rejected", "reason", "missing field", "field", "edge_id")
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing field: edge_id"})
		return
	}
	if p.QueueLen == nil {
		s.logger.Warn("report rejected", "reason", "missing field", "field", "queue_len", "edge_id", edgeID)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing field: queue_len"})
		return
	}
	if p.CPUUtil == nil {
		s.logger.Warn("report rejected", "reason", "missing field", "field", "cpu_util", "edge_id", edgeID)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing field: cpu_util"})
		return
	}
	if p.TS == nil {
		s.logger.Warn("report rejected", "reason", "missing field", "field", "ts", "edge_id", edgeID)
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing field: ts"})
		return
	}

	report := store.Report{
		EdgeID:   edgeID,
		QueueLen: *p.QueueLen,
		CPUUtil:  *p.CPUUtil,
		TS:       *p.TS,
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
