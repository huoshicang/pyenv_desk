package update

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Info is the result of an update check.
type Info struct {
	Configured bool   `json:"configured"`
	HasUpdate  bool   `json:"hasUpdate"`
	Current    string `json:"current"`
	Latest     string `json:"latest"`
	URL        string `json:"url"`
	Notes      string `json:"notes"`
}

// manifest accepts either this app's own manifest shape or GitHub's
// "releases/latest" response.
type manifest struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	Notes   string `json:"notes"`
	TagName string `json:"tag_name"`
	HTMLURL string `json:"html_url"`
	Body    string `json:"body"`
}

// Check fetches the feed and compares it to the current version.
func Check(current, feed string) (Info, error) {
	info := Info{Current: current}
	feed = strings.TrimSpace(feed)
	if feed == "" {
		return info, nil
	}
	req, err := http.NewRequest(http.MethodGet, feed, nil)
	if err != nil {
		return info, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "pyenv-desk")

	client := &http.Client{Timeout: 12 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return info, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		// continue
	case http.StatusNotFound:
		return info, fmt.Errorf("更新源没有可用版本（可能尚未发布 Release）")
	case http.StatusForbidden:
		return info, fmt.Errorf("更新源拒绝了请求（可能是 GitHub API 限流，稍后再试）")
	default:
		return info, fmt.Errorf("更新源返回 HTTP %d", resp.StatusCode)
	}

	var m manifest
	if err := json.NewDecoder(resp.Body).Decode(&m); err != nil {
		return info, fmt.Errorf("无法解析更新源: %w", err)
	}

	latest := m.Version
	if latest == "" {
		latest = m.TagName
	}
	url := m.URL
	if url == "" {
		url = m.HTMLURL
	}
	notes := m.Notes
	if notes == "" {
		notes = m.Body
	}

	info.Configured = true
	info.Latest = strings.TrimPrefix(strings.TrimSpace(latest), "v")
	info.URL = url
	info.Notes = notes
	if info.Latest != "" {
		info.HasUpdate = Compare(info.Latest, strings.TrimPrefix(current, "v")) > 0
	}
	return info, nil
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
