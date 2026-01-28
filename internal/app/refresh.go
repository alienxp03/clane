package app

import (
	"context"
	"time"

	"clane/internal/agents/claude"
	"clane/internal/agents/codex"
	"clane/internal/metrics"
	"clane/internal/model"
	"clane/internal/store"
)

func RefreshSessions(ctx context.Context, st *store.Store, claudeRoot, codexRoot string) ([]model.Session, error) {
	now := time.Now()

	claudeSessions, err := claude.DiscoverSessions(claudeRoot, now)
	if err != nil {
		return nil, err
	}
	codexSessions, err := codex.DiscoverSessions(codexRoot, now)
	if err != nil {
		return nil, err
	}

	allSessions := append(claudeSessions, codexSessions...)
	for _, session := range allSessions {
		sessionID, err := st.UpsertSession(ctx, session)
		if err != nil {
			return nil, err
		}
		storedMetrics, ok, err := st.GetMetrics(ctx, sessionID)
		if err != nil {
			return nil, err
		}
		if !ok || storedMetrics.Fingerprint != session.Fingerprint {
			computed, err := metrics.ComputeMetrics(session.SessionPath, session.Fingerprint, now)
			if err != nil {
				return nil, err
			}
			computed.SessionRef = sessionID
			if err := st.UpsertMetrics(ctx, computed); err != nil {
				return nil, err
			}
		}
	}

	return st.ListSessions(ctx)
}
