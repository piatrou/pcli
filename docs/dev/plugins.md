# Plugins

## Plugin interface

```go
// internal/plugin/plugin.go

type Plugin interface {
    Name() string
    Hooks() []Hook
    Execute(ctx *HookContext) error
}
```

A plugin declares which hooks it handles via `Hooks()`. The dispatcher only
calls `Execute` for hooks the plugin has declared.

## Hooks

Ten hooks are defined, fired in this order around each operation:

```
OnStart          once at program start (nil project)
  BeforeSync / AfterSync        per project, sync command
  BeforeUpdate / AfterUpdate    per project, update command
  BeforeCheck / AfterCheck      per project, check command
  BeforeClean / AfterClean      per project, clean command
OnFinish         once at program end (nil project)
```

Global hooks (`OnStart`, `OnFinish`) receive a `nil` project in `HookContext`.

## HookContext

```go
type HookContext struct {
    Ctx      context.Context
    Hook     Hook
    Command  string                  // "sync", "update", "check", "clean"
    Project  *project.ResolvedProject // nil for OnStart / OnFinish
    Logger   *slog.Logger
    DryRun   bool
    Resolver conflict.Resolver       // nil if no resolver was injected
    UpdateFn func(context.Context, *project.ResolvedProject) error
}
```

`UpdateFn` lets the `update` built-in call `runner.UpdateProject` without
importing the runner package (circular import avoidance).

`Resolver` is set by `Dispatcher.SetResolver`; plugins that need user input
call it directly. See [conflict.md](conflict.md).

## Dispatcher

`plugin.Dispatcher` routes hook calls to the correct plugins.

```go
dispatcher := plugin.NewDispatcher(globalPlugins, allPlugins)
dispatcher.SetResolver(rc.Resolver)
dispatcher.SetUpdateFn(fn)

dispatcher.Dispatch(ctx, hook, command, proj, dryRun)
```

- **Global plugins** (e.g. `mac_notify`) are invoked for `OnStart`/`OnFinish`
  with `proj == nil`.
- **Per-project plugins** are resolved by name from the project's `Plugins`
  slice against the registered pool. Unknown names are passed to the
  exec-plugin wrapper (see [external-plugins.md](external-plugins.md)).

## Registry

`plugin.NewRegistry()` holds the built-in plugin pool. Each built-in is
registered via `reg.Register(p)`. The dispatcher receives `reg.AllPlugins()`.

## Built-in plugins

### venv (`internal/plugin/builtin/venv`)

Hooks: `AfterSync`, `AfterClean`

**AfterSync:**

1. Determine `pythonBin` via `findPython(venv_version)`:
   - If `venv_version` is set, try `python3.<major.minor>` first (e.g. `python3.14`)
   - Fall back to `python3`; if it doesn't match, set `mismatch`
2. If `mismatch != ""`: call `ctx.Resolver` → skip or proceed (overwrite)
3. If venv exists: call `venvVersionMismatch()` to check `venv/bin/python3`
   - If mismatch: call `ctx.Resolver` → skip or recreate
4. On recreate: if `pythonBin` is inside the venv directory (activated venv in
   shell), `lookPathExcluding` finds the system python outside it first, then
   removes the venv
5. If venv does not exist (or was just removed): create via
   `pythonBin -m venv <venvPath>`
6. If `requirements.txt` exists: run `venv/bin/pip install -r requirements.txt`

**AfterClean:** removes `<venvPath>` if `venv_clean: true`.

**Options consumed:**

| Key | Type | Default | Description |
|-----|------|---------|-------------|
| `venv_name` | string | `"venv"` | subdirectory name |
| `venv_version` | string | `""` | required Python major.minor |
| `venv_clean` | bool | `false` | remove venv on `pcli clean` |

### update (`internal/plugin/builtin/update`)

Hooks: `AfterSync`

Calls `ctx.UpdateFn(ctx.Ctx, ctx.Project)`, which is wired to
`runner.UpdateProject`. Adding `update` to a project's plugin list causes
`pcli sync` to also pull the latest for that project.

### mac_notify (`internal/plugin/builtin/macnotify`)

Hooks: `OnFinish`

Sends a macOS user notification via `osascript` when the command finishes.
No-op on non-darwin platforms (build constraint). Always active; requires no
config and is not listed in any project's `plugins:`.

## Adding a built-in plugin

1. Create `internal/plugin/builtin/<name>/plugin.go` implementing `plugin.Plugin`
2. Register in `runner.New()`:
   ```go
   reg.Register(myPlugin.New())
   ```
3. If the plugin needs global hooks, add it to the global plugins slice in
   `plugin.NewDispatcher(globalPlugins, ...)`.
4. Write unit tests in `plugin_test.go` using `plugin.HookContext` directly.
