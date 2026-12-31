package store

import (
	"errors"
	"sync"
	"testing"
)

func TestParseEdgesValid(t *testing.T) {
	raw := "edge1=http://edge1:8001, edge2 = https://edge2:8002,edge3=http://127.0.0.1:8003"
	got, err := ParseEdges(raw)
	if err != nil {
		t.Fatalf("ParseEdges returned unexpected error: %v", err)
	}

	want := map[string]string{
		"edge1": "http://edge1:8001",
		"edge2": "https://edge2:8002",
		"edge3": "http://127.0.0.1:8003",
	}
	if len(got) != len(want) {
		t.Fatalf("got %d edges, want %d: %v", len(got), len(want), got)
	}
	for id, url := range want {
		if got[id] != url {
			t.Fatalf("edge %q url = %q, want %q", id, got[id], url)
		}
	}
}

func TestParseEdgesMalformed(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"empty", ""},
		{"whitespace", "   "},
		{"missing equals", "edge1http://edge1:8001"},
		{"empty id", "=http://edge1:8001"},
		{"empty url", "edge1="},
		{"trailing comma", "edge1=http://edge1:8001,"},
		{"double comma", "edge1=http://edge1:8001,,edge2=http://edge2:8002"},
		{"duplicate id", "edge1=http://edge1:8001,edge1=http://edge1:9001"},
		{"unsupported scheme", "edge1=ftp://edge1:8001"},
		{"missing scheme", "edge1=edge1:8001"},
		{"missing host", "edge1=http://"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseEdges(tc.raw); err == nil {
				t.Fatalf("ParseEdges(%q) expected error, got nil", tc.raw)
			}
		})
	}
}

func TestStoreInitialStateAndUpdate(t *testing.T) {
	s := New(map[string]string{
		"edge1": "http://edge1:8001",
		"edge2": "http://edge2:8002",
	})

	snap := s.Snapshot()
	if snap["edge1"].Report != nil || snap["edge2"].Report != nil {
		t.Fatalf("expected nil reports initially, got %+v", snap)
	}
	if snap["edge1"].Alive || snap["edge2"].Alive {
		t.Fatalf("expected alive=false initially, got %+v", snap)
	}

	if err := s.SetAlive("edge9", true); !errors.Is(err, ErrUnknownEdge) {
		t.Fatalf("expected ErrUnknownEdge for SetAlive, got %v", err)
	}
	if err := s.SetAlive("edge1", true); err != nil {
		t.Fatalf("unexpected SetAlive error: %v", err)
	}
	if !s.Snapshot()["edge1"].Alive {
		t.Fatalf("expected edge1 alive=true after SetAlive")
	}

	err := s.UpdateReport(Report{EdgeID: "edge9", QueueLen: 1, CPUUtil: 0.1, TS: 1})
	if !errors.Is(err, ErrUnknownEdge) {
		t.Fatalf("expected ErrUnknownEdge, got %v", err)
	}

	r := Report{EdgeID: "edge1", QueueLen: 5, CPUUtil: 0.25, TS: 1712345678}
	if err := s.UpdateReport(r); err != nil {
		t.Fatalf("unexpected UpdateReport error: %v", err)
	}

	snap = s.Snapshot()
	if snap["edge1"].Report == nil || *snap["edge1"].Report != r {
		t.Fatalf("edge1 report = %+v, want %+v", snap["edge1"].Report, r)
	}
	if snap["edge2"].Report != nil {
		t.Fatalf("edge2 report should remain nil, got %+v", snap["edge2"].Report)
	}

	// Mutating snapshot copy must not affect stored state.
	snap["edge1"].Report.QueueLen = 999
	if got := s.Snapshot()["edge1"].Report.QueueLen; got != 5 {
		t.Fatalf("snapshot mutation leaked into store: got %d, want 5", got)
	}
}

func TestStoreConcurrentUpdates(t *testing.T) {
	s := New(map[string]string{
		"edge1": "http://edge1:8001",
		"edge2": "http://edge2:8002",
		"edge3": "http://edge3:8003",
		"edge4": "http://edge4:8004",
	})
	ids := []string{"edge1", "edge2", "edge3", "edge4"}

	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(id string, base int) {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				if err := s.SetAlive(id, i%2 == 0); err != nil {
					t.Errorf("SetAlive failed: %v", err)
				}
				if err := s.UpdateReport(Report{
					EdgeID:   id,
					QueueLen: i,
					CPUUtil:  float64(i) / 100.0,
					TS:       int64(base + i),
				}); err != nil {
					t.Errorf("UpdateReport failed: %v", err)
				}
				_ = s.Snapshot()
			}
		}(ids[g%len(ids)], g*1000)
	}
	wg.Wait()

	snap := s.Snapshot()
	for _, id := range ids {
		if snap[id].Report == nil {
			t.Fatalf("expected non-nil report for %s after concurrent writes", id)
		}
	}
}
