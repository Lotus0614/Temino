# AGENTS.md

Temino is a Go desktop app built with MyGo's native UI (`github.com/egoist/mygo/ui`). It replaced a Tauri + React implementation; do not reintroduce a webview, Node, Rust or a frontend build step.

## Commands

```bash
go tool mygo dev        # run with live reload
go test ./...           # unit, view (ui.Tester) and real-process tests
go vet ./...
go tool mygo vet .      # MyGo-specific build checks
go build -ldflags "-H=windowsgui" -o build/temino.exe .   # Windows GUI app, no console
go tool mygo build      # exe + NSIS installer in build/windows-amd64/
```

Cross-compile check (both must stay green):

```bash
GOOS=linux  GOARCH=amd64 go build ./...
GOOS=darwin GOARCH=arm64 go build ./...
```

Screenshots without a display: `TEMINO_SHOT=<png path> go test ./internal/app -run TestRenderScreenshot -count=1` writes the main window and the editor modal next to it.

## Conventions

- All app state lives on the UI thread. Background goroutines publish with `win.Update(func(){...})`; never touch `App` fields from a goroutine directly.
- Process events are coalesced by a 32 ms ticker (`App.StartTicker`); the manager only sets an atomic dirty flag.
- Logs are kept twice on purpose: the manager's ring (source of truth, also written to disk) and the window's `[]logRow` (prepared for rendering/filtering). `appendLogs` applies `replaceLast` for `\r` progress lines and trims to 10k.
- Platform code is isolated in `internal/proc` with `_windows.go` / `_other.go` build tags. Any new OS needs those files only.
- Configuration is version 2 (`internal/store`), written atomically with `SetEscapeHTML(false)` so Chinese names and `<`/`&` survive. Never write the old `~/.temino/apps.json`; it is read once by the importer.
- Data lives in `<install dir>\data` when the installer's `portable` marker exists, otherwise `%AppData%\Temino` (dev builds). `--data-dir` and `TEMINO_DATA_DIR` override it; resolve through `store.DefaultRoot` rather than hard-coding a directory. `store.Migrate` copies an existing AppData configuration into a new portable directory on first run.
- The UI uses [Lobe MyGo](https://mygo.lobehub.com) (`github.com/lobehub/lobe-mygo`) on top of MyGo native UI: call `theme.Apply(c)` and read `theme.TokensOf(c)` at the top of the view, and build controls with `action`, `field`, `display`, `feedback`, `layout`, `overlay`, `nav` and `lucide` rather than raw `ui` widgets. Keep colors from the tokens (no hard-coded palette) so light and dark themes both work.
- UI text is Chinese, centralized in the view files. Keep messages short.
- Keep MyGo at the version pinned in `go.mod`; v0.10.0 has no `SplitLimits`/`SplitGap`/`SplitSecond` even though the docs mention them.

## Testing notes

- `internal/proc/manager_windows_test.go` starts real processes (`echo`, `ping`) — it is the best guard for exec/Job Object/log capture regressions.
- View tests use `ui.NewTester`; `TestEmptyStateAndEditor` clicks real buttons by label.
- If `go test` fails with `fork/exec ... Access is denied`, Defender is scanning the freshly built test binary; rerun with `-count=1` after a moment.
