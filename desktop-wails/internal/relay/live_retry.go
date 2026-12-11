package relay

import "time"

// Mirrors src/shared/live-retry.ts (relay auto-recovery limits).
const (
	maxAutoRestarts   = 30
	liveRetryBaseMs   = 1 * time.Second
	liveRetryMaxMs    = 15 * time.Second
	healthMissRestart = 3
)

func liveRetryBackoff(attemptIndex int) time.Duration {
	capped := attemptIndex
	if capped < 0 {
		capped = 0
	}
	if capped > 4 {
		capped = 4
	}
	ms := liveRetryBaseMs << capped
	if ms > liveRetryMaxMs {
		ms = liveRetryMaxMs
	}
	return ms
}