package relay

import (
	"testing"
	"time"
)

func TestLiveRetryBackoffMatchesElectron(t *testing.T) {
	t.Parallel()
	want := []time.Duration{
		1 * time.Second,
		2 * time.Second,
		4 * time.Second,
		8 * time.Second,
		15 * time.Second,
		15 * time.Second,
	}
	for i, w := range want {
		if got := liveRetryBackoff(i); got != w {
			t.Fatalf("attempt %d: got %v want %v", i, got, w)
		}
	}
}