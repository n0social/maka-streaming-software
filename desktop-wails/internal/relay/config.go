package relay

import (
	"regexp"
	"strings"
)

var (
	twitchStreamKeyRE  = regexp.MustCompile(`^live_[a-zA-Z0-9_]+$`)
	youtubeStreamKeyRE = regexp.MustCompile(`(?i)^[a-z0-9-]{16,64}$`)
	rtmpAppKeyRE       = regexp.MustCompile(`(?i)rtmps?://[^/]+/app/([^/?#\s]+)`)
	appPathKeyRE       = regexp.MustCompile(`(?i)/app/([^/?#\s]+)`)
)

func BuildConfigFromSettings(settings map[string]any) map[string]any {
	if settings == nil {
		settings = map[string]any{}
	}
	profile := normalizeEncodeProfileID(stringField(settings, "bitrateProfile"))
	spec := encodeProfileSpecFor(profile)
	body := map[string]any{
		"profile": profile, "bitrateMbps": spec.BitrateMbps, "maxBitrateMbps": spec.MaxBitrateMbps,
		"rateControl": spec.RateControl, "keyframeIntervalSec": spec.KeyframeIntervalSec,
		"bFrames": spec.BFrames, "encoderPreset": spec.EncoderPreset,
		"videoEncoderPreference": normalizeVideoEncoderPreference(stringField(settings, "videoEncoderPreference")),
	}
	if gpu := strings.TrimSpace(stringField(settings, "gpuPreference")); gpu != "" {
		body["gpuPreference"] = gpu
	}
	mergeStreamKeys(body, streamDestinationsMap(settings))
	mergeStreamMeta(body, settings)
	mergeAudioBitrates(body, settings)
	return body
}

func mergeStreamKeys(body map[string]any, dest map[string]any) {
	if dest == nil {
		return
	}
	if twitch := destinationKey(dest, "twitch"); twitch != "" {
		body["twitchKey"] = twitch
	}
	if youtube := destinationKey(dest, "youtube"); youtube != "" {
		body["youtubeKey"] = youtube
	}
	if url, key := destinationCustom(dest); url != "" && key != "" {
		body["customRtmpUrl"], body["customRtmpKey"] = url, key
	}
}

func mergeStreamMeta(body map[string]any, settings map[string]any) {
	if title := sanitizeStreamTitle(stringField(settings, "streamTitle")); title != "" {
		body["streamTitle"] = title
	}
	if category := sanitizeStreamCategory(stringField(settings, "streamCategory")); category != "" {
		body["streamCategory"] = category
	}
	description := strings.TrimSpace(strings.ReplaceAll(stringField(settings, "streamDescription"), "\r\n", "\n"))
	if len(description) > 200 {
		description = description[:200]
	}
	if _, ok := body["youtubeKey"]; ok && description != "" {
		body["streamDescription"] = description
	} else {
		body["streamDescription"] = ""
	}
}

func mergeAudioBitrates(body map[string]any, settings map[string]any) {
	if mic, ok := roundKbps(settings["audioMicBitrateKbps"]); ok {
		body["audioMicBitrateKbps"] = mic
	}
	if desk, ok := roundKbps(settings["audioDesktopBitrateKbps"]); ok {
		body["audioDesktopBitrateKbps"] = desk
	}
}

func streamDestinationsMap(settings map[string]any) map[string]any {
	raw, _ := settings["streamDestinations"].(map[string]any)
	return raw
}

func destinationKey(dest map[string]any, platform string) string {
	block, _ := dest[platform].(map[string]any)
	if block == nil {
		return ""
	}
	enabled, _ := block["enabled"].(bool)
	if !enabled {
		return ""
	}
	key := normalizeStreamKey(stringField(block, "key"))
	switch platform {
	case "twitch":
		if key == "" || !twitchStreamKeyRE.MatchString(key) {
			return ""
		}
	case "youtube":
		if key == "" || !youtubeStreamKeyRE.MatchString(key) {
			return ""
		}
	}
	return key
}

func destinationCustom(dest map[string]any) (string, string) {
	block, _ := dest["custom"].(map[string]any)
	if block == nil {
		return "", ""
	}
	enabled, _ := block["enabled"].(bool)
	if !enabled {
		return "", ""
	}
	return strings.TrimSpace(stringField(block, "url")), normalizeStreamKey(stringField(block, "key"))
}

func normalizeStreamKey(raw string) string {
	key := strings.TrimSpace(raw)
	if m := rtmpAppKeyRE.FindStringSubmatch(key); len(m) > 1 {
		return m[1]
	}
	if m := appPathKeyRE.FindStringSubmatch(key); len(m) > 1 {
		return m[1]
	}
	return key
}

func sanitizeStreamTitle(raw string) string {
	title := strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
	if len(title) > 140 {
		return title[:140]
	}
	return title
}

func sanitizeStreamCategory(raw string) string {
	category := strings.Join(strings.Fields(strings.TrimSpace(raw)), " ")
	if len(category) > 100 {
		return category[:100]
	}
	return category
}

func normalizeVideoEncoderPreference(raw string) string {
	switch raw {
	case "hardware", "software", "system":
		return raw
	default:
		return "system"
	}
}

func stringField(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	s, _ := v.(string)
	return s
}

func roundKbps(v any) (int, bool) {
	switch n := v.(type) {
	case float64:
		if n > 0 && n < 10000 {
			return int(n + 0.5), true
		}
	case int:
		if n > 0 {
			return n, true
		}
	}
	return 0, false
}

func SettingsPartialAffectsRelayConfig(partial map[string]any) bool {
	for k := range partial {
		switch k {
		case "bitrateProfile", "streamTitle", "streamCategory", "streamDescription",
			"audioMicBitrateKbps", "audioDesktopBitrateKbps", "videoEncoderPreference",
			"gpuPreference", "streamDestinations":
			return true
		}
	}
	return false
}
