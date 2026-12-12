package settings

import "strings"

func SanitizePartial(partial map[string]any) map[string]any {
	out := make(map[string]any, len(partial))
	for k, v := range partial {
		out[k] = v
	}
	if raw, ok := out["streamTitle"].(string); ok {
		out["streamTitle"] = normalizeSpaces(raw, 140)
	}
	if raw, ok := out["streamCategory"].(string); ok {
		out["streamCategory"] = normalizeSpaces(raw, 100)
	}
	if raw, ok := out["streamDescription"].(string); ok {
		desc := strings.ReplaceAll(raw, "\r\n", "\n")
		if len(desc) > 200 {
			desc = desc[:200]
		}
		out["streamDescription"] = desc
	}
	if raw, ok := out["streamChannel"].(string); ok {
		ch := strings.TrimSpace(strings.TrimPrefix(raw, "@"))
		ch = strings.ReplaceAll(ch, " ", "")
		if len(ch) > 64 {
			ch = ch[:64]
		}
		out["streamChannel"] = ch
	}
	if raw, ok := out["streamTwitchChatLink"].(string); ok {
		out["streamTwitchChatLink"] = clipTrim(raw, 120)
	}
	if raw, ok := out["streamYoutubeChatLink"].(string); ok {
		out["streamYoutubeChatLink"] = clipTrim(raw, 512)
	}
	return out
}

func normalizeSpaces(raw string, max int) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	out := strings.Join(strings.Fields(trimmed), " ")
	if len(out) > max {
		return out[:max]
	}
	return out
}

func clipTrim(raw string, max int) string {
	trimmed := strings.TrimSpace(raw)
	if len(trimmed) > max {
		return trimmed[:max]
	}
	return trimmed
}
