package selfupdate

import "testing"

func TestAppBundleFromExecutable(t *testing.T) {
	cases := []struct {
		exe  string
		want string
	}{
		{"/Applications/pyenv-desk.app/Contents/MacOS/pyenv-desk", "/Applications/pyenv-desk.app"},
		{"/Users/me/Applications/pyenv desk.app/Contents/MacOS/pyenv-desk", "/Users/me/Applications/pyenv desk.app"},
		{"/tmp/pyenv-desk", ""},
	}
	for _, c := range cases {
		got, err := AppBundleFromExecutable(c.exe)
		if c.want == "" {
			if err == nil {
				t.Fatalf("%q should not resolve", c.exe)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Fatalf("%q -> %q, %v (want %q)", c.exe, got, err, c.want)
		}
	}
}

func TestIsTranslocated(t *testing.T) {
	if !IsTranslocated("/private/var/folders/x/AppTranslocation/ABC/d/pyenv-desk.app") {
		t.Fatalf("expected translocated path")
	}
	if IsTranslocated("/Applications/pyenv-desk.app") {
		t.Fatalf("expected normal path")
	}
}
