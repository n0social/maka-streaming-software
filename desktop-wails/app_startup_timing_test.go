package main

import (
	"testing"
	"time"
)

func TestStartupTimingConstants(t *testing.T) {
	if relayAutoStartSubscribeDelay >= 500*time.Millisecond {
		t.Fatalf("subscribe delay too long: %v", relayAutoStartSubscribeDelay)
	}
	if updateCheckStartupDelay > 6*time.Second {
		t.Fatalf("update delay should stay short for cold start: %v", updateCheckStartupDelay)
	}
	if updateCheckStartupDelay < 2*time.Second {
		t.Fatalf("update delay too aggressive: %v", updateCheckStartupDelay)
	}
}