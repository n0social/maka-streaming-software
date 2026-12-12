package settings

import "testing"

func TestSanitizePartialStreamTitle(t *testing.T) {
	got := SanitizePartial(map[string]any{"streamTitle": "  hello   world  "})
	if got["streamTitle"] != "hello world" {
		t.Fatalf("title=%q", got["streamTitle"])
	}
}
