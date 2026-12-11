package update

import (
	"os"
	"testing"
)

func TestCheckReal(t *testing.T) {
	if os.Getenv("PYENVDESK_INTEGRATION") == "" {
		t.Skip("set PYENVDESK_INTEGRATION=1 to hit the real update feeds")
	}
	info, err := Check("0.0.0", "")
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if !info.Configured || info.Latest == "" {
		t.Fatalf("no update info: %+v", info)
	}
	if !info.HasUpdate {
		t.Fatalf("expected an update from 0.0.0: %+v", info)
	}
	t.Logf("latest=%s url=%s", info.Latest, info.URL)
}

func TestCompare(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.2.0", "0.1.9", 1},
		{"0.1.0", "0.1.0", 0},
		{"1.0", "1.0.1", -1},
		{"v2.0.0", "1.9.9", 1},
	}
	for _, c := range cases {
		if got := Compare(c.a, c.b); got != c.want {
			t.Fatalf("Compare(%q,%q)=%d want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestParseAtom(t *testing.T) {
	body := []byte(`<feed>
  <entry>
    <title>pyenv desk v0.2.2</title>
    <link rel="alternate" type="text/html" href="https://github.com/huoshicang/pyenv_desk/releases/tag/v0.2.2"/>
    <content type="html">&lt;p&gt;修复更新源&lt;/p&gt;</content>
  </entry>
</feed>`)
	info, err := parseAtom("0.2.1", body)
	if err != nil {
		t.Fatalf("parseAtom: %v", err)
	}
	if info.Latest != "0.2.2" || !info.HasUpdate {
		t.Fatalf("unexpected info: %+v", info)
	}
	if info.URL == "" || info.Notes == "" {
		t.Fatalf("missing url/notes: %+v", info)
	}
}

func TestOrderedFeedsDedup(t *testing.T) {
	feeds := orderedFeeds(DefaultFeed)
	if len(feeds) != 3 {
		t.Fatalf("want 3 feeds, got %v", feeds)
	}
	if feeds[0] != DefaultFeed {
		t.Fatalf("configured feed should be first: %v", feeds)
	}
}
