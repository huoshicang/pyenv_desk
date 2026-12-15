package execx

import (
	"bufio"
	"context"
	"io"
	"os/exec"
	"strings"
)

// Result is the outcome of a command execution.
type Result struct {
	Stdout string
	Stderr string
	Code   int
	Err    error
}

// OK reports whether the command ran and exited zero.
func (r Result) OK() bool { return r.Err == nil && r.Code == 0 }

// Spec carries per-command execution settings.
type Spec struct {
	Dir string   // working directory; empty means inherit
	Env []string // full environment; nil means inherit
}

// Runner abstracts command execution so services are testable.
type Runner interface {
	Run(ctx context.Context, spec Spec, name string, args ...string) Result
	Stream(ctx context.Context, spec Spec, name string, args []string, onLine func(string)) Result
}

// OS is the real exec-based Runner.
type OS struct{}

// Run executes a command and captures both streams.
func (OS) Run(ctx context.Context, spec Spec, name string, args ...string) Result {
	cmd := exec.CommandContext(ctx, name, args...)
	configureCancel(cmd)
	applySpec(cmd, spec)
	var out, errb strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errb
	err := cmd.Run()
	return Result{Stdout: out.String(), Stderr: errb.String(), Code: exitCode(err), Err: err}
}

// Stream executes a command and forwards merged stdout/stderr line by line.
func (OS) Stream(ctx context.Context, spec Spec, name string, args []string, onLine func(string)) Result {
	cmd := exec.CommandContext(ctx, name, args...)
	configureCancel(cmd)
	applySpec(cmd, spec)
	pr, pw := io.Pipe()
	cmd.Stdout = pw
	cmd.Stderr = pw
	if err := cmd.Start(); err != nil {
		_ = pw.Close()
		return Result{Code: -1, Err: err}
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
		for sc.Scan() {
			if onLine != nil {
				onLine(sc.Text())
			}
		}
	}()
	err := cmd.Wait()
	_ = pw.Close()
	<-done
	return Result{Code: exitCode(err), Err: err}
}

func applySpec(cmd *exec.Cmd, spec Spec) {
	if spec.Dir != "" {
		cmd.Dir = spec.Dir
	}
	if spec.Env != nil {
		cmd.Env = spec.Env
	}
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode()
	}
	return -1
}
