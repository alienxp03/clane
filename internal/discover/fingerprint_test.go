package discover

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFingerprintStable(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.jsonl")
	if err := os.WriteFile(path, []byte("alpha\n"), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat file: %v", err)
	}

	fp1 := Fingerprint(path, info)
	fp2 := Fingerprint(path, info)
	if fp1 != fp2 {
		t.Fatalf("expected stable fingerprint, got %q and %q", fp1, fp2)
	}
}

func TestFingerprintChangesWithSize(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "session.jsonl")
	if err := os.WriteFile(path, []byte("alpha\n"), 0644); err != nil {
		t.Fatalf("write file: %v", err)
	}

	info1, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat file: %v", err)
	}
	fp1 := Fingerprint(path, info1)

	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatalf("open file: %v", err)
	}
	if _, err := file.Write([]byte("beta\n")); err != nil {
		file.Close()
		t.Fatalf("append: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	info2, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat file: %v", err)
	}
	fp2 := Fingerprint(path, info2)

	if fp1 == fp2 {
		t.Fatalf("expected fingerprint to change after append")
	}
}
