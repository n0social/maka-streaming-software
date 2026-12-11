package main

import (
	"sync"
	"testing"
	"time"
)

func TestAckPrepareQuitSignalsWaiter(t *testing.T) {
	a := &App{}
	ch := make(chan struct{}, 1)
	a.prepareQuitMu.Lock()
	a.prepareQuitAck = ch
	a.prepareQuitMu.Unlock()

	a.AckPrepareQuit()

	select {
	case <-ch:
	default:
		t.Fatal("expected AckPrepareQuit to signal prepareQuitAck")
	}
}

func TestPrepareQuitHandshakeOnce(t *testing.T) {
	a := &App{}
	go func() {
		deadline := time.Now().Add(500 * time.Millisecond)
		for time.Now().Before(deadline) {
			a.prepareQuitMu.Lock()
			ch := a.prepareQuitAck
			a.prepareQuitMu.Unlock()
			if ch != nil {
				a.AckPrepareQuit()
				return
			}
			time.Sleep(2 * time.Millisecond)
		}
	}()

	var wg sync.WaitGroup
	wg.Add(2)
	start := time.Now()
	for i := 0; i < 2; i++ {
		go func() {
			defer wg.Done()
			a.prepareQuitHandshake()
		}()
	}
	wg.Wait()

	if elapsed := time.Since(start); elapsed >= prepareQuitTimeout {
		t.Fatalf("expected handshake to finish before timeout, took %v", elapsed)
	}
}