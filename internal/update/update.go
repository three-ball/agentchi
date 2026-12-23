// Package update asks GitHub whether a newer Agentchi release exists. It only looks: nothing is downloaded or
// installed, the dock shows a toast and the user opens the release page.
package update

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// LatestURL is the GitHub API address of the latest release.
const LatestURL = "https://api.github.com/repos/three-ball/agentchi/releases/latest"

// PagePrefix is where every release page lives; only such addresses are ever opened.
const PagePrefix = "https://github.com/three-ball/agentchi/releases/"

// Release is a published version.
type Release struct {
	Version string `json:"version"`       // without the leading "v"
	URL     string `json:"url"`           // the release page
	Deb     string `json:"deb,omitempty"` // direct link of the .deb asset, if any
}

// Newer reports whether version latest is higher than current. Versions are "1.2.3" with an optional leading "v";
// anything after a "-" or "+" is ignored, and a current version that is not a number ("dev") is never outdated.
func Newer(latest, current string) bool {
	l, ok1 := parse(latest)
	c, ok2 := parse(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

func parse(v string) (out [3]int, ok bool) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) == 0 || len(parts) > 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// Check fetches the latest release from url. newer is false when current is up to date or is not a release build.
func Check(ctx context.Context, c *http.Client, url, current string) (rel Release, newer bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return rel, false, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "agentchi/"+current)
	resp, err := c.Do(req)
	if err != nil {
		return rel, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return rel, false, fmt.Errorf("github answered %s", resp.Status)
	}
	var body struct {
		Tag        string `json:"tag_name"`
		HTMLURL    string `json:"html_url"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Assets     []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, resp.Body, 1<<20)).Decode(&body); err != nil {
		return rel, false, err
	}
	if body.Draft || body.Prerelease {
		return rel, false, nil
	}
	rel = Release{Version: strings.TrimPrefix(body.Tag, "v"), URL: body.HTMLURL}
	for _, a := range body.Assets {
		if strings.HasSuffix(a.Name, ".deb") && strings.HasPrefix(a.URL, "https://github.com/three-ball/agentchi/") {
			rel.Deb = a.URL
		}
	}
	if !strings.HasPrefix(rel.URL, PagePrefix) { // never trust the answer with an address to open
		rel.URL = PagePrefix + "tag/" + body.Tag
	}
	return rel, Newer(rel.Version, current), nil
}
