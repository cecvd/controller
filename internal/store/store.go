package store

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
)

// ErrUnknownEdge is returned when a report references an edge_id not in the static edge list.
var ErrUnknownEdge = errors.New("unknown edge_id")

// Report holds the latest telemetry payload reported by an edge node.
type Report struct {
	EdgeID   string  `json:"edge_id"`
	QueueLen int     `json:"queue_len"`
	CPUUtil  float64 `json:"cpu_util"`
	TS       int64   `json:"ts"`
}

// EdgeState represents a configured edge node and its latest report (nil until first report).
type EdgeState struct {
	URL    string  `json:"url"`
	Report *Report `json:"report"`
}

// Store holds the static edge inventory and latest report per edge, guarded by a mutex.
type Store struct {
	mu    sync.RWMutex
	edges map[string]EdgeState
}

// ParseEdges parses a comma-separated EDGES string of the form "edge1=http://edge1:8001,...". env variables
func ParseEdges(raw string) (map[string]string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("EDGES environment variable is required")
	}

	result := make(map[string]string)
	for _, entry := range strings.Split(trimmed, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			return nil, fmt.Errorf("malformed EDGES value %q: empty entry", raw)
		}

		id, rawURL, ok := strings.Cut(entry, "=")
		if !ok {
			return nil, fmt.Errorf("malformed EDGES entry %q: expected id=url", entry)
		}

		id = strings.TrimSpace(id)
		rawURL = strings.TrimSpace(rawURL)
		if id == "" {
			return nil, fmt.Errorf("malformed EDGES entry %q: empty edge id", entry)
		}
		if rawURL == "" {
			return nil, fmt.Errorf("malformed EDGES entry %q: empty url", entry)
		}
		if _, exists := result[id]; exists {
			return nil, fmt.Errorf("duplicate edge id %q in EDGES", id)
		}

		parsed, err := url.Parse(rawURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return nil, fmt.Errorf("invalid url %q for edge %q: must be an http or https URL with host", rawURL, id)
		}

		result[id] = rawURL
	}

	return result, nil
}

// New constructs a Store initialized with the given edge ID -> URL map and no reports yet.
func New(edges map[string]string) *Store {
	entries := make(map[string]EdgeState, len(edges))
	for id, edgeURL := range edges {
		entries[id] = EdgeState{URL: edgeURL, Report: nil}
	}
	return &Store{edges: entries}
}

// UpdateReport stores the latest report for a known edge, returning ErrUnknownEdge otherwise.
func (s *Store) UpdateReport(r Report) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.edges[r.EdgeID]
	if !ok {
		return ErrUnknownEdge
	}

	copied := r
	entry.Report = &copied
	s.edges[r.EdgeID] = entry
	return nil
}

// Snapshot returns a copy of the current edge states keyed by edge ID.
func (s *Store) Snapshot() map[string]EdgeState {
	s.mu.RLock()
	defer s.mu.RUnlock()

	snap := make(map[string]EdgeState, len(s.edges))
	for id, entry := range s.edges {
		var reportCopy *Report
		if entry.Report != nil {
			r := *entry.Report
			reportCopy = &r
		}
		snap[id] = EdgeState{
			URL:    entry.URL,
			Report: reportCopy,
		}
	}
	return snap
}

// EdgeURLs returns a copy of the configured edge ID to URL mapping.
func (s *Store) EdgeURLs() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	urls := make(map[string]string, len(s.edges))
	for id, entry := range s.edges {
		urls[id] = entry.URL
	}
	return urls
}
