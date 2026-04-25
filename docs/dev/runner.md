# Runner

## RunContext

`RunContext` is the central value passed to every operation. It is constructed
once per CLI invocation by `runner.New()` and threaded through all functions.

```go
// internal/runner/context.go

type RunContext struct {
    Projects   []*project.ResolvedProject
    Params     InvocationParams
    Logger     *slog.Logger
    VCS        vcs.Git
    Resolver   conflict.Resolver
    Dispatcher *plugin.Dispatcher
    Dispatch   func(ctx context.Context, h plugin.Hook, p *project.ResolvedProject) error
}

type InvocationParams struct {
    Verbose         int      // verbosity level (0, 1, 2)
    Filters         []string // regex OR-match on project name
    AlwaysSkip      bool     // --skip
    AlwaysOverwrite bool     // --overwrite
    IncludePlugins  []string // --include-plugins
    ExcludePlugins  []string // --exclude-plugins
    DryRun          bool     // --dry-run
    Safe            bool     // --safe (clean command)
}
```

`Dispatch` is a closure (not an interface method) so it can close over
`dispatcher` and `params.DryRun` without adding those fields to every
function signature.

## Construction

`runner.New(cfg, workdir, params)`:

1. Resolves `workdir` (expands `~/`, falls back to `os.Getwd()`)
2. Calls `config.Walk` to get all `ResolvedProject` entries
3. Applies `project.Filter` (regex OR-match; empty filter matches all)
4. Applies per-project plugin overrides (`applyPluginOverrides`)
5. Creates `plugin.Registry`, registers built-in plugins
6. Creates `plugin.Dispatcher` with global plugins and full registry
7. Builds `RunContext` with `conflict.Select(params.AlwaysSkip, params.AlwaysOverwrite)`
8. Injects `SetResolver` and `SetUpdateFn` into dispatcher

## Operations

### Sync

`runner.SyncProject(ctx, rc, proj)`:

- Fires `HookBeforeSync`
- If `proj.Repository == ""`: creates directory via `os.MkdirAll`
- If directory does not exist: clones via `rc.VCS.Clone`
- If directory exists: checks remote URL matches config
  - Match → skip (already synced)
  - Mismatch → `rc.Resolver.Resolve` → Skip or re-clone (Overwrite deletes dir first)
- Fires `HookAfterSync`

### Update

`runner.UpdateProject(ctx, rc, proj)` returns `(updated bool, err error)`:

- Skips projects with no `Repository`
- Checks `rc.VCS.IsDirty` → if dirty, calls `rc.Resolver.Resolve`
  - Skip → returns `(false, nil)`
  - Overwrite → pull anyway
- Calls `rc.VCS.Pull`; `NoErrAlreadyUpToDate` is treated as success
- Fires `HookAfterUpdate`
- Returns `(true, nil)` if pull ran, `(false, nil)` if skipped

### Check

`runner.CheckProject(ctx, rc, proj)` returns `(dirty bool, err error)`:

- Skips projects with no `Repository`
- Calls `rc.VCS.IsDirty`
- Fires `HookAfterCheck`

### Clean

`runner.CleanProject(ctx, rc, proj)`:

- Fires `HookBeforeClean`
- Calls `fsops.MatchingPaths(proj.Path, proj.TmpPatterns)` to find files/dirs
- If `params.Safe`: prompts via `rc.Resolver.Resolve` before each deletion
- Removes matches via `os.RemoveAll`
- Fires `HookAfterClean`

## Plugin override merging

`applyPluginOverrides(base, include, exclude []string) []string`:

- Builds a set of excluded names
- Iterates `base + include` in order
- Drops duplicates (first occurrence wins) and excluded names
- Returns the merged slice

This means `--include-plugins venv` appends `venv` to the project's list,
and `--exclude-plugins update` removes `update` from it, both without
affecting other projects.
