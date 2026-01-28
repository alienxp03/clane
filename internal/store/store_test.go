package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"clane/internal/model"
)

func TestStoreSessionLifecycle(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	path := filepath.Join(dir, "clane.db")

	st, err := Open(path)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer st.Close()

	session := model.Session{
		Agent:          "codex",
		SessionID:      "session-1",
		SessionPath:    "/tmp/session.jsonl",
		Preview200w:    "preview",
		FirstSeenAt:    time.Now().Unix(),
		LastActivityAt: time.Now().Unix(),
		Fingerprint:    "abc",
	}

	id, err := st.UpsertSession(ctx, session)
	if err != nil {
		t.Fatalf("upsert session: %v", err)
	}
	if id == "" {
		t.Fatalf("expected id")
	}

	sessions, err := st.ListSessions(ctx)
	if err != nil {
		t.Fatalf("list sessions: %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(sessions))
	}

	if err := st.UpdateDisplayTitle(ctx, "codex", "session-1", "Renamed"); err != nil {
		t.Fatalf("update title: %v", err)
	}

	metrics := model.Metrics{
		SessionRef:        id,
		DurationSec:       120,
		Models:            []string{"model-a"},
		InputTokens:       10,
		OutputTokens:      20,
		CacheCreateTokens: 1,
		CacheReadTokens:   2,
		LastComputedAt:    time.Now().Unix(),
		Fingerprint:       "abc",
	}
	if err := st.UpsertMetrics(ctx, metrics); err != nil {
		t.Fatalf("upsert metrics: %v", err)
	}
	stored, ok, err := st.GetMetrics(ctx, id)
	if err != nil {
		t.Fatalf("get metrics: %v", err)
	}
	if !ok {
		t.Fatalf("expected metrics")
	}
	if stored.InputTokens != 10 || stored.OutputTokens != 20 {
		t.Fatalf("unexpected metrics counts")
	}

	summary, err := st.WorkloadSummary(ctx)
	if err != nil {
		t.Fatalf("workload summary: %v", err)
	}
	if len(summary) != 1 {
		t.Fatalf("expected 1 summary, got %d", len(summary))
	}
	if summary[0].Agent != "codex" {
		t.Fatalf("expected codex summary")
	}
}
