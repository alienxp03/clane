package store

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"

	"clane/internal/model"
)

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("db path is empty")
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	store := &Store{db: db}
	if err := store.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS sessions (
	id TEXT PRIMARY KEY,
	agent TEXT NOT NULL,
	session_id TEXT NOT NULL,
	session_path TEXT NOT NULL,
	display_title TEXT,
	preview_200w TEXT,
	first_seen_at INTEGER NOT NULL,
	last_activity_at INTEGER NOT NULL,
	fingerprint TEXT NOT NULL,
	UNIQUE(agent, session_id)
);
CREATE TABLE IF NOT EXISTS metrics (
	session_ref TEXT PRIMARY KEY,
	duration_sec INTEGER,
	models TEXT,
	input_tokens INTEGER,
	output_tokens INTEGER,
	cache_create_tokens INTEGER,
	cache_read_tokens INTEGER,
	last_computed_at INTEGER,
	fingerprint TEXT,
	FOREIGN KEY(session_ref) REFERENCES sessions(id)
);
`)
	return err
}

func (s *Store) UpsertSession(ctx context.Context, session model.Session) (string, error) {
	if s == nil || s.db == nil {
		return "", errors.New("store not initialized")
	}

	var existingID string
	var firstSeen int64
	err := s.db.QueryRowContext(ctx,
		`SELECT id, first_seen_at FROM sessions WHERE agent = ? AND session_id = ?`,
		session.Agent,
		session.SessionID,
	).Scan(&existingID, &firstSeen)
	if err == nil {
		_, err = s.db.ExecContext(ctx,
			`UPDATE sessions SET session_path = ?, display_title = ?, preview_200w = ?, last_activity_at = ?, fingerprint = ? WHERE id = ?`,
			session.SessionPath,
			nullIfEmpty(session.DisplayTitle),
			session.Preview200w,
			session.LastActivityAt,
			session.Fingerprint,
			existingID,
		)
		return existingID, err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", err
	}

	newID, err := newID()
	if err != nil {
		return "", err
	}
	_, err = s.db.ExecContext(ctx,
		`INSERT INTO sessions (id, agent, session_id, session_path, display_title, preview_200w, first_seen_at, last_activity_at, fingerprint)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		newID,
		session.Agent,
		session.SessionID,
		session.SessionPath,
		nullIfEmpty(session.DisplayTitle),
		session.Preview200w,
		session.FirstSeenAt,
		session.LastActivityAt,
		session.Fingerprint,
	)
	return newID, err
}

func (s *Store) ListSessions(ctx context.Context) ([]model.Session, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, agent, session_id, session_path, display_title, preview_200w, first_seen_at, last_activity_at, fingerprint FROM sessions ORDER BY last_activity_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []model.Session
	for rows.Next() {
		var session model.Session
		var displayTitle sql.NullString
		if err := rows.Scan(&session.ID, &session.Agent, &session.SessionID, &session.SessionPath, &displayTitle, &session.Preview200w, &session.FirstSeenAt, &session.LastActivityAt, &session.Fingerprint); err != nil {
			return nil, err
		}
		if displayTitle.Valid {
			session.DisplayTitle = displayTitle.String
		}
		sessions = append(sessions, session)
	}
	return sessions, rows.Err()
}

func (s *Store) UpdateDisplayTitle(ctx context.Context, agent, sessionID, title string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE sessions SET display_title = ? WHERE agent = ? AND session_id = ?`, nullIfEmpty(title), agent, sessionID)
	return err
}

func (s *Store) GetMetrics(ctx context.Context, sessionRef string) (model.Metrics, bool, error) {
	var metrics model.Metrics
	var models sql.NullString
	err := s.db.QueryRowContext(ctx, `SELECT session_ref, duration_sec, models, input_tokens, output_tokens, cache_create_tokens, cache_read_tokens, last_computed_at, fingerprint FROM metrics WHERE session_ref = ?`, sessionRef).
		Scan(&metrics.SessionRef, &metrics.DurationSec, &models, &metrics.InputTokens, &metrics.OutputTokens, &metrics.CacheCreateTokens, &metrics.CacheReadTokens, &metrics.LastComputedAt, &metrics.Fingerprint)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Metrics{}, false, nil
		}
		return model.Metrics{}, false, err
	}
	if models.Valid {
		metrics.Models = splitModels(models.String)
	}
	return metrics, true, nil
}

func (s *Store) UpsertMetrics(ctx context.Context, metrics model.Metrics) error {
	models := strings.Join(metrics.Models, ",")
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO metrics (session_ref, duration_sec, models, input_tokens, output_tokens, cache_create_tokens, cache_read_tokens, last_computed_at, fingerprint)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(session_ref) DO UPDATE SET
		 duration_sec = excluded.duration_sec,
		 models = excluded.models,
		 input_tokens = excluded.input_tokens,
		 output_tokens = excluded.output_tokens,
		 cache_create_tokens = excluded.cache_create_tokens,
		 cache_read_tokens = excluded.cache_read_tokens,
		 last_computed_at = excluded.last_computed_at,
		 fingerprint = excluded.fingerprint`,
		metrics.SessionRef,
		metrics.DurationSec,
		models,
		metrics.InputTokens,
		metrics.OutputTokens,
		metrics.CacheCreateTokens,
		metrics.CacheReadTokens,
		metrics.LastComputedAt,
		metrics.Fingerprint,
	)
	return err
}

func (s *Store) WorkloadSummary(ctx context.Context) ([]model.WorkloadSummary, error) {
	rows, err := s.db.QueryContext(ctx, `
SELECT sessions.agent, COUNT(sessions.id) as session_count, COALESCE(SUM(metrics.duration_sec), 0) as total_seconds
FROM sessions
LEFT JOIN metrics ON metrics.session_ref = sessions.id
GROUP BY sessions.agent
ORDER BY sessions.agent
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var summaries []model.WorkloadSummary
	for rows.Next() {
		var summary model.WorkloadSummary
		if err := rows.Scan(&summary.Agent, &summary.SessionCount, &summary.TotalSeconds); err != nil {
			return nil, err
		}
		summaries = append(summaries, summary)
	}
	return summaries, rows.Err()
}

func nullIfEmpty(value string) sql.NullString {
	if strings.TrimSpace(value) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: value, Valid: true}
}

func splitModels(models string) []string {
	if strings.TrimSpace(models) == "" {
		return nil
	}
	parts := strings.Split(models, ",")
	var cleaned []string
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		cleaned = append(cleaned, part)
	}
	return cleaned
}
