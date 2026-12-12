package addonsettings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	discordWebhookRE = regexp.MustCompile(`(?i)^https://(?:discord\.com|discordapp\.com)/api/webhooks/\d+/[\w-]+$`)
	customRtmpURLRE  = regexp.MustCompile(`(?i)^rtmps?://[a-zA-Z0-9.-]+(?::\d+)?(?:/[\w./-]*)?$`)
	turnURLRE        = regexp.MustCompile(`(?i)^turns?:[^\s]+$`)
	addonIDRE        = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{2,127}$`)
)

// Settings mirrors src/main/addon-settings.ts AddonSettings.
type Settings struct {
	DiscordWebhookURL string `json:"discordWebhookUrl,omitempty"`
	CustomRtmpURL     string `json:"customRtmpUrl,omitempty"`
	CustomRtmpKey     string `json:"customRtmpKey,omitempty"`
	TurnURL           string `json:"turnUrl,omitempty"`
	TurnUsername      string `json:"turnUsername,omitempty"`
	TurnCredential    string `json:"turnCredential,omitempty"`
	BackupRtmpURL     string `json:"backupRtmpUrl,omitempty"`
	BackupRtmpKey     string `json:"backupRtmpKey,omitempty"`
}

func validAddonID(id string) bool {
	return addonIDRE.MatchString(id)
}

func addonFolderName(id string) string {
	var b strings.Builder
	for _, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return b.String()
}

func configDir() (string, error) {
	if dir := os.Getenv("MAKA_CONFIG_DIR"); dir != "" {
		return dir, nil
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, "Maka"), nil
}

func settingsPath(addonID string) (string, error) {
	root, err := configDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(root, "addons", addonFolderName(addonID))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

func Coerce(partial map[string]any) Settings {
	out := Settings{}
	if partial == nil {
		return out
	}
	if v, ok := partial["discordWebhookUrl"].(string); ok {
		url := strings.TrimSpace(v)
		if len(url) <= 512 && discordWebhookRE.MatchString(url) {
			out.DiscordWebhookURL = url
		}
	}
	if v, ok := partial["customRtmpUrl"].(string); ok {
		url := strings.TrimSpace(v)
		if len(url) <= 512 && customRtmpURLRE.MatchString(url) {
			out.CustomRtmpURL = url
		}
	}
	if v, ok := partial["customRtmpKey"].(string); ok {
		key := strings.TrimSpace(v)
		if len(key) >= 8 && len(key) <= 256 {
			out.CustomRtmpKey = key
		}
	}
	if v, ok := partial["turnUrl"].(string); ok {
		url := strings.TrimSpace(v)
		if len(url) <= 512 && turnURLRE.MatchString(url) {
			out.TurnURL = url
		}
	}
	if v, ok := partial["turnUsername"].(string); ok {
		u := strings.TrimSpace(v)
		if u != "" && len(u) <= 256 {
			out.TurnUsername = u
		}
	}
	if v, ok := partial["turnCredential"].(string); ok {
		c := strings.TrimSpace(v)
		if c != "" && len(c) <= 256 {
			out.TurnCredential = c
		}
	}
	if v, ok := partial["backupRtmpUrl"].(string); ok {
		url := strings.TrimSpace(v)
		if len(url) <= 512 && customRtmpURLRE.MatchString(url) {
			out.BackupRtmpURL = url
		}
	}
	if v, ok := partial["backupRtmpKey"].(string); ok {
		key := strings.TrimSpace(v)
		if len(key) >= 8 && len(key) <= 256 {
			out.BackupRtmpKey = key
		}
	}
	return out
}

func merge(prev, next Settings) Settings {
	out := prev
	if next.DiscordWebhookURL != "" {
		out.DiscordWebhookURL = next.DiscordWebhookURL
	}
	if next.CustomRtmpURL != "" {
		out.CustomRtmpURL = next.CustomRtmpURL
	}
	if next.CustomRtmpKey != "" {
		out.CustomRtmpKey = next.CustomRtmpKey
	}
	if next.TurnURL != "" {
		out.TurnURL = next.TurnURL
	}
	if next.TurnUsername != "" {
		out.TurnUsername = next.TurnUsername
	}
	if next.TurnCredential != "" {
		out.TurnCredential = next.TurnCredential
	}
	if next.BackupRtmpURL != "" {
		out.BackupRtmpURL = next.BackupRtmpURL
	}
	if next.BackupRtmpKey != "" {
		out.BackupRtmpKey = next.BackupRtmpKey
	}
	return out
}

func applyClears(merged Settings, partial map[string]any) Settings {
	clearable := []string{"customRtmpUrl", "customRtmpKey", "backupRtmpUrl", "backupRtmpKey"}
	for _, key := range clearable {
		raw, ok := partial[key]
		if !ok {
			continue
		}
		s, isStr := raw.(string)
		if !isStr || strings.TrimSpace(s) != "" {
			continue
		}
		switch key {
		case "customRtmpUrl":
			merged.CustomRtmpURL = ""
		case "customRtmpKey":
			merged.CustomRtmpKey = ""
		case "backupRtmpUrl":
			merged.BackupRtmpURL = ""
		case "backupRtmpKey":
			merged.BackupRtmpKey = ""
		}
	}
	return merged
}

// Load reads persisted addon settings (Electron path: userData/addons/<id>/settings.json).
func Load(addonID string) (Settings, error) {
	if !validAddonID(addonID) {
		return Settings{}, nil
	}
	path, err := settingsPath(addonID)
	if err != nil {
		return Settings{}, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Settings{}, nil
		}
		return Settings{}, err
	}
	var loaded map[string]any
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return Settings{}, nil
	}
	coerced := Coerce(loaded)
	return coerced, nil
}

// Save merges partial settings onto disk and returns the merged record.
func Save(addonID string, partial map[string]any) (Settings, error) {
	if !validAddonID(addonID) {
		return Settings{}, nil
	}
	prev, err := Load(addonID)
	if err != nil {
		return Settings{}, err
	}
	coerced := Coerce(partial)
	merged := merge(prev, coerced)
	merged = applyClears(merged, partial)
	path, err := settingsPath(addonID)
	if err != nil {
		return Settings{}, err
	}
	raw, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return Settings{}, err
	}
	if err := os.WriteFile(path, append(raw, '\n'), 0o600); err != nil {
		return Settings{}, err
	}
	return merged, nil
}

// SnapshotForUI matches addon-host getAddonSettings (keys masked).
func SnapshotForUI(s Settings) map[string]any {
	out := map[string]any{}
	if s.DiscordWebhookURL != "" {
		out["discordWebhookUrl"] = "••••••••"
	}
	if s.CustomRtmpURL != "" {
		out["customRtmpUrl"] = s.CustomRtmpURL
	}
	if s.CustomRtmpKey != "" {
		out["customRtmpKeyConfigured"] = true
	}
	if s.TurnURL != "" {
		out["turnUrl"] = s.TurnURL
	}
	if s.TurnUsername != "" {
		out["turnUsername"] = s.TurnUsername
	}
	if s.TurnCredential != "" {
		out["turnCredentialConfigured"] = true
	}
	if s.BackupRtmpURL != "" {
		out["backupRtmpUrl"] = s.BackupRtmpURL
	}
	if s.BackupRtmpKey != "" {
		out["backupRtmpKey"] = s.BackupRtmpKey
		out["backupRtmpKeyConfigured"] = true
	} else if s.BackupRtmpURL != "" {
		out["backupRtmpKeyConfigured"] = false
	}
	return out
}