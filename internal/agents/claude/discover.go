package claude

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"clane/internal/discover"
	"clane/internal/model"
)

const AgentName = "claude"

func DiscoverSessions(root string, now time.Time) ([]model.Session, error) {
	if root == "" {
		return nil, errors.New("claude root path is empty")
	}

	projects, err := os.ReadDir(root)
	if err != nil {
		if os.IsNotExist(err) {
			return []model.Session{}, nil
		}
		return nil, err
	}

	var sessions []model.Session
	for _, project := range projects {
		if !project.IsDir() {
			continue
		}
		projectDir := filepath.Join(root, project.Name())
		sessionsDir := filepath.Join(projectDir, "sessions")
		entries, err := os.ReadDir(sessionsDir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			if filepath.Ext(entry.Name()) != ".jsonl" {
				continue
			}
			path := filepath.Join(sessionsDir, entry.Name())
			info, err := entry.Info()
			if err != nil {
				continue
			}
			sessionID := trimExt(entry.Name())
			previewLine, err := discover.LastNonEmptyLine(path)
			if err != nil {
				previewLine = ""
			}
			preview := discover.TruncateWords(previewLine, discover.PreviewWordLimit)

			sessions = append(sessions, model.Session{
				Agent:          AgentName,
				SessionID:      sessionID,
				SessionPath:    path,
				Preview200w:    preview,
				FirstSeenAt:    now.Unix(),
				LastActivityAt: info.ModTime().Unix(),
				Fingerprint:    discover.Fingerprint(path, info),
			})
		}
	}

	return sessions, nil
}

func trimExt(name string) string {
	ext := filepath.Ext(name)
	return name[:len(name)-len(ext)]
}
