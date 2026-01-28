package metrics

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestComputeMetrics(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.jsonl")
	lines := []string{
		`{"timestamp":"2026-01-01T00:00:00Z","message":{"usage":{"input_tokens":5,"output_tokens":7,"cache_creation_input_tokens":1,"cache_read_input_tokens":2},"model":"claude-sonnet"}}`,
		`{"created_at":"2026-01-01T00:10:00Z","usage":{"prompt_tokens":3,"completion_tokens":4},"model":"gpt-test"}`,
	}
	if err := os.WriteFile(path, []byte(lines[0]+"\n"+lines[1]+"\n"), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	metrics, err := ComputeMetrics(path, "fp", time.Unix(1700000000, 0))
	if err != nil {
		t.Fatalf("ComputeMetrics: %v", err)
	}
	if metrics.DurationSec != 600 {
		t.Fatalf("expected duration 600, got %d", metrics.DurationSec)
	}
	if metrics.InputTokens != 8 || metrics.OutputTokens != 11 {
		t.Fatalf("unexpected token totals: input %d output %d", metrics.InputTokens, metrics.OutputTokens)
	}
	if metrics.CacheCreateTokens != 1 || metrics.CacheReadTokens != 2 {
		t.Fatalf("unexpected cache tokens")
	}
	if len(metrics.Models) != 2 {
		t.Fatalf("expected 2 models, got %d", len(metrics.Models))
	}
}

func TestComputeMetricsUsesModTime(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.jsonl")
	if err := os.WriteFile(path, []byte("{}\n"), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}

	metrics, err := ComputeMetrics(path, "fp", time.Unix(1700000000, 0))
	if err != nil {
		t.Fatalf("ComputeMetrics: %v", err)
	}
	if metrics.DurationSec != 0 {
		t.Fatalf("expected duration 0, got %d", metrics.DurationSec)
	}
	if metrics.LastComputedAt == 0 {
		t.Fatalf("expected last computed")
	}
	if metrics.Fingerprint != "fp" {
		t.Fatalf("expected fingerprint")
	}
	if info.ModTime().IsZero() {
		t.Fatalf("expected mod time")
	}
}
