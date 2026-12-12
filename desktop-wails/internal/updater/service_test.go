package updater

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestServiceCheckAndDownload(t *testing.T) {
	installerURL := "https://github.com/n0social/maka-streaming-software/releases/download/makalight-v9.9.9/MakaLight-amd64-installer.exe"
	mux := http.NewServeMux()
	mux.HandleFunc("/releases", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode([]map[string]any{{
			"tag_name": "makalight-v9.9.9",
			"html_url": "https://github.com/n0social/maka-streaming-software/releases/tag/makalight-v9.9.9",
			"assets": []any{map[string]any{"name": InstallerAsset, "browser_download_url": installerURL}},
		}})
	})
	mux.HandleFunc("/installer", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "4")
		_, _ = w.Write([]byte("fake"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	svc := NewService(Options{
		GitHub: &GitHubClient{ReleasesListURL: srv.URL + "/releases", HTTP: srv.Client()},
		CurrentVer: func() string { return "0.1.0" },
		IsPackaged: func() bool { return true },
	})
	svc.SetHTTPClient(&http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.String() == installerURL {
			req2 := req.Clone(req.Context())
			u, _ := url.Parse(srv.URL + "/installer")
			req2.URL = u
			return http.DefaultTransport.RoundTrip(req2)
		}
		return http.DefaultTransport.RoundTrip(req)
	})})
	if st := svc.Check(context.Background()); st.State != "available" {
		t.Fatalf("%+v", st)
	}
	if st := svc.Download(context.Background()); st.State != "downloaded" {
		t.Fatalf("%+v", st)
	}
}
