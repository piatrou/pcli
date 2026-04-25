# Conflict resolution

## Interface

```go
// internal/conflict/resolver.go

type Conflict struct {
    Path    string // project path or relevant path
    Kind    string // short identifier for the conflict type
    Message string // human-readable description
}

type Decision int

const (
    DecisionSkip      Decision = iota // leave as-is, continue
    DecisionOverwrite                 // replace / proceed despite conflict
    DecisionAbort                     // stop with error
)

type Resolver interface {
    Resolve(ctx context.Context, c Conflict) (Decision, error)
}
```

## Implementations

### Policy resolvers (`internal/conflict/policy.go`)

```go
conflict.AlwaysSkip()      // always returns DecisionSkip
conflict.AlwaysOverwrite() // always returns DecisionOverwrite
conflict.AlwaysAbort()     // always returns DecisionAbort
```

Used for CLI flags (`--skip`, `--overwrite`) and in tests.

### Interactive resolver (`internal/conflict/interactive.go`)

Prints the conflict to stdout and presents a survey prompt:

```
Conflict at /path/to/project (kind)
message text
? What should pcli do?  skip / overwrite / abort
```

Default choice is `skip`. Uses `github.com/AlecAivazis/survey/v2`.

### Select (`internal/conflict/select.go`)

```go
conflict.Select(alwaysSkip, alwaysOverwrite bool) Resolver
```

Chooses the resolver based on flags and TTY detection:

| alwaysSkip | alwaysOverwrite | stdout is TTY | result |
|-----------|----------------|---------------|--------|
| true | — | — | `AlwaysSkip()` |
| — | true | — | `AlwaysOverwrite()` |
| false | false | yes | `NewInteractive()` |
| false | false | no | `AlwaysAbort()` |

`Select` is called once in `runner.New()` and injected into `RunContext` and
then into `Dispatcher`.

## Where conflicts are raised

| Location | Kind | Trigger |
|----------|------|---------|
| `runner/sync.go` | `"remote_url"` | Config URL ≠ cloned remote URL |
| `runner/update.go` | `"dirty"` | Worktree has uncommitted changes |
| `runner/clean.go` | `"delete"` | `--safe` flag, one prompt per deletion |
| `plugin/builtin/venv` | `"venv_version"` | System python doesn't match required version |
| `plugin/builtin/venv` | `"venv_version"` | Existing venv's python doesn't match required version |

## Using the resolver in a plugin

```go
func (p *myPlugin) Execute(ctx *plugin.HookContext) error {
    // ctx.Resolver may be nil if no resolver was injected (e.g. tests)
    if ctx.Resolver == nil {
        return fmt.Errorf("conflict: %s", detail)
    }
    decision, err := ctx.Resolver.Resolve(ctx.Ctx, conflict.Conflict{
        Path:    ctx.Project.Path,
        Kind:    "my_conflict_kind",
        Message: detail,
    })
    if err != nil {
        return fmt.Errorf("resolving conflict: %w", err)
    }
    switch decision {
    case conflict.DecisionSkip:
        return nil
    case conflict.DecisionOverwrite:
        // proceed
    default:
        return fmt.Errorf("aborted")
    }
    // ...
}
```

Pass `conflict.AlwaysSkip()` or `conflict.AlwaysOverwrite()` in unit tests
to exercise each path without a TTY.
