package update

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DefaultFeed is the app's own update manifest, hosted on the project site.
const DefaultFeed = "https://pyenv.tututu.icu/version.json"

// apiFeed is the GitHub API fallback; atomFeed lives on github.com and is the
// last resort (some networks reach api.github.com but not github.com).
const apiFeed = "https://api.github.com/repos/huoshicang/pyenv_desk/releases/latest"
const atomFeed = "https://github.com/huoshicang/pyenv_desk/releases.atom"

// Info is the result of an update check.
type Info struct {
	Configured bool   `json:"configured"`
	HasUpdate  bool   `json:"hasUpdate"`
	Current    string `json:"current"`
	Latest     string `json:"latest"`
	URL        string `json:"url"`
	Notes      string `json:"notes"`
}

// manifest accepts this app's own manifest shape or GitHub's
// "releases/latest" response.
type manifest struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	Notes   string `json:"notes"`
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
	Body    string `json:"body"`
}

type atomDocument struct {
	Entries []atomEntry `xml:"entry"`
}

type atomEntry struct {
	Title string `xml:"title"`
	Links []struct {
		Href string `xml:"href,attr"`
	} `xml:"link"`
	Content string `xml:"content"`
}

var (
	versionPattern = regexp.MustCompile(`v?(\d+\.\d+(?:\.\d+)?)`)
	tagPattern     = regexp.MustCompile(`<[^>]+>`)
)

// Check races the configured feed and the built-in fallbacks, returning the
// first successful response. This avoids waiting on a slow/blocked host.
func Check(current, feed string) (Info, error) {
	feeds := orderedFeeds(feed)
	if len(feeds) == 0 {
		return Info{Current: current}, fmt.Errorf("没有可用的更新源")
	}

	type result struct {
		info Info
		err  error
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	results := make(chan result, len(feeds))
	for _, f := range feeds {
		go func(f string) {
			info, err := fetch(ctx, current, f)
			results <- result{info: info, err: err}
		}(f)
	}

	var lastErr error
	for range feeds {
		r := <-results
		if r.err == nil {
			cancel()
			return r.info, nil
		}
		lastErr = r.err
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("没有可用的更新源")
	}
	return Info{Current: current}, fmt.Errorf("无法连接更新服务器：%w", lastErr)
}

func orderedFeeds(feed string) []string {
	feed = strings.TrimSpace(feed)
	seen := map[string]bool{}
	out := make([]string, 0, 4)
	add := func(f string) {
		if f != "" && !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	add(feed)
	add(DefaultFeed)
	add(apiFeed)
	add(atomFeed)
	return out
}

func fetch(ctx context.Context, current, feed string) (Info, error) {
	info := Info{Current: current}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feed, nil)
	if err != nil {
		return info, err
	}
	req.Header.Set("Accept", "application/json, application/atom+xml, application/xml;q=0.9, */*;q=0.8")
	req.Header.Set("User-Agent", "pyenv-desk")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return info, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return info, fmt.Errorf("%s: 没有可用版本（404）", feed)
	case http.StatusForbidden:
		return info, fmt.Errorf("%s: 请求被拒绝（403，可能被限流）", feed)
	default:
		return info, fmt.Errorf("%s: HTTP %d", feed, resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return info, err
	}
	if strings.HasPrefix(strings.TrimSpace(string(body)), "<") {
		return parseAtom(current, body)
	}
	return parseManifest(current, body)
}

func parseManifest(current string, body []byte) (Info, error) {
	info := Info{Current: current}
	var m manifest
	if err := json.Unmarshal(body, &m); err != nil {
		return info, fmt.Errorf("无法解析更新源: %w", err)
	}
	latest := m.Version
	if latest == "" {
		latest = m.TagName
	}
	// Prefer GitHub's web URL; the API's "url" points at the API itself.
	url := m.HTMLURL
	if url == "" {
		url = m.URL
	}
	notes := m.Notes
	if notes == "" {
		notes = m.Body
	}
	return finalize(info, latest, url, notes), nil
}

func parseAtom(current string, body []byte) (Info, error) {
	info := Info{Current: current}
	var doc atomDocument
	if err := xml.Unmarshal(body, &doc); err != nil {
		return info, fmt.Errorf("无法解析 Atom: %w", err)
	}
	if len(doc.Entries) == 0 {
		return info, fmt.Errorf("更新源没有发布记录")
	}
	entry := doc.Entries[0]
	latest := ""
	if m := versionPattern.FindStringSubmatch(entry.Title); len(m) > 1 {
		latest = m[1]
	}
	if latest == "" {
		return info, fmt.Errorf("更新源没有版本号")
	}
	url := ""
	for _, l := range entry.Links {
		if l.Href != "" {
			url = l.Href
			break
		}
	}
	notes := strings.TrimSpace(tagPattern.ReplaceAllString(entry.Content, ""))
	return finalize(info, latest, url, notes), nil
}

func finalize(info Info, latest, url, notes string) Info {
	info.Configured = true
	info.Latest = strings.TrimPrefix(strings.TrimSpace(latest), "v")
	info.URL = url
	info.Notes = notes
	if info.Latest != "" {
		info.HasUpdate = Compare(info.Latest, strings.TrimPrefix(info.Current, "v")) > 0
	}
	return info
}

// Compare returns 1 if a > b, -1 if a < b, and 0 when equal.
func Compare(a, b string) int {
	pa := strings.Split(strings.TrimPrefix(a, "v"), ".")
	pb := strings.Split(strings.TrimPrefix(b, "v"), ".")
	n := len(pa)
	if len(pb) > n {
		n = len(pb)
	}
	for i := 0; i < n; i++ {
		var x, y int
		if i < len(pa) {
			x = leadingInt(pa[i])
		}
		if i < len(pb) {
			y = leadingInt(pb[i])
		}
		if x > y {
			return 1
		}
		if x < y {
			return -1
		}
	}
	return 0
}

func leadingInt(s string) int {
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0
	}
	n, _ := strconv.Atoi(s[:end])
	return n
}
