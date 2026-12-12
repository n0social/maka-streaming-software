package addonsettings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCustomRtmpRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MAKA_CONFIG_DIR", dir)
	const id = "com.maka.custom-rtmp"

	_, err := Save(id, map[string]any{
		"customRtmpUrl": "rtmps://live.example.com/app",
		"customRtmpKey": "secret-key-123456",
		"backupRtmpUrl": "rtmps://backup.example.com/app",
		"backupRtmpKey": "backup-key-123456",
	})
	if err != nil {
		t.Fatal(err)
	}

	snap := SnapshotForUI(mustLoad(t, id))
	if snap["customRtmpUrl"] != "rtmps://live.example.com/app" {
		t.Fatalf("customRtmpUrl = %#v", snap["customRtmpUrl"])
	}
	if snap["customRtmpKeyConfigured"] != true {
		t.Fatalf("customRtmpKeyConfigured = %#v", snap["customRtmpKeyConfigured"])
	}
	if snap["backupRtmpKey"] != "backup-key-123456" {
		t.Fatalf("backupRtmpKey = %#v", snap["backupRtmpKey"])
	}

	_, err = Save(id, map[string]any{"backupRtmpKey": ""})
	if err != nil {
		t.Fatal(err)
	}
	loaded := mustLoad(t, id)
	if loaded.BackupRtmpKey != "" {
		t.Fatalf("expected cleared backup key, got %q", loaded.BackupRtmpKey)
	}

	path := filepath.Join(dir, "addons", addonFolderName(id), "settings.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("settings file: %v", err)
	}
}

func mustLoad(t *testing.T, id string) Settings {
	t.Helper()
	s, err := Load(id)
	if err != nil {
		t.Fatal(err)
	}
	return s
}