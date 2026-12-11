package download

import "testing"

func TestValidateURL(t *testing.T) {
	cases := []struct {
		raw  string
		name string
		ok   bool
	}{
		{
			"https://github.com/huoshicang/pyenv_desk/releases/download/v0.2.5/pyenv-desk-macos-arm64.dmg",
			"pyenv-desk-macos-arm64.dmg",
			true,
		},
		{
			"https://objects.githubusercontent.com/github-production-release-asset/123/pyenv-desk-macos-amd64.dmg",
			"pyenv-desk-macos-amd64.dmg",
			true,
		},
		{"https://evil.example.com/payload.dmg", "", false},
		{"http://github.com/x.dmg", "", false},
	}
	for _, c := range cases {
		_, name, err := validateURL(c.raw)
		if c.ok {
			if err != nil || name != c.name {
				t.Fatalf("%q -> name=%q err=%v", c.raw, name, err)
			}
		} else if err == nil {
			t.Fatalf("%q should be rejected", c.raw)
		}
	}
}
