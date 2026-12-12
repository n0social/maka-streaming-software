package main

import "testing"

func TestStubVcamCapabilityShape(t *testing.T) {
	var a App
	cap := a.GetVcamCapability()
	if cap["canOutputToDevice"] != false {
		t.Fatalf("expected canOutputToDevice false, got %#v", cap["canOutputToDevice"])
	}
	if _, ok := cap["limitationMessage"].(string); !ok {
		t.Fatalf("expected limitationMessage string, got %#v", cap["limitationMessage"])
	}
}

func TestStubUpdateStatusShape(t *testing.T) {
	var a App
	st := a.GetUpdateStatus()
	if st["state"] != "idle" {
		t.Fatalf("expected state idle, got %#v", st["state"])
	}
}

func TestStudioPortFlagsMatchStubs(t *testing.T) {
	var a App
	flags := a.GetStudioPortFlags()
	for _, key := range []string{"virtualCamera", "phonePair"} {
		if flags[key] != false {
			t.Fatalf("%s expected false while stubbed, got %#v", key, flags[key])
		}
	}
	if flags["minimizeToTrayWhileLive"] != true {
		t.Fatalf("minimizeToTrayWhileLive expected true when tray is ported, got %#v", flags["minimizeToTrayWhileLive"])
	}
	if flags["autoUpdate"] != true {
		t.Fatalf("autoUpdate expected true when updater is ported, got %#v", flags["autoUpdate"])
	}
}
