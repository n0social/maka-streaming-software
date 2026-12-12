package relay

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPostRelayJSONConfig(t *testing.T) {
	const token = "test-relay-token"
	var posted map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != relayConfigPath {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &posted)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)

	ctx := context.Background()
	body := map[string]any{"profile": "720p30", "gpuPreference": "gpu-0"}
	if err := postRelayJSON(ctx, srv.Client(), srv.URL+relayConfigPath, body, token); err != nil {
		t.Fatal(err)
	}
	if posted["gpuPreference"] != "gpu-0" {
		t.Fatalf("%v", posted)
	}
}