# Config

## Schema

```go
// internal/config/schema.go

type Config struct {
    Global   Global
    Projects map[string]*ProjectNode
}

type Global struct {
    Workdir string              // base directory; resolved to abs path, supports ~/
    Project *ProjectParameters  // default spec applied to every project
    Plugins []string            // global plugin list (appended, not replaced)
    Tmp     []string            // global tmp patterns (appended to every project)
    Options map[string]any      // global options (merged into every project)
}

type ProjectNode struct {
    Kind     ProjectKind          // "project" (default) or "directory"
    ProjSpec *ProjectParameters   // set when Kind == project
    DirSpec  map[string]*ProjectNode // set when Kind == directory
}

type ProjectParameters struct {
    Repository string
    Plugins    []string
    Tmp        []string
    Options    map[string]any
}
```

`ProjectNode` uses custom YAML unmarshaling to distinguish leaf projects from
directory containers in the same map. An empty node (`{}`) is valid and
produces a local-only project (no repository).

## Loading

```
config.Discover()     find config file: ./projects.yaml → ~/.config/pcli.yaml
config.Load(path)     parse YAML → *Config
config.Validate(cfg)  check required fields, reject --skip + --overwrite together
```

`Discover` checks `./projects.yaml` first, then `~/.config/pcli.yaml`. The
first file that exists wins. Both paths can be overridden by `--config` (not
yet exposed as a flag, but used in tests via `Load` directly).

## Walk and resolution

`config.Walk(cfg, workdir)` flattens the config tree into `[]*project.ResolvedProject`.

For each leaf `ProjectNode` with `kind: project`, it calls `resolve()`:

```
priority (lowest → highest)
  global.Options
  global.Project.Options
  spec.Options          ← project-level overwrites

priority for slice fields (plugins, tmp)
  global.Plugins / global.Tmp
  global.Project.Plugins / global.Project.Tmp
  spec.Plugins / spec.Tmp

appendUnique() is used: duplicates are silently dropped, order preserved
```

The resolved project path is `filepath.Join(workdir, name)` where `name` is
the dot-joined path of keys leading to the leaf (e.g. `workspace.utils` →
`workdir/workspace/utils`).

## ResolvedProject

```go
// internal/project/project.go

type ResolvedProject struct {
    Name        string         // slash-separated key path, e.g. "workspace/utils"
    Path        string         // absolute filesystem path
    Repository  string         // git remote URL, empty for local-only
    Plugins     []string       // resolved plugin names after overrides
    TmpPatterns []string       // patterns for pcli clean
    Options     map[string]any // merged key-value options consumed by plugins
}
```

## Writing config (add command)

`config.InsertProject(cfg, name, spec)` adds a new leaf to the tree, creating
intermediate directory nodes as needed. `name` is slash-separated
(`"group/project"`). After insertion, `config.Write(path, cfg)` round-trips
the config back to YAML, preserving existing structure via `gopkg.in/yaml.v3`
node manipulation.

## YAML type coercion

Unquoted numeric values in YAML are parsed as `float64` or `int`, not strings.
Plugin options that expect a version string (e.g. `venv_version: 3.14`)
receive `float64(3.14)`. The venv plugin's `optString` helper handles all
numeric types with `fmt.Sprintf("%g", ...)` to recover the string form.
Note: `3.10` unquoted becomes `float64(3.1)`, which formats as `"3.1"` not
`"3.10"`. Always quote version strings in config.
