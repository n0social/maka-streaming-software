package updater

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Status struct {
	State    string
	Version  string
	Progress float64
	Message  string
}

func (s Status) ToMap() map[string]any {
	out := map[string]any{"state": s.State}
	if s.Version != "" {
		out["version"] = s.Version
	}
	if s.State == "downloading" {
		out["progress"] = s.Progress
	}
	if s.Message != "" {
		out["message"] = s.Message
	}
	return out
}

type EmitFunc func(Status)

type Service struct {
	mu sync.Mutex

	github     *GitHubClient
	currentVer func() string
	isPackaged func() bool
	emit       EmitFunc
	http       *http.Client

	last      Status
	pending   *Release
	localPath string
}

type Options struct {
	GitHub     *GitHubClient
	CurrentVer func() string
	IsPackaged func() bool
	Emit       EmitFunc
}

func (s *Service) SetEmit(f EmitFunc) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if f == nil {
		f = func(Status) {}
	}
	s.emit = f
}

func (s *Service) SetHTTPClient(c *http.Client) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.http = c
}

func NewService(opt Options) *Service {
	gh := opt.GitHub
	if gh == nil {
		gh = &GitHubClient{UserAgent: "MakaLight-updater"}
	}
	packaged := opt.IsPackaged
	if packaged == nil {
		packaged = IsPackaged
	}
	cur := opt.CurrentVer
	if cur == nil {
		cur = func() string { return "0.0.0" }
	}
	emit := opt.Emit
	if emit == nil {
		emit = func(Status) {}
	}
	return &Service{
		github:     gh,
		currentVer: cur,
		isPackaged: packaged,
		emit:       emit,
		http:       &http.Client{},
		last:       Status{State: "idle"},
	}
}

func (s *Service) GetStatus() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.last
}

func (s *Service) setStatusLocked(st Status) Status {
	s.last = st
	s.emit(st)
	return st
}

func (s *Service) broadcast(st Status) Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.setStatusLocked(st)
}

func (s *Service) Check(ctx context.Context) Status {
	if !s.isPackaged() {
		return s.broadcast(Status{State: "not-available", Message: "Dev build"})
	}

	s.broadcast(Status{State: "checking"})

	release, err := s.github.FetchLatestMakaLightRelease(ctx)
	if err != nil {
		return s.broadcast(Status{State: "error", Message: err.Error()})
	}
	remoteVer, ok := TagVersion(release.TagName)
	if !ok {
		return s.broadcast(Status{State: "error", Message: "invalid release tag " + release.TagName})
	}
	current := s.currentVer()
	if Compare(remoteVer, current) <= 0 {
		s.mu.Lock()
		s.pending = nil
		s.localPath = ""
		s.mu.Unlock()
		return s.broadcast(Status{State: "not-available"})
	}

	s.mu.Lock()
	s.pending = release
	s.localPath = ""
	s.mu.Unlock()
	return s.broadcast(Status{State: "available", Version: remoteVer})
}

func (s *Service) Download(ctx context.Context) Status {
	s.mu.Lock()
	if !s.isPackaged() {
		s.mu.Unlock()
		return s.GetStatus()
	}
	if s.last.State == "downloaded" && s.localPath != "" {
		ver := s.last.Version
		s.mu.Unlock()
		return s.broadcast(Status{State: "downloaded", Version: ver})
	}
	release := s.pending
	if release == nil || len(release.Assets) == 0 {
		s.mu.Unlock()
		return s.broadcast(Status{State: "error", Message: "No update queued — check for updates first"})
	}
	assetURL := release.Assets[0].BrowserDownloadURL
	version := s.last.Version
	if version == "" {
		if v, ok := TagVersion(release.TagName); ok {
			version = v
		}
	}
	s.mu.Unlock()

	owner, repo := s.github.ownerRepo()
	if ok, err := ValidateAssetDownloadURL(assetURL, owner, repo); err != nil || !ok {
		msg := "invalid installer download URL"
		if err != nil {
			msg = err.Error()
		}
		return s.broadcast(Status{State: "error", Message: msg})
	}

	dest, err := s.tempInstallerPath()
	if err != nil {
		return s.broadcast(Status{State: "error", Message: err.Error()})
	}

	s.broadcast(Status{State: "downloading", Version: version, Progress: 0})

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, assetURL, nil)
	if err != nil {
		return s.broadcast(Status{State: "error", Message: err.Error()})
	}
	if s.github.UserAgent != "" {
		req.Header.Set("User-Agent", s.github.UserAgent)
	}

	client := s.http
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		_ = os.Remove(dest)
		return s.broadcast(Status{State: "error", Message: err.Error()})
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		_ = os.Remove(dest)
		return s.broadcast(Status{State: "error", Message: fmt.Sprintf("installer download HTTP %d", res.StatusCode)})
	}

	f, err := os.Create(dest)
	if err != nil {
		return s.broadcast(Status{State: "error", Message: err.Error()})
	}
	total := res.ContentLength
	var written int64
	buf := make([]byte, 32*1024)
	lastEmit := time.Now()
	for {
		n, rerr := res.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				_ = os.Remove(dest)
				return s.broadcast(Status{State: "error", Message: werr.Error()})
			}
			written += int64(n)
			if total > 0 && time.Since(lastEmit) > 120*time.Millisecond {
				pct := float64(written) / float64(total) * 100
				s.broadcast(Status{State: "downloading", Version: version, Progress: pct})
				lastEmit = time.Now()
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			_ = os.Remove(dest)
			return s.broadcast(Status{State: "error", Message: rerr.Error()})
		}
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(dest)
		return s.broadcast(Status{State: "error", Message: err.Error()})
	}
	if total > 0 && written != total {
		_ = os.Remove(dest)
		return s.broadcast(Status{State: "error", Message: "installer download incomplete"})
	}

	s.mu.Lock()
	s.localPath = dest
	s.mu.Unlock()
	return s.broadcast(Status{State: "downloaded", Version: version})
}

func (s *Service) InstallerPath() (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.localPath == "" {
		return "", false
	}
	if _, err := os.Stat(s.localPath); err != nil {
		return "", false
	}
	return s.localPath, true
}

func (s *Service) PendingReleasePage() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending != nil && s.pending.HTMLURL != "" {
		return s.pending.HTMLURL
	}
	return githubReleaseUI
}

func (s *Service) tempInstallerPath() (string, error) {
	dir, err := os.MkdirTemp("", "makalight-update-*")
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, InstallerAsset), nil
}

func IsPackaged() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	exe = strings.ToLower(filepath.Clean(exe))
	if strings.Contains(exe, "go-build") {
		return false
	}
	name := filepath.Base(exe)
	return strings.EqualFold(name, "MakaLight.exe")
}