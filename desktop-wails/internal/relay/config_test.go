package relay

import "testing"

func TestBuildConfigFromSettings_encodeAndGpu(t *testing.T) {
	body := BuildConfigFromSettings(map[string]any{
		"bitrateProfile": "1080p60", "videoEncoderPreference": "hardware", "gpuPreference": "gpu-1",
	})
	if body["profile"] != "1080p60" || body["gpuPreference"] != "gpu-1" {
		t.Fatalf("%v", body)
	}
}

func TestSettingsPartialAffectsRelayConfig(t *testing.T) {
	if !SettingsPartialAffectsRelayConfig(map[string]any{"gpuPreference": "x"}) {
		t.Fatal()
	}
}
