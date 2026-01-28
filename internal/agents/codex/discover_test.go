package codex

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiscoverSessions(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "session-1"), 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	jsonlPath := filepath.Join(root, "session-1", "session.jsonl")
	if err := os.WriteFile(jsonlPath, []byte("hello\n"), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}

	now := time.Unix(1700000000, 0)
	sessions, err := DiscoverSessions(root, now)
	if err != nil {
		t.Fatalf("DiscoverSessions: %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}
	s := sessions[0]
	if s.Agent != AgentName {
		t.Fatalf("expected agent %q, got %q", AgentName, s.Agent)
	}
	if s.SessionID != "session-1" {
		t.Fatalf("expected session id, got %q", s.SessionID)
	}
	if s.SessionPath != jsonlPath {
		t.Fatalf("expected path %q, got %q", jsonlPath, s.SessionPath)
	}
	if s.Preview200w != "hello" {
		t.Fatalf("expected preview 'hello', got %q", s.Preview200w)
	}
}

func TestFindJSONLFallback(t *testing.T) {
	root := t.TempDir()
	sessionDir := filepath.Join(root, "session-2")
	if err := os.Mkdir(sessionDir, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	first := filepath.Join(sessionDir, "a.jsonl")
	second := filepath.Join(sessionDir, "b.jsonl")
	if err := os.WriteFile(first, []byte("first"), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if err := os.WriteFile(second, []byte("second"), 0644); err != nil {
		t.Fatalf("write: %v", err)
	}
	info1, _ := os.Stat(first)
	info2, _ := os.Stat(second)
	// Ensure one is newer
	if info1 != nil && info2 != nil {
		if info1.ModTime() == info2.ModTime() {
			if err := os.Chtimes(second, time.Now().Add(2*time.Second), time.Now().Add(2*time.Second)); err != nil {
				t.Fatalf("chtimes: %v", err)
			}
		}
	}

	path, _, err := findJSONL(sessionDir)
	if err != nil {
		t.Fatalf("findJSONL: %v", err)
	}
	if path == "" {
		t.Fatalf("expected fallback path")
	}
}
