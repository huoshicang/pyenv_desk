package pyenv

import (
	"context"
	"os"
	"testing"

	"pyenv-desk/internal/execx"
)

// TestRealPyenv exercises the client against the host pyenv. It is skipped
// unless PYENVDESK_INTEGRATION=1 so normal test runs stay hermetic.
func TestRealPyenv(t *testing.T) {
	if os.Getenv("PYENVDESK_INTEGRATION") == "" {
		t.Skip("set PYENVDESK_INTEGRATION=1 to run against the real pyenv")
	}
	ctx := context.Background()
	c, err := Detect(execx.OS{}, "")
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	t.Logf("bin=%s root=%s version=%s", c.Bin, c.Root, c.Version)

	installed, err := c.Installed(ctx)
	if err != nil {
		t.Fatalf("installed: %v", err)
	}
	if len(installed) == 0 {
		t.Fatalf("expected at least one installed version")
	}
	global := c.Global(ctx)
	if global == "" {
		t.Fatalf("global version is empty")
	}
	t.Logf("installed=%d global=%s", len(installed), global)

	available, err := c.Available(ctx)
	if err != nil {
		t.Fatalf("available: %v", err)
	}
	if len(available) < 50 {
		t.Fatalf("expected many available versions, got %d", len(available))
	}
	t.Logf("available=%d (first=%s last=%s)", len(available), available[0], available[len(available)-1])
}
