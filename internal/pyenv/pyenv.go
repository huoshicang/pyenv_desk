package pyenv

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"

	"pyenv-desk/internal/execx"
	"pyenv-desk/internal/platform"
	"pyenv-desk/internal/progress"
)

var versionRe = regexp.MustCompile(`^\d+\.\d+(\.\d+)?([a-zA-Z0-9.\-]*)$`)

// Version is an installed Python interpreter.
type Version struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Global bool   `json:"global"`
}

// Client shells out to a pyenv binary.
type Client struct {
	Runner      execx.Runner
	Bin         string
	Root        string
	Version     string
	BuildMirror string
}

// Detect finds pyenv and builds a client. rootOverride wins when it looks like a
// real pyenv root; paths such as <root>/versions are ignored.
func Detect(r execx.Runner, rootOverride string) (*Client, error) {
	root := ""
	if rootOverride != "" && platform.LooksLikePyenvRoot(rootOverride) {
		root = rootOverride
	}
	if root == "" {
		root = platform.DefaultPyenvRoot()
	}

	bin := platform.ResolveExecutable("pyenv")
	if bin == "" {
		return nil, fmt.Errorf("未找到 pyenv（已通过 PATH 与登录 shell 查找）")
	}

	c := &Client{Runner: r, Bin: bin, Root: root}
	// Only ask pyenv for its root when the configured override is missing or invalid.
	if !platform.LooksLikePyenvRoot(rootOverride) {
		rootName, rootArgs := c.command([]string{"root"})
		if res := r.Run(context.Background(), c.spec(), rootName, rootArgs...); res.OK() {
			if got := strings.TrimSpace(res.Stdout); got != "" {
				c.Root = got
			}
		}
	}
	verName, verArgs := c.command([]string{"--version"})
	if ver := r.Run(context.Background(), c.spec(), verName, verArgs...); ver.OK() {
		c.Version = strings.TrimSpace(ver.Stdout)
	}
	return c, nil
}

// command adapts the pyenv invocation for the host. Batch files on Windows must
// run through cmd.exe rather than being executed directly.
func (c *Client) command(args []string) (string, []string) {
	lower := strings.ToLower(c.Bin)
	if platform.IsWindows() && (strings.HasSuffix(lower, ".bat") || strings.HasSuffix(lower, ".cmd")) {
		return "cmd", append([]string{"/c", c.Bin}, args...)
	}
	return c.Bin, args
}

func (c *Client) spec() execx.Spec {
	env := append([]string{}, os.Environ()...)
	env = append(env, "PYENV_ROOT="+c.Root)
	if c.BuildMirror != "" {
		env = append(env, "PYTHON_BUILD_MIRROR_URL="+c.BuildMirror)
	}
	return execx.Spec{Env: env}
}

func (c *Client) run(ctx context.Context, args ...string) execx.Result {
	name, full := c.command(args)
	return c.Runner.Run(ctx, c.spec(), name, full...)
}

// Global returns the globally selected version.
func (c *Client) Global(ctx context.Context) string {
	return strings.TrimSpace(c.run(ctx, "global").Stdout)
}

// Installed lists installed versions.
func (c *Client) Installed(ctx context.Context) ([]Version, error) {
	res := c.run(ctx, "versions", "--bare")
	if !res.OK() && strings.TrimSpace(res.Stdout) == "" {
		return nil, fmt.Errorf("pyenv versions failed: %s", firstLine(res.Stderr, res.Err))
	}
	global := c.Global(ctx)
	seen := map[string]bool{}
	out := make([]Version, 0, 8)
	for _, line := range strings.Split(res.Stdout, "\n") {
		name := strings.TrimSpace(line)
		if name == "" || name == "system" || seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, Version{
			Name:   name,
			Path:   platform.PythonPath(c.Root, name),
			Global: name == global,
		})
	}
	return out, nil
}

// Available lists installable versions from `pyenv install --list`.
func (c *Client) Available(ctx context.Context) ([]string, error) {
	res := c.run(ctx, "install", "--list")
	if !res.OK() {
		return nil, fmt.Errorf("pyenv install --list failed: %s", firstLine(res.Stderr, res.Err))
	}
	out := make([]string, 0, 256)
	for _, line := range strings.Split(res.Stdout, "\n") {
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "-") || strings.Contains(s, "Available versions") {
			continue
		}
		if versionRe.MatchString(s) {
			out = append(out, s)
		}
	}
	return out, nil
}

// Install installs a version, streaming logs to onLine and progress updates to
// onProgress.
func (c *Client) Install(ctx context.Context, version string, onLine func(string), onProgress progress.Reporter) error {
	cacheDir, cached := c.prefetchSource(ctx, version, onLine, onProgress)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	spec := c.spec()
	if cached {
		spec.Env = withEnv(spec.Env, "PYTHON_BUILD_CACHE_PATH", cacheDir)
	}
	label := "正在安装 Python " + version + "…"
	if cached {
		label = "正在解压并编译 Python " + version + "…"
	}
	onProgress.Report(progress.Update{Indeterminate: true, Label: label})
	name, args := c.command([]string{"install", "-s", version})
	res := c.Runner.Stream(ctx, spec, name, args, onLine)
	if !res.OK() {
		return fmt.Errorf("pyenv install %s failed: %s", version, firstLine(res.Stderr, res.Err))
	}
	c.run(ctx, "rehash")
	return nil
}

// Uninstall removes an installed version unless it is part of the global version.
func (c *Client) Uninstall(ctx context.Context, version string) error {
	for _, g := range strings.Fields(c.Global(ctx)) {
		if g == version {
			return fmt.Errorf("%s is the global version; switch global first", version)
		}
	}
	if res := c.run(ctx, "uninstall", "-f", version); !res.OK() {
		return fmt.Errorf("pyenv uninstall %s failed: %s", version, firstLine(res.Stderr, res.Err))
	}
	return nil
}

// Rehash regenerates pyenv shims.
func (c *Client) Rehash(ctx context.Context) error {
	if res := c.run(ctx, "rehash"); !res.OK() {
		return fmt.Errorf("pyenv rehash failed: %s", firstLine(res.Stderr, res.Err))
	}
	return nil
}

// SetGlobal sets the global version.
func (c *Client) SetGlobal(ctx context.Context, version string) error {
	if res := c.run(ctx, "global", version); !res.OK() {
		return fmt.Errorf("pyenv global %s failed: %s", version, firstLine(res.Stderr, res.Err))
	}
	return nil
}

// SetLocal writes a .python-version file in dir.
func (c *Client) SetLocal(ctx context.Context, dir, version string) error {
	spec := c.spec()
	spec.Dir = dir
	name, args := c.command([]string{"local", version})
	if res := c.Runner.Run(ctx, spec, name, args...); !res.OK() {
		return fmt.Errorf("pyenv local %s failed: %s", version, firstLine(res.Stderr, res.Err))
	}
	return nil
}

// UnsetLocal removes the .python-version from dir.
func (c *Client) UnsetLocal(ctx context.Context, dir string) error {
	spec := c.spec()
	spec.Dir = dir
	name, args := c.command([]string{"local", "--unset"})
	if res := c.Runner.Run(ctx, spec, name, args...); !res.OK() {
		return fmt.Errorf("pyenv local --unset failed: %s", firstLine(res.Stderr, res.Err))
	}
	return nil
}

func firstLine(s string, err error) string {
	for _, line := range strings.Split(s, "\n") {
		if t := strings.TrimSpace(line); t != "" {
			return t
		}
	}
	if err != nil {
		return err.Error()
	}
	return "unknown error"
}
