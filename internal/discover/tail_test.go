package discover

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLastNonEmptyLine(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.jsonl")
	content := "first\n\nsecond\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	line, err := LastNonEmptyLine(path)
	if err != nil {
		t.Fatalf("LastNonEmptyLine: %v", err)
	}
	if line != "second" {
		t.Fatalf("expected last line 'second', got %q", line)
	}
}

func TestLastNonEmptyLineSkipsTrailingBlanks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.jsonl")
	content := "alpha\n\n\n"
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	line, err := LastNonEmptyLine(path)
	if err != nil {
		t.Fatalf("LastNonEmptyLine: %v", err)
	}
	if line != "alpha" {
		t.Fatalf("expected last line 'alpha', got %q", line)
	}
}

func TestLastNonEmptyLineEmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.jsonl")
	if err := os.WriteFile(path, []byte(""), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	line, err := LastNonEmptyLine(path)
	if err != nil {
		t.Fatalf("LastNonEmptyLine: %v", err)
	}
	if line != "" {
		t.Fatalf("expected empty line, got %q", line)
	}
}

func TestLastNonEmptyLineLargeFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.jsonl")

	var builder strings.Builder
	builder.Grow(TailReadBytes + 1024)
	for i := 0; i < 4000; i++ {
		builder.WriteString("line-")
		builder.WriteString(strings.Repeat("x", 20))
		builder.WriteString("\n")
	}
	builder.WriteString("final")
	content := builder.String()
	if len(content) <= TailReadBytes {
		t.Fatalf("expected content to exceed tail size")
	}

	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	line, err := LastNonEmptyLine(path)
	if err != nil {
		t.Fatalf("LastNonEmptyLine: %v", err)
	}
	if line != "final" {
		t.Fatalf("expected last line 'final', got %q", line)
	}
}

func TestLastNonEmptyLineCarriageReturn(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.jsonl")
	content := bytes.Join([][]byte{[]byte("alpha"), []byte("beta")}, []byte("\r\n"))
	if err := os.WriteFile(path, content, 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	line, err := LastNonEmptyLine(path)
	if err != nil {
		t.Fatalf("LastNonEmptyLine: %v", err)
	}
	if line != "beta" {
		t.Fatalf("expected last line 'beta', got %q", line)
	}
}
