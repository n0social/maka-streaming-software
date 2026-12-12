package updater

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchLatestMakaLightRelease(t *testing.T) {
	payload := []map[string]any{{
		"tag_name": "makalight-v0.1.5",
		"html_url": "https://github.com/n0social/maka-streaming-software/releases/tag/makalight-v0.1.5",
		"assets": []any{map[string]any{
			"name": InstallerAsset,
			"browser_download_url": "https://github.com/n0social/maka-streaming-software/releases/download/makalight-v0.1.5/MakaLight-amd64-installer.exe",
		}},
	}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()
	gh := &GitHubClient{ReleasesListURL: srv.URL, HTTP: srv.Client(), UserAgent: "test"}
	release, err := gh.FetchLatestMakaLightRelease(context.Background())
	if err != nil || release.TagName != "makalight-v0.1.5" {
		t.Fatalf("%v %+v", err, release)
	}
}
