package main

import "testing"

func TestGetSetAddonSettingsCustomRtmp(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MAKA_CONFIG_DIR", dir)
	var a App

	snap := a.GetAddonSettings("com.maka.custom-rtmp")
	if len(snap) != 0 {
		t.Fatalf("expected empty snapshot, got %#v", snap)
	}

	res := a.SetAddonSettings("com.maka.custom-rtmp", map[string]any{
		"customRtmpUrl": "rtmps://ingest.example.com/live",
		"customRtmpKey": "stream-key-abcdefgh",
	})
	if res["ok"] != true {
		t.Fatalf("set: %#v", res)
	}

	snap = a.GetAddonSettings("com.maka.custom-rtmp")
	if snap["customRtmpUrl"] != "rtmps://ingest.example.com/live" {
		t.Fatalf("customRtmpUrl = %#v", snap["customRtmpUrl"])
	}
	if snap["customRtmpKeyConfigured"] != true {
		t.Fatalf("customRtmpKeyConfigured = %#v", snap["customRtmpKeyConfigured"])
	}
}