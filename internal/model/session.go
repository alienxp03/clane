package model

type Session struct {
	ID             string
	Agent          string
	SessionID      string
	SessionPath    string
	DisplayTitle   string
	Preview200w    string
	FirstSeenAt    int64
	LastActivityAt int64
	Fingerprint    string
}

type Metrics struct {
	SessionRef        string
	DurationSec       int64
	Models            []string
	InputTokens       int64
	OutputTokens      int64
	CacheCreateTokens int64
	CacheReadTokens   int64
	LastComputedAt    int64
	Fingerprint       string
}

type WorkloadSummary struct {
	Agent        string
	SessionCount int64
	TotalSeconds int64
}
