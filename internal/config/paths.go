package config

import (
	"os"
	"path/filepath"
)

const (
	DefaultClaudeProjectsDir = ".claude/projects"
	DefaultCodexSessionsDir  = ".codex/sessions"
	DefaultDataDir           = ".clane"
	DataDirEnv               = "CLANE_DATA_DIR"
)

func HomeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}

func ClaudeRoot() string {
	home := HomeDir()
	if home == "" {
		return ""
	}
	return filepath.Join(home, DefaultClaudeProjectsDir)
}

func CodexRoot() string {
	home := HomeDir()
	if home == "" {
		return ""
	}
	return filepath.Join(home, DefaultCodexSessionsDir)
}

func DataDir() string {
	if override := os.Getenv(DataDirEnv); override != "" {
		return override
	}
	home := HomeDir()
	if home == "" {
		return ""
	}
	return filepath.Join(home, DefaultDataDir)
}

func DBPath() string {
	dataDir := DataDir()
	if dataDir == "" {
		return ""
	}
	return filepath.Join(dataDir, "clane.db")
}
