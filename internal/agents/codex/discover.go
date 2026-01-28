package codex

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"clane/internal/discover"
	"clane/internal/model"
)

const AgentName = "codex"

func DiscoverSessions(root string, now time.Time) ([]model.Session, error) {
	if root == "" {
		return nil, errors.New("codex root path is empty")
	}

	entries, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Session{}, nil
		}
		return nil, err
	}

	var sessions []model.Session
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		sessionID := entry.Name()
		sessionDir := filepath.Join(root, sessionID)
		jsonlPath, info, err := findJSONL(sessionDir)
		if err != nil || jsonlPath == "" || info == nil {
			continue
		}

		previewLine, err := discover.LastNonEmptyLine(jsonlPath)
		if err != nil {
			previewLine = ""
		}
		preview := discover.TruncateWords(previewLine, discover.PreviewWordLimit)

		sessions = append(sessions, model.Session{
			Agent:          AgentName,
			SessionID:      sessionID,
			SessionPath:    jsonlPath,
			Preview200w:    preview,
			FirstSeenAt:    now.Unix(),
			LastActivityAt: info.ModTime().Unix(),
			Fingerprint:    discover.Fingerprint(jsonlPath, info),
		})
	}

	return sessions, nil
}

func findJSONL(dir string) (string, os.FileInfo, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, err
	}

	var fallbackPath string
	var fallbackInfo os.FileInfo

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if filepath.Ext(entry.Name()) != ".jsonl" {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if entry.Name() == "session.jsonl" {
			return path, info, nil
		}
		if fallbackInfo == nil || info.ModTime().After(fallbackInfo.ModTime()) {
			fallbackPath = path
			fallbackInfo = info
		}
	}

	if fallbackInfo != nil {
		return fallbackPath, fallbackInfo, nil
	}

	return "", nil, nil
}
