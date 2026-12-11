# pyenv desk

A desktop client for [pyenv](https://github.com/pyenv/pyenv) and virtual environments,
with a compact, Magpie-inspired UI. Built with **Go + Wails v2 + React + TypeScript**.

## Features

- **Install / switch / uninstall Python** — list installed interpreters, install any
  version pyenv offers (streamed build log), set the global version, write `.python-version`
  into a project folder, and remove versions (global is protected).
- **Virtual environments** — create a venv from a pyenv interpreter *or an existing
  virtualenv*; pick individual packages to inherit and they are **symlinked** into the new
  environment (no blanket `--system-site-packages`). Compiled companions such as
  `_cffi_backend.cpython-*.so` are linked along with their distribution.
- **Open existing environments** — import any virtualenv folder (validated by
  `pyvenv.cfg` + interpreter). Imported envs get an “导入” badge and can be removed from
  the list without deleting files from disk.
- **Activate** — a GUI can't mutate your shell, so activation copies the `source …/activate`
  command or opens a terminal with the venv already activated.
- **Manage pyenv itself** — install it when missing (Homebrew or the official git
  repo), update it (`brew upgrade` / `git pull`), and uninstall it with a confirmation.
  Uninstalling a git install removes `~/.pyenv`, including installed Pythons; a Homebrew
  uninstall keeps them.
- **App updates** — shows the current version, checks a configurable update feed (GitHub
  Releases API or a custom JSON with `version` / `url` / `notes`), and opens the download page.
- **Settings** — custom pyenv root and venvs directory, light/dark/system theme, and
  optional one-time shell integration (`pyenv init`).
- **Cross-platform paths** — macOS/Linux (`bin/python`, `source activate`) and Windows
  (`python.exe`, `Scripts\activate.bat`, `pyenv.bat` via `cmd /c`, PowerShell profile).

## Requirements

- Go 1.21+
- Node.js 18+
- The [Wails CLI](https://wails.io/docs/gettingstarted/installation):
  `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- `pyenv` on your `PATH` or at `~/.pyenv` (Windows: `~/.pyenv/pyenv-win`)

## Develop

```sh
wails dev
```

## Build

```sh
wails build
```

The app is written to `build/bin/pyenv-desk.app` (macOS) / `build/bin/pyenv-desk`
(Linux/Windows).

Set the version reported by the update checker at build time:

```sh
wails build -ldflags "-X main.Version=0.2.0"
```

Cross-compile all three release targets from a Mac:

```sh
wails build -clean -platform darwin/arm64     # Apple 芯片
wails build -platform darwin/amd64            # Intel
wails build -platform windows/amd64           # Windows x64
```

Packaged artifacts land in `build/dist/` (DMG for macOS, zip for Windows).

## Release

Pushing a `v*` tag runs `.github/workflows/release.yml`, which builds macOS
(arm64 + amd64) DMGs and a Windows zip on GitHub runners, then publishes a GitHub
Release with those files attached.

```sh
git tag -a v0.2.0 -m "v0.2.0"
git push origin main --follow-tags
```

## Website

`docs/index.html` is the landing page — a single self-contained file with no build
step. It is served by GitHub Pages from the `docs/` folder at
<https://pyenv.tututu.icu/> (also reachable at
<https://huoshicang.github.io/pyenv_desk/>, which redirects to the custom domain).

## Test

```sh
go test ./...
```

Unit tests use a fake command runner. To exercise the real `pyenv` and create a real
virtualenv:

```sh
PYENVDESK_INTEGRATION=1 go test ./internal/pyenv ./internal/venv -v
```

## Layout

```
app.go                     Wails bindings (Status, Installed, Install, Venvs, …)
main.go                    window + embedded frontend
internal/execx             testable command runner (run / stream)
internal/platform          OS paths, activate commands, defaults
internal/pyenv             detect + wrap the pyenv CLI
internal/venv              create / list / delete virtualenvs
internal/shell             open terminal, shell rc snippet
internal/settings          persisted config
frontend/src               React UI (Magpie design tokens in styles/tokens.css)
```

## Notes

- Long operations (install, create venv) run as background jobs and stream their output to
  the UI over Wails events.
- Settings live in the OS config dir (e.g. `~/Library/Application Support/pyenv-desk`).
- "Activate" intentionally does not edit shell state; use the copied command or the
  **Open in Terminal** action.
