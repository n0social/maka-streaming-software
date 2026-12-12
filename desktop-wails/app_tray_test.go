package main

import (
	"testing"

	"github.com/n0social/maka-streaming-software/desktop-wails/internal/settings"
)

func TestMaybeMinimizeToTrayWithoutTrayReady(t *testing.T) {
	store, err := settings.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	a := &App{settings: store}
	if a.maybeMinimizeToTrayOnClose() {
		t.Fatal("expected false when tray is not ready")
	}
}

func TestMinimizeToTrayWhileLiveEnabledDefault(t *testing.T) {
	store, err := settings.NewStore()
	if err != nil {
		t.Fatal(err)
	}
	a := &App{settings: store}
	if !a.minimizeToTrayWhileLiveEnabled() {
		t.Fatal("expected minimizeToTrayWhileLive default true")
	}
}