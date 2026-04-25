# Architecture

## Package map

```
cmd/pcli/               binary entry point — calls cli.Execute()
internal/
  cli/                  Cobra command definitions, global flag binding, appState
  runner/               RunContext, Sync/Update/Check/Clean operations
  config/               YAML schema, loading, config tree walking
  project/              ResolvedProject model, project filtering
  plugin/               Plugin interface, Dispatcher, Registry
    builtin/
      venv/             Python venv lifecycle plugin
      update/           Pull-on-sync plugin
      macnotify/        macOS notification plugin (always active, no-op elsewhere)
    exec/               Wrapper that runs external pcli-<name> binaries as plugins
  conflict/             Resolver interface, policy resolvers, interactive resolver
  vcs/                  Git interface + go-git implementation
  fsops/                Filesystem helpers (tmp pattern matching, mkdir)
  logging/              Thin wrapper around log/slog
  version/              Version constant (set at link time by GoReleaser)
test/e2e/               End-to-end tests against a compiled binary
```

## Data flow

```
User invokes pcli <command> [flags]
        │
        ▼
cli.PersistentPreRunE
  config.Discover() → config.Load() → config.Validate()
  stores cfg + params in appState
        │
        ▼
<command>.RunE
  runner.New(cfg, workdir, params)
    config.Walk(cfg, workdir)      →  []*ResolvedProject  (flattened)
    project.Filter(projects, ...)  →  filtered slice
    plugin.NewDispatcher(...)
    dispatcher.SetResolver(rc.Resolver)
    dispatcher.SetUpdateFn(...)
  returns *RunContext
        │
        ▼
iterate rc.Projects
  runner.SyncProject / UpdateProject / CheckProject / CleanProject
    rc.Dispatch(ctx, HookBefore*, project)
      plugin.Execute(HookContext)
    ← core VCS / FS operation →
    rc.Dispatch(ctx, HookAfter*, project)
      plugin.Execute(HookContext)
        │  if conflict
        ▼
    ctx.Resolver.Resolve(ctx, Conflict)
      policy resolver  →  immediate Decision
      interactive       →  survey prompt → Decision
```

## Design decisions

**SSH clones delegate to system git.**  
go-git's SSH transport doesn't forward the SSH agent or honour `~/.ssh/config`. Any URL that starts with `git@` or `ssh://` is handed off to `exec.Command("git", "clone", ...)`, which inherits the parent process's environment and SSH_AUTH_SOCK. HTTPS and local paths go through go-git directly.

**Dispatcher gets its dependencies injected post-construction.**  
`Dispatcher` needs `runner.UpdateProject` (for the `update` plugin) and a `conflict.Resolver`, but both live in the runner package. To avoid a circular import, the runner creates the dispatcher first and then calls `SetUpdateFn` and `SetResolver`. Simple and keeps the import graph acyclic.

**`conflict.Select` fails safe in non-TTY.**  
When stdin is not a terminal and neither `--skip` nor `--overwrite` is set, `Select` returns `AlwaysAbort`. Unattended scripts must opt in to a policy explicitly; they can't accidentally skip conflicts silently.

**Config tree is walked to a flat slice.**  
The YAML config is a recursive tree (`kind: directory` nodes contain child nodes). All runtime operations iterate a flat `[]*ResolvedProject` slice produced by `config.Walk`. The tree is only meaningful to humans writing YAML; the code never traverses it at runtime.

**Plugins resolve their own conflicts.**  
The runner does not catch plugin errors and route them through conflict resolution. Each plugin that needs user input holds a reference to `ctx.Resolver` and calls it directly. This lets plugins formulate the conflict message precisely (e.g. "need python 3.14, got Python 3.12.7") and decide what skip vs overwrite means for their specific operation.
