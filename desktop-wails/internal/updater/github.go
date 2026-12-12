package updater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	DefaultOwner    = "n0social"
	DefaultRepo     = "maka-streaming-software"
	DefaultTagPref  = "makalight-v"
	InstallerAsset  = "MakaLight-amd64-installer.exe"
	githubAPI       = "https://api.github.com"
	githubReleaseUI = "https://github.com/n0social/maka-streaming-software/releases"
)

type Release struct {
	TagName    string
	HTMLURL    string
	Assets     []Asset
	Draft      bool
	Prerelease bool
}

type Asset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type releaseJSON struct {
	TagName    string  `json:"tag_name"`
	HTMLURL    string  `json:"html_url"`
	Draft      bool    `json:"draft"`
	Prerelease bool    `json:"prerelease"`
	Assets     []Asset `json:"assets"`
}

type GitHubClient struct {
	Owner           string
	Repo            string
	TagPrefix       string
	AssetName       string
	HTTP            *http.Client
	UserAgent       string
	ReleasesListURL string
}

func (c *GitHubClient) client() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

func (c *GitHubClient) ownerRepo() (string, string) {
	owner, repo := c.Owner, c.Repo
	if owner == "" {
		owner = DefaultOwner
	}
	if repo == "" {
		repo = DefaultRepo
	}
	return owner, repo
}

func (c *GitHubClient) tagPrefix() string {
	if c.TagPrefix == "" {
		return DefaultTagPref
	}
	return c.TagPrefix
}

func (c *GitHubClient) assetName() string {
	if c.AssetName == "" {
		return InstallerAsset
	}
	return c.AssetName
}

func (c *GitHubClient) releasesListURL() string {
	if c.ReleasesListURL != "" {
		return c.ReleasesListURL
	}
	owner, repo := c.ownerRepo()
	return fmt.Sprintf("%s/repos/%s/%s/releases?per_page=100", githubAPI, owner, repo)
}

func (c *GitHubClient) FetchLatestMakaLightRelease(ctx context.Context) (*Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.releasesListURL(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}

	res, err := c.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		return nil, fmt.Errorf("GitHub releases HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}

	var rows []releaseJSON
	if err := json.NewDecoder(res.Body).Decode(&rows); err != nil {
		return nil, err
	}

	prefix := strings.ToLower(c.tagPrefix())
	owner, repo := c.ownerRepo()
	var best *Release
	var bestVer string

	for _, row := range rows {
		if row.Draft {
			continue
		}
		tag := strings.TrimSpace(row.TagName)
		if !strings.HasPrefix(strings.ToLower(tag), prefix) {
			continue
		}
		if !c.releaseFromRepo(row.HTMLURL, owner, repo) {
			continue
		}
		ver, ok := TagVersion(tag)
		if !ok {
			continue
		}
		assetURL, ok := c.pickInstallerAsset(row.Assets, owner, repo)
		if !ok {
			continue
		}
		candidate := &Release{
			TagName:    tag,
			HTMLURL:    strings.TrimSpace(row.HTMLURL),
			Draft:      row.Draft,
			Prerelease: row.Prerelease,
			Assets:     []Asset{{Name: c.assetName(), BrowserDownloadURL: assetURL}},
		}
		if best == nil || Compare(ver, bestVer) > 0 {
			best = candidate
			bestVer = ver
		}
	}
	if best == nil {
		return nil, fmt.Errorf("no %s* release with %s found", c.tagPrefix(), c.assetName())
	}
	return best, nil
}

func (c *GitHubClient) releaseFromRepo(htmlURL, owner, repo string) bool {
	u, err := url.Parse(strings.TrimSpace(htmlURL))
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "github.com") {
		return false
	}
	path := strings.Trim(strings.ToLower(u.Path), "/")
	want := strings.ToLower(owner + "/" + repo + "/releases")
	return strings.HasPrefix(path, want)
}

func (c *GitHubClient) pickInstallerAsset(assets []Asset, owner, repo string) (string, bool) {
	name := c.assetName()
	for _, a := range assets {
		if !strings.EqualFold(strings.TrimSpace(a.Name), name) {
			continue
		}
		if ok, _ := ValidateAssetDownloadURL(a.BrowserDownloadURL, owner, repo); ok {
			return a.BrowserDownloadURL, true
		}
	}
	return "", false
}

func ValidateAssetDownloadURL(raw, owner, repo string) (bool, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false, err
	}
	if u.Scheme != "https" {
		return false, fmt.Errorf("download URL must use HTTPS")
	}
	host := strings.ToLower(u.Host)
	allowedHost := host == "github.com" ||
		host == "objects.githubusercontent.com" ||
		strings.HasSuffix(host, ".githubusercontent.com")
	if !allowedHost {
		return false, fmt.Errorf("unexpected download host %q", u.Host)
	}
	needle := strings.ToLower(owner + "/" + repo)
	if !strings.Contains(strings.ToLower(u.Path), needle) {
		return false, fmt.Errorf("download path does not match %s", needle)
	}
	return true, nil
}