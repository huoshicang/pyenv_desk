package execx

import (
	"context"
	"runtime"
	"testing"
	"time"
)

func TestStreamStopsOnCancel(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses POSIX sh")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	start := time.Now()
	res := (OS{}).Stream(ctx, Spec{}, "/bin/sh", []string{"-c", "sleep 5"}, nil)
	if time.Since(start) > 3*time.Second {
		t.Fatalf("command was not cancelled promptly: %s", time.Since(start))
	}
	if res.OK() {
		t.Fatalf("expected cancelled command to fail")
	}
}
