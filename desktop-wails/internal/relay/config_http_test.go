package relay

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPostJSONAuthConfig(t *testing.T) {
	const token = "test-relay-token"
	var posted map[string]any

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case HealthPath:
			_ = json.NewEncoder(w).Encode(map[string]any{"relayToken": token, "version": "0.1.1"})
		case ConfigPath:
			if r.Header.Get("Authorization") != "Bearer "+token {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			raw, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(raw, &posted)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	m := &Manager{client: srv.Client()}
	ctx := context.Background()

	health, err := fetchJSON(ctx, m.client, srv.URL+HealthPath)
	if err != nil {
		t.Fatal(err)
	}
	hmap, _ := health.(map[string]any)
	tok, _ := hmap["relayToken"].(string)

	body := map[string]any{"profile": "720p30", "gpuPreference": "gpu-0"}
	if err := postJSONAuth(ctx, m.client, srv.URL+ConfigPath, body, tok); err != nil {
		t.Fatal(err)
	}
	if posted["profile"] != "720p30" {
		t.Fatalf("posted profile %v", posted["profile"])
	}
}
