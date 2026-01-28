package claude

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDiscoverSessions(t *testing.T) {
	root := t.TempDir()
	projectDir := filepath.Join(root, "project-a")
	sessionsDir := filepath.Join(projectDir, "sessions")
	if err := os.MkdirAll(sessionsDir, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	jsonlPath := filepath.Join(sessionsDir, "session-123.jsonl")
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
	if s.SessionID != "session-123" {
		t.Fatalf("expected session id 'session-123', got %q", s.SessionID)
	}
	if s.SessionPath != jsonlPath {
		t.Fatalf("expected path %q, got %q", jsonlPath, s.SessionPath)
	}
	if s.Preview200w != "hello" {
		t.Fatalf("expected preview 'hello', got %q", s.Preview200w)
	}
}
