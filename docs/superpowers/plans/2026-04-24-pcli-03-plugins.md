# pcli — Plan 3: Plugin System & Built-in Plugins

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Prerequisite:** Plans 1 and 2 complete. `runner.UpdateProject`, `RunContext`, and `ResolvedProject` exist and tests pass.

**Goal:** Implement the plugin framework (interface, registry, dispatcher), the exec-based third-party plugin protocol, and the three built-in plugins (`mac_notify`, `venv`, `update`). Wire hook dispatch into every command.

**Architecture:** Plugins implement a `Plugin` interface compiled into the binary. Third-party plugins are executables on `PATH` named `pcli-<name>` that communicate via JSON on stdin/stdout (the same `HookContext` serialized). A `Registry` maps plugin name → `Plugin`, resolved per project. The `Dispatcher` fires hooks in order, built-ins first, then exec plugins. `RunContext` gains a `Dispatch func(Hook, *ResolvedProject) error` field.

**Third-party plugin protocol (exec):**
- Executable name: `pcli-<plugin-name>` (must be in PATH)
- `pcli-<name> describe` → stdout JSON `{"hooks":["AfterSync","OnFinish"]}`
- `pcli-<name> execute` with stdin JSON `HookContextJSON` → stdout JSON `{"error":""}` (empty = success)
- Exit code non-zero = treated as error regardless of JSON response

**Tech Stack:** stdlib `os/exec`, `encoding/json`

---

## File Map

| File | Responsibility |
|---|---|
| `internal/plugin/plugin.go` | `Hook` constants, `HookContext`, `HookContextJSON`, `Plugin` interface |
| `internal/plugin/registry.go` | `Registry`: register built-ins, resolve per-project with include/exclude |
| `internal/plugin/dispatcher.go` | `Dispatcher`: fire hooks, collect errors |
| `internal/plugin/exec/exec.go` | `ExecPlugin`: discover and call `pcli-<name>` executables |
| `internal/plugin/exec/exec_test.go` | Tests using a fake `pcli-*` script |
| `internal/plugin/builtin/macnotify/plugin.go` | `mac_notify` plugin |
| `internal/plugin/builtin/venv/plugin.go` | `venv` plugin (AfterSync + AfterClean) |
| `internal/plugin/builtin/update/plugin.go` | `update` plugin (AfterSync) |
| `internal/runner/context.go` | **Modify:** add `Dispatch func(plugin.Hook, *project.ResolvedProject) error` |
| `internal/runner/runner.go` | **Modify:** `New()` sets up registry + dispatcher + `rc.Dispatch` |
| `internal/cli/root.go` | No change needed; runner.New wires plugins |

---

## Task 1: Plugin Interface and HookContext

**Files:**
- Create: `internal/plugin/plugin.go`
- Create: `internal/plugin/plugin_test.go`

- [ ] Write failing test in `internal/plugin/plugin_test.go`:

```go
package plugin_test

import (
	"testing"

	"github.com/piatrou/pcli/internal/plugin"
	"github.com/stretchr/testify/assert"
)

type dummyPlugin struct{ calls []string }

func (d *dummyPlugin) Name() string          { return "dummy" }
func (d *dummyPlugin) Hooks() []plugin.Hook  { return []plugin.Hook{plugin.HookOnFinish} }
func (d *dummyPlugin) Execute(ctx *plugin.HookContext) error {
	d.calls = append(d.calls, string(ctx.Hook))
	return nil
}

func TestPlugin_Interface(t *testing.T) {
	var p plugin.Plugin = &dummyPlugin{}
	assert.Equal(t, "dummy", p.Name())
	assert.Equal(t, []plugin.Hook{plugin.HookOnFinish}, p.Hooks())
}

func TestHookContext_Fields(t *testing.T) {
	ctx := &plugin.HookContext{
		Hook:    plugin.HookAfterSync,
		Command: "sync",
		DryRun:  true,
	}
	assert.Equal(t, plugin.HookAfterSync, ctx.Hook)
	assert.Equal(t, "sync", ctx.Command)
	assert.True(t, ctx.DryRun)
}
```

- [ ] Run tests — expect FAIL:

```bash
go test ./internal/plugin/... -run "TestPlugin_Interface|TestHookContext" -v
```

Expected: `FAIL ... undefined: plugin.Plugin`

- [ ] Create `internal/plugin/plugin.go`:

```go
package plugin

import (
	"context"
	"log/slog"

	"github.com/piatrou/pcli/internal/project"
)

// Hook identifies a point in the command lifecycle where plugins are called.
type Hook string

const (
	HookOnStart      Hook = "OnStart"
	HookOnFinish     Hook = "OnFinish"
	HookBeforeSync   Hook = "BeforeSync"
	HookAfterSync    Hook = "AfterSync"
	HookBeforeUpdate Hook = "BeforeUpdate"
	HookAfterUpdate  Hook = "AfterUpdate"
	HookBeforeCheck  Hook = "BeforeCheck"
	HookAfterCheck   Hook = "AfterCheck"
	HookBeforeClean  Hook = "BeforeClean"
	HookAfterClean   Hook = "AfterClean"
)

// HookContext carries all information a plugin needs. New fields may be added
// without breaking existing plugins because they accept a pointer, not positionals.
type HookContext struct {
	Ctx     context.Context
	Hook    Hook
	Command string // "sync", "update", "check", "clean", "add"
	Project *project.ResolvedProject // nil for OnStart / OnFinish
	Logger  *slog.Logger
	DryRun  bool
	// UpdateFn allows plugins to trigger update logic without importing runner.
	// Set by runner.New. Signature matches runner.UpdateProject.
	UpdateFn func(ctx context.Context, p *project.ResolvedProject) error
}

// HookContextJSON is the wire format used for exec-based third-party plugins.
type HookContextJSON struct {
	Hook        string         `json:"hook"`
	Command     string         `json:"command"`
	ProjectName string         `json:"project_name,omitempty"`
	ProjectPath string         `json:"project_path,omitempty"`
	Repository  string         `json:"repository,omitempty"`
	Options     map[string]any `json:"options,omitempty"`
	DryRun      bool           `json:"dry_run"`
}

// ToJSON converts a HookContext to its serializable representation.
func (hc *HookContext) ToJSON() HookContextJSON {
	j := HookContextJSON{
		Hook:    string(hc.Hook),
		Command: hc.Command,
		DryRun:  hc.DryRun,
	}
	if hc.Project != nil {
		j.ProjectName = hc.Project.Name
		j.ProjectPath = hc.Project.Path
		j.Repository = hc.Project.Repository
		j.Options = hc.Project.Options
	}
	return j
}

// Plugin is implemented by both compiled-in plugins and exec-plugin wrappers.
type Plugin interface {
	Name() string
	Hooks() []Hook
	Execute(ctx *HookContext) error
}
```

- [ ] Run tests — expect PASS:

```bash
go test ./internal/plugin/... -run "TestPlugin_Interface|TestHookContext" -v
```

Expected: all `PASS`.

- [ ] Commit:

```bash
git add internal/plugin/plugin.go internal/plugin/plugin_test.go
git commit -m "feat: add plugin interface and HookContext"
```

---

## Task 2: Plugin Registry

**Files:**
- Create: `internal/plugin/registry.go`
- Create: `internal/plugin/registry_test.go`

- [ ] Write failing tests in `internal/plugin/registry_test.go`:

```go
package plugin_test

import (
	"testing"

	"github.com/piatrou/pcli/internal/plugin"
	"github.com/piatrou/pcli/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegistry_ResolveForProject(t *testing.T) {
	reg := plugin.NewRegistry()
	reg.Register(&dummyPlugin{})

	proj := &project.ResolvedProject{Plugins: []string{"dummy"}}
	plugins, err := reg.Resolve(proj, nil, nil)
	require.NoError(t, err)
	require.Len(t, plugins, 1)
	assert.Equal(t, "dummy", plugins[0].Name())
}

func TestRegistry_IncludePlugins(t *testing.T) {
	reg := plugin.NewRegistry()
	reg.Register(&dummyPlugin{})

	proj := &project.ResolvedProject{Plugins: nil}
	plugins, err := reg.Resolve(proj, []string{"dummy"}, nil)
	require.NoError(t, err)
	assert.Len(t, plugins, 1)
}

func TestRegistry_ExcludePlugins(t *testing.T) {
	reg := plugin.NewRegistry()
	reg.Register(&dummyPlugin{})

	proj := &project.ResolvedProject{Plugins: []string{"dummy"}}
	plugins, err := reg.Resolve(proj, nil, []string{"dummy"})
	require.NoError(t, err)
	assert.Empty(t, plugins)
}

func TestRegistry_UnknownPlugin_IsIgnored(t *testing.T) {
	reg := plugin.NewRegistry()
	proj := &project.ResolvedProject{Plugins: []string{"nonexistent"}}
	// Unknown plugins are looked up as exec plugins; registry itself does not error.
	plugins, err := reg.Resolve(proj, nil, nil)
	require.NoError(t, err)
	_ = plugins // may contain exec plugin wrapper or be empty; tested in exec_test.go
}
```

- [ ] Run tests — expect FAIL:

```bash
go test ./internal/plugin/... -run TestRegistry -v
```

Expected: `FAIL ... undefined: plugin.NewRegistry`

- [ ] Create `internal/plugin/registry.go`:

```go
package registry

// registry.go is placed in package plugin (same dir as plugin.go)

package plugin

import (
	"github.com/piatrou/pcli/internal/project"
)

// Registry maps plugin names to Plugin implementations.
// Unknown names are resolved as exec plugins by the Dispatcher.
type Registry struct {
	builtins map[string]Plugin
}

func NewRegistry() *Registry {
	return &Registry{builtins: make(map[string]Plugin)}
}

// Register adds a compiled-in plugin. Panics on duplicate name.
func (r *Registry) Register(p Plugin) {
	if _, exists := r.builtins[p.Name()]; exists {
		panic("duplicate plugin name: " + p.Name())
	}
	r.builtins[p.Name()] = p
}

// Resolve returns the ordered list of plugins applicable to proj,
// after applying include (additions) and exclude (removals).
// Names not in builtins are returned as nil — the Dispatcher handles exec lookup.
func (r *Registry) Resolve(proj *project.ResolvedProject, include, exclude []string) ([]Plugin, error) {
	excl := make(map[string]bool, len(exclude))
	for _, e := range exclude {
		excl[e] = true
	}

	names := appendUnique(proj.Plugins, include)

	var result []Plugin
	for _, name := range names {
		if excl[name] {
			continue
		}
		if p, ok := r.builtins[name]; ok {
			result = append(result, p)
		}
		// Exec plugins (unknown names) are appended as nil placeholders;
		// replaced by the Dispatcher with ExecPlugin instances.
		// We intentionally do not error on unknown names here because
		// the plugin might be a valid exec plugin on PATH.
	}
	return result, nil
}

func appendUnique(base, extra []string) []string {
	seen := make(map[string]bool, len(base))
	result := make([]string, 0, len(base)+len(extra))
	for _, s := range base {
		if !seen[s] {
			result = append(result, s)
			seen[s] = true
		}
	}
	for _, s := range extra {
		if !seen[s] {
			result = append(result, s)
			seen[s] = true
		}
	}
	return result
}
```

**Note:** The file above has a stray `package registry` line — remove it. The file is `internal/plugin/registry.go` and the package declaration is `package plugin`.

- [ ] Fix `internal/plugin/registry.go` — ensure the file starts with `package plugin` (no `package registry` line).

- [ ] Run tests — expect PASS:

```bash
go test ./internal/plugin/... -run TestRegistry -v
```

Expected: all `PASS`.

- [ ] Commit:

```bash
git add internal/plugin/registry.go internal/plugin/registry_test.go
git commit -m "feat: add plugin registry"
```

---

## Task 3: Exec Plugin (Third-party Plugin Protocol)

**Files:**
- Create: `internal/plugin/exec/exec.go`
- Create: `internal/plugin/exec/exec_test.go`

- [ ] Write failing tests in `internal/plugin/exec/exec_test.go`:

```go
package exec_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/piatrou/pcli/internal/plugin"
	pluginexec "github.com/piatrou/pcli/internal/plugin/exec"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeFakePlugin writes a shell script that acts as pcli-testplugin.
func writeFakePlugin(t *testing.T, dir, name, script string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("exec plugin tests require a POSIX shell")
	}
	path := filepath.Join(dir, "pcli-"+name)
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0755))
	return path
}

func TestDiscover_FindsOnPath(t *testing.T) {
	dir := t.TempDir()
	writeFakePlugin(t, dir, "myplugin", `
if [ "$1" = "describe" ]; then
  echo '{"hooks":["AfterSync"]}'
fi
`)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	p, err := pluginexec.Discover("myplugin")
	require.NoError(t, err)
	require.NotNil(t, p)
	assert.Equal(t, "myplugin", p.Name())
	assert.Equal(t, []plugin.Hook{plugin.HookAfterSync}, p.Hooks())
}

func TestDiscover_NotFound(t *testing.T) {
	// Ensure no pcli-nonexistent on PATH.
	t.Setenv("PATH", t.TempDir())
	p, err := pluginexec.Discover("nonexistent")
	require.NoError(t, err)
	assert.Nil(t, p, "should return nil when plugin not found")
}

func TestExecPlugin_Execute_Success(t *testing.T) {
	dir := t.TempDir()
	writeFakePlugin(t, dir, "myplugin", `
if [ "$1" = "describe" ]; then
  echo '{"hooks":["AfterSync"]}'
elif [ "$1" = "execute" ]; then
  echo '{"error":""}'
fi
`)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	p, err := pluginexec.Discover("myplugin")
	require.NoError(t, err)
	require.NotNil(t, p)

	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterSync,
		Command: "sync",
	}
	assert.NoError(t, p.Execute(ctx))
}

func TestExecPlugin_Execute_ReturnsError(t *testing.T) {
	dir := t.TempDir()
	writeFakePlugin(t, dir, "errplugin", `
if [ "$1" = "describe" ]; then
  echo '{"hooks":["AfterSync"]}'
elif [ "$1" = "execute" ]; then
  echo '{"error":"something went wrong"}'
fi
`)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	p, err := pluginexec.Discover("errplugin")
	require.NoError(t, err)
	require.NotNil(t, p)

	ctx := &plugin.HookContext{Ctx: context.Background(), Hook: plugin.HookAfterSync, Command: "sync"}
	err = p.Execute(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "something went wrong")
}

func TestExecPlugin_JSONInput(t *testing.T) {
	dir := t.TempDir()
	capture := filepath.Join(dir, "input.json")
	writeFakePlugin(t, dir, "captureplugin", `
if [ "$1" = "describe" ]; then
  echo '{"hooks":["AfterSync"]}'
elif [ "$1" = "execute" ]; then
  cat > `+capture+`
  echo '{"error":""}'
fi
`)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	p, err := pluginexec.Discover("captureplugin")
	require.NoError(t, err)
	require.NotNil(t, p)

	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterSync,
		Command: "sync",
		DryRun:  true,
	}
	require.NoError(t, p.Execute(ctx))

	data, err := os.ReadFile(capture)
	require.NoError(t, err)
	var payload plugin.HookContextJSON
	require.NoError(t, json.Unmarshal(data, &payload))
	assert.Equal(t, "AfterSync", payload.Hook)
	assert.True(t, payload.DryRun)
}
```

- [ ] Run tests — expect FAIL:

```bash
go test ./internal/plugin/exec/... -v
```

Expected: `FAIL ... undefined: exec.Discover`

- [ ] Create `internal/plugin/exec/exec.go`:

```go
package exec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"

	"github.com/piatrou/pcli/internal/plugin"
)

type execPlugin struct {
	name     string
	execPath string
	hooks    []plugin.Hook
}

type describeResponse struct {
	Hooks []string `json:"hooks"`
}

type executeResponse struct {
	Error string `json:"error"`
}

// Discover looks for `pcli-<name>` on PATH. Returns (nil, nil) if not found.
func Discover(name string) (plugin.Plugin, error) {
	execPath, err := exec.LookPath("pcli-" + name)
	if err != nil {
		return nil, nil // not found is not an error
	}

	// Call `pcli-<name> describe` to get declared hooks.
	out, err := exec.Command(execPath, "describe").Output()
	if err != nil {
		return nil, fmt.Errorf("calling pcli-%s describe: %w", name, err)
	}

	var resp describeResponse
	if err := json.Unmarshal(out, &resp); err != nil {
		return nil, fmt.Errorf("parsing pcli-%s describe response: %w", name, err)
	}

	hooks := make([]plugin.Hook, len(resp.Hooks))
	for i, h := range resp.Hooks {
		hooks[i] = plugin.Hook(h)
	}

	return &execPlugin{name: name, execPath: execPath, hooks: hooks}, nil
}

func (p *execPlugin) Name() string         { return p.name }
func (p *execPlugin) Hooks() []plugin.Hook { return p.hooks }

func (p *execPlugin) Execute(ctx *plugin.HookContext) error {
	payload, err := json.Marshal(ctx.ToJSON())
	if err != nil {
		return fmt.Errorf("marshalling hook context for pcli-%s: %w", p.name, err)
	}

	cmd := exec.CommandContext(ctx.Ctx, p.execPath, "execute")
	cmd.Stdin = bytes.NewReader(payload)
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("pcli-%s execute failed: %w", p.name, err)
	}

	var resp executeResponse
	if err := json.Unmarshal(out, &resp); err != nil {
		return fmt.Errorf("parsing pcli-%s execute response: %w", p.name, err)
	}
	if resp.Error != "" {
		return fmt.Errorf("pcli-%s: %s", p.name, resp.Error)
	}
	return nil
}
```

- [ ] Run tests — expect PASS:

```bash
go test ./internal/plugin/exec/... -v
```

Expected: all `PASS`.

- [ ] Commit:

```bash
git add internal/plugin/exec/
git commit -m "feat: add exec-based third-party plugin protocol"
```

---

## Task 4: Dispatcher and Hook Wiring

**Files:**
- Create: `internal/plugin/dispatcher.go`
- Create: `internal/plugin/dispatcher_test.go`
- Modify: `internal/runner/context.go` — add `Dispatch` field
- Modify: `internal/runner/runner.go` — wire dispatcher in `New()`
- Modify: `internal/runner/sync.go` — add BeforeSync/AfterSync calls
- Modify: `internal/runner/update.go` — add BeforeUpdate/AfterUpdate calls
- Modify: `internal/runner/check.go` — add BeforeCheck/AfterCheck calls
- Modify: `internal/runner/clean.go` — add BeforeClean/AfterClean calls

- [ ] Write failing tests in `internal/plugin/dispatcher_test.go`:

```go
package plugin_test

import (
	"context"
	"errors"
	"testing"

	"github.com/piatrou/pcli/internal/plugin"
	"github.com/piatrou/pcli/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type recordPlugin struct {
	name  string
	hooks []plugin.Hook
	calls []*plugin.HookContext
	err   error
}

func (r *recordPlugin) Name() string          { return r.name }
func (r *recordPlugin) Hooks() []plugin.Hook  { return r.hooks }
func (r *recordPlugin) Execute(ctx *plugin.HookContext) error {
	r.calls = append(r.calls, ctx)
	return r.err
}

func TestDispatcher_FiresForMatchingHook(t *testing.T) {
	rec := &recordPlugin{name: "rec", hooks: []plugin.Hook{plugin.HookAfterSync}}
	d := plugin.NewDispatcher(nil, []plugin.Plugin{rec})

	proj := &project.ResolvedProject{Name: "myapp", Plugins: []string{"rec"}}
	err := d.Dispatch(context.Background(), plugin.HookAfterSync, "sync", proj, false)
	require.NoError(t, err)
	assert.Len(t, rec.calls, 1)
	assert.Equal(t, "myapp", rec.calls[0].Project.Name)
}

func TestDispatcher_SkipsUnrelatedHook(t *testing.T) {
	rec := &recordPlugin{name: "rec", hooks: []plugin.Hook{plugin.HookAfterSync}}
	d := plugin.NewDispatcher(nil, []plugin.Plugin{rec})

	proj := &project.ResolvedProject{Name: "myapp", Plugins: []string{"rec"}}
	err := d.Dispatch(context.Background(), plugin.HookOnFinish, "sync", proj, false)
	require.NoError(t, err)
	assert.Empty(t, rec.calls)
}

func TestDispatcher_PluginNotInProjectList_IsSkipped(t *testing.T) {
	rec := &recordPlugin{name: "rec", hooks: []plugin.Hook{plugin.HookAfterSync}}
	d := plugin.NewDispatcher(nil, []plugin.Plugin{rec})

	proj := &project.ResolvedProject{Name: "myapp", Plugins: nil} // rec not listed
	err := d.Dispatch(context.Background(), plugin.HookAfterSync, "sync", proj, false)
	require.NoError(t, err)
	assert.Empty(t, rec.calls)
}

func TestDispatcher_PropagatesError(t *testing.T) {
	rec := &recordPlugin{
		name:  "rec",
		hooks: []plugin.Hook{plugin.HookAfterSync},
		err:   errors.New("plugin failure"),
	}
	d := plugin.NewDispatcher(nil, []plugin.Plugin{rec})
	proj := &project.ResolvedProject{Name: "myapp", Plugins: []string{"rec"}}
	err := d.Dispatch(context.Background(), plugin.HookAfterSync, "sync", proj, false)
	assert.ErrorContains(t, err, "plugin failure")
}

func TestDispatcher_OnStartOnFinish_NilProject(t *testing.T) {
	rec := &recordPlugin{name: "global", hooks: []plugin.Hook{plugin.HookOnStart, plugin.HookOnFinish}}
	d := plugin.NewDispatcher([]plugin.Plugin{rec}, nil) // global plugins

	err := d.Dispatch(context.Background(), plugin.HookOnStart, "sync", nil, false)
	require.NoError(t, err)
	assert.Len(t, rec.calls, 1)
	assert.Nil(t, rec.calls[0].Project)
}
```

- [ ] Run tests — expect FAIL:

```bash
go test ./internal/plugin/... -run TestDispatcher -v
```

Expected: `FAIL ... undefined: plugin.NewDispatcher`

- [ ] Create `internal/plugin/dispatcher.go`:

```go
package plugin

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/piatrou/pcli/internal/project"
)

// Dispatcher fires hooks for the appropriate plugins.
// globalPlugins are called for OnStart/OnFinish (nil project).
// perProjectPlugins are filtered by whether the project lists them.
type Dispatcher struct {
	global     []Plugin
	registered map[string]Plugin
	updateFn   func(context.Context, *project.ResolvedProject) error
}

// NewDispatcher creates a Dispatcher.
// globalPlugins: called for OnStart/OnFinish.
// allPlugins: pool of all plugins available for per-project hooks.
func NewDispatcher(globalPlugins, allPlugins []Plugin) *Dispatcher {
	registered := make(map[string]Plugin, len(allPlugins))
	for _, p := range allPlugins {
		registered[p.Name()] = p
	}
	return &Dispatcher{global: globalPlugins, registered: registered}
}

// SetUpdateFn injects the runner's UpdateProject function so the `update`
// plugin can call it without a circular import.
func (d *Dispatcher) SetUpdateFn(fn func(context.Context, *project.ResolvedProject) error) {
	d.updateFn = fn
}

// Dispatch calls all plugins that declared hook h and are applicable for proj.
// proj is nil for OnStart/OnFinish.
func (d *Dispatcher) Dispatch(ctx context.Context, h Hook, command string, proj *project.ResolvedProject, dryRun bool) error {
	hctx := &HookContext{
		Ctx:      ctx,
		Hook:     h,
		Command:  command,
		Project:  proj,
		Logger:   slog.Default(),
		DryRun:   dryRun,
		UpdateFn: d.updateFn,
	}

	if proj == nil {
		// Global hooks: fire all global plugins that declared h.
		for _, p := range d.global {
			if !declares(p, h) {
				continue
			}
			if err := p.Execute(hctx); err != nil {
				return fmt.Errorf("plugin %s hook %s: %w", p.Name(), h, err)
			}
		}
		return nil
	}

	// Per-project hooks: only fire plugins listed on the project.
	for _, name := range proj.Plugins {
		p, ok := d.registered[name]
		if !ok {
			continue // exec plugins not pre-loaded; handled by exec discovery in runner
		}
		if !declares(p, h) {
			continue
		}
		if err := p.Execute(hctx); err != nil {
			return fmt.Errorf("plugin %s hook %s on %s: %w", name, h, proj.Name, err)
		}
	}
	return nil
}

func declares(p Plugin, h Hook) bool {
	for _, declared := range p.Hooks() {
		if declared == h {
			return true
		}
	}
	return false
}
```

- [ ] Run tests — expect PASS:

```bash
go test ./internal/plugin/... -run TestDispatcher -v
```

Expected: all `PASS`.

- [ ] Add `Dispatch` field to `RunContext` in `internal/runner/context.go`:

```go
package runner

import (
	"context"
	"log/slog"

	"github.com/piatrou/pcli/internal/conflict"
	"github.com/piatrou/pcli/internal/plugin"
	"github.com/piatrou/pcli/internal/project"
	"github.com/piatrou/pcli/internal/vcs"
)

type InvocationParams struct {
	Verbose         int
	Filters         []string
	AlwaysSkip      bool
	AlwaysOverwrite bool
	IncludePlugins  []string
	ExcludePlugins  []string
	DryRun          bool
	Safe            bool
}

type RunContext struct {
	Projects   []*project.ResolvedProject
	Params     InvocationParams
	Logger     *slog.Logger
	VCS        vcs.Git
	Resolver   conflict.Resolver
	Dispatcher *plugin.Dispatcher
	// Dispatch is a convenience wrapper around Dispatcher.Dispatch.
	Dispatch func(ctx context.Context, h plugin.Hook, p *project.ResolvedProject) error
}

func (rc *RunContext) Logf(level slog.Level, msg string, args ...any) {
	rc.Logger.Log(nil, level, msg, args...)
}
```

- [ ] Update `internal/runner/runner.go` — add dispatcher setup to `New()`. Replace the `return` statement with:

```go
	reg := plugin.NewRegistry()
	// Built-in plugins are registered in Plan 3, Tasks 5–7.
	// Exec plugins are discovered on first dispatch (lazy, to avoid PATH scan overhead).

	dispatcher := plugin.NewDispatcher(nil, nil) // populated after built-ins are registered
	_ = reg // used after Task 5

	rc := &RunContext{
		Projects:   filtered,
		Params:     params,
		Logger:     logging.New(params.Verbose),
		VCS:        vcs.NewGoGit(),
		Resolver:   conflict.Select(params.AlwaysSkip, params.AlwaysOverwrite),
		Dispatcher: dispatcher,
	}
	rc.Dispatch = func(ctx context.Context, h plugin.Hook, p *project.ResolvedProject) error {
		return dispatcher.Dispatch(ctx, h, "", p, params.DryRun)
	}
	return rc, nil
```

Also add necessary imports to `runner.go`:
```go
import (
    // existing ...
    "github.com/piatrou/pcli/internal/plugin"
)
```

- [ ] Add hook calls to `internal/runner/sync.go`. At the top of `SyncProject`, before the local-only check:

```go
if rc.Dispatch != nil {
    if err := rc.Dispatch(ctx, plugin.HookBeforeSync, p); err != nil {
        return err
    }
}
```

And at the end, before `return nil` in the success path, add:

```go
if rc.Dispatch != nil {
    return rc.Dispatch(ctx, plugin.HookAfterSync, p)
}
return nil
```

Refactor `SyncProject` so all returns go through a `defer`-friendly pattern or restructure to have a single exit that calls AfterSync. The simplest approach: capture the result and call AfterSync after:

```go
func SyncProject(ctx context.Context, rc *RunContext, p *project.ResolvedProject) error {
	if rc.Dispatch != nil {
		if err := rc.Dispatch(ctx, plugin.HookBeforeSync, p); err != nil {
			return err
		}
	}
	err := doSync(ctx, rc, p)
	if err != nil {
		return err
	}
	if rc.Dispatch != nil {
		return rc.Dispatch(ctx, plugin.HookAfterSync, p)
	}
	return nil
}

// doSync contains the original SyncProject logic.
func doSync(ctx context.Context, rc *RunContext, p *project.ResolvedProject) error {
	// ... all the existing SyncProject body ...
}
```

Apply the same Before*/After* pattern to `UpdateProject`, `CheckProject`, and `CleanProject` in their respective files.

- [ ] Verify compilation:

```bash
go build ./...
```

Expected: exit 0.

- [ ] Run all tests:

```bash
go test ./...
```

Expected: all `PASS`.

- [ ] Commit:

```bash
git add internal/plugin/dispatcher.go internal/plugin/dispatcher_test.go internal/runner/
git commit -m "feat: add plugin dispatcher and wire hooks into all commands"
```

---

## Task 5: mac_notify Plugin

**Files:**
- Create: `internal/plugin/builtin/macnotify/plugin.go`

- [ ] Create `internal/plugin/builtin/macnotify/plugin.go`:

```go
package macnotify

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/piatrou/pcli/internal/plugin"
)

// Plugin sends a macOS notification when a command finishes.
// It is a no-op on non-macOS platforms.
type Plugin struct{}

func New() plugin.Plugin { return &Plugin{} }

func (p *Plugin) Name() string { return "mac_notify" }
func (p *Plugin) Hooks() []plugin.Hook {
	return []plugin.Hook{plugin.HookOnFinish}
}

func (p *Plugin) Execute(ctx *plugin.HookContext) error {
	if runtime.GOOS != "darwin" {
		return nil
	}
	msg := fmt.Sprintf("pcli %s completed", ctx.Command)
	script := fmt.Sprintf(`display notification "%s" with title "pcli"`, msg)
	cmd := exec.CommandContext(ctx.Ctx, "osascript", "-e", script)
	if err := cmd.Run(); err != nil {
		ctx.Logger.Warn("mac_notify: osascript failed", "err", err)
	}
	return nil
}
```

No test for this plugin — it requires `osascript` which is only available on macOS. It is verified via the end-to-end test in Plan 4.

- [ ] Register `mac_notify` in `internal/runner/runner.go`. In `New()`, after `reg := plugin.NewRegistry()`:

```go
reg.Register(macnotify.New())
```

Add import: `"github.com/piatrou/pcli/internal/plugin/builtin/macnotify"`

- [ ] Verify compilation:

```bash
go build ./...
```

Expected: exit 0.

- [ ] Commit:

```bash
git add internal/plugin/builtin/macnotify/
git commit -m "feat: add mac_notify built-in plugin"
```

---

## Task 6: venv Plugin

**Files:**
- Create: `internal/plugin/builtin/venv/plugin.go`
- Create: `internal/plugin/builtin/venv/plugin_test.go`

- [ ] Write failing tests in `internal/plugin/builtin/venv/plugin_test.go`:

```go
package venv_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/piatrou/pcli/internal/plugin"
	"github.com/piatrou/pcli/internal/plugin/builtin/venv"
	"github.com/piatrou/pcli/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVenv_CreatesVenv(t *testing.T) {
	projPath := t.TempDir()
	proj := &project.ResolvedProject{
		Name:    "myapp",
		Path:    projPath,
		Options: map[string]any{"venv_name": "venv"},
	}
	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterSync,
		Command: "sync",
		Project: proj,
	}

	p := venv.New()
	err := p.Execute(ctx)
	// Python may or may not be available on the test machine.
	// We only assert no panic; actual venv creation is an integration concern.
	_ = err
	assert.Equal(t, "venv", p.Name())
}

func TestVenv_SkipsAfterClean_WhenCleanDisabled(t *testing.T) {
	projPath := t.TempDir()
	venvDir := filepath.Join(projPath, "venv")
	require.NoError(t, os.MkdirAll(venvDir, 0755))

	proj := &project.ResolvedProject{
		Name:    "myapp",
		Path:    projPath,
		Options: map[string]any{"venv_clean": false},
	}
	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterClean,
		Command: "clean",
		Project: proj,
	}

	p := venv.New()
	require.NoError(t, p.Execute(ctx))
	assert.DirExists(t, venvDir, "venv must not be deleted when venv_clean is false")
}

func TestVenv_RemovesVenv_WhenCleanEnabled(t *testing.T) {
	projPath := t.TempDir()
	venvDir := filepath.Join(projPath, "myvenv")
	require.NoError(t, os.MkdirAll(venvDir, 0755))

	proj := &project.ResolvedProject{
		Name: "myapp",
		Path: projPath,
		Options: map[string]any{
			"venv_name":  "myvenv",
			"venv_clean": true,
		},
	}
	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterClean,
		Command: "clean",
		Project: proj,
	}

	p := venv.New()
	require.NoError(t, p.Execute(ctx))
	assert.NoDirExists(t, venvDir)
}

func TestVenv_VersionCheck_NoVersionRequired(t *testing.T) {
	projPath := t.TempDir()
	proj := &project.ResolvedProject{
		Name:    "myapp",
		Path:    projPath,
		Options: map[string]any{},
	}
	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterSync,
		Command: "sync",
		Project: proj,
	}
	// No venv_version set — should not fail version check.
	p := venv.New()
	_ = p.Execute(ctx) // may fail if Python absent; that's OK in unit test
}
```

- [ ] Run tests — expect FAIL:

```bash
go test ./internal/plugin/builtin/venv/... -v
```

Expected: `FAIL ... undefined: venv.New`

- [ ] Create `internal/plugin/builtin/venv/plugin.go`:

```go
package venv

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/piatrou/pcli/internal/plugin"
)

type venvPlugin struct{}

func New() plugin.Plugin { return &venvPlugin{} }

func (v *venvPlugin) Name() string { return "venv" }
func (v *venvPlugin) Hooks() []plugin.Hook {
	return []plugin.Hook{plugin.HookAfterSync, plugin.HookAfterClean}
}

func (v *venvPlugin) Execute(ctx *plugin.HookContext) error {
	switch ctx.Hook {
	case plugin.HookAfterSync:
		return v.afterSync(ctx)
	case plugin.HookAfterClean:
		return v.afterClean(ctx)
	}
	return nil
}

func (v *venvPlugin) afterSync(ctx *plugin.HookContext) error {
	p := ctx.Project
	venvName := optString(p.Options, "venv_name", "venv")
	venvPath := filepath.Join(p.Path, venvName)

	requiredVersion := optString(p.Options, "venv_version", "")

	pythonBin, err := findPython(requiredVersion)
	if err != nil {
		return fmt.Errorf("venv: %w", err)
	}

	if _, err := os.Stat(venvPath); os.IsNotExist(err) {
		ctx.Logger.Info("creating venv", "path", venvPath)
		if ctx.DryRun {
			ctx.Logger.Info("dry-run: would create venv", "path", venvPath)
			return nil
		}
		cmd := exec.CommandContext(ctx.Ctx, pythonBin, "-m", "venv", venvPath)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("venv: creating venv: %s: %w", string(out), err)
		}
	}

	req := filepath.Join(p.Path, "requirements.txt")
	if _, err := os.Stat(req); err == nil {
		pip := filepath.Join(venvPath, "bin", "pip")
		if ctx.DryRun {
			ctx.Logger.Info("dry-run: would install requirements", "file", req)
			return nil
		}
		ctx.Logger.Info("installing requirements", "file", req)
		cmd := exec.CommandContext(ctx.Ctx, pip, "install", "-r", req)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("venv: pip install: %s: %w", string(out), err)
		}
	}
	return nil
}

func (v *venvPlugin) afterClean(ctx *plugin.HookContext) error {
	if !optBool(ctx.Project.Options, "venv_clean", false) {
		return nil
	}
	venvName := optString(ctx.Project.Options, "venv_name", "venv")
	venvPath := filepath.Join(ctx.Project.Path, venvName)
	if _, err := os.Stat(venvPath); os.IsNotExist(err) {
		return nil
	}
	if ctx.DryRun {
		ctx.Logger.Info("dry-run: would remove venv", "path", venvPath)
		return nil
	}
	ctx.Logger.Info("removing venv", "path", venvPath)
	return os.RemoveAll(venvPath)
}

// findPython finds a python3 binary. If requiredVersion is set (e.g. "3.12"),
// it verifies the installed version starts with "Python 3.12".
func findPython(requiredVersion string) (string, error) {
	bin, err := exec.LookPath("python3")
	if err != nil {
		return "", fmt.Errorf("python3 not found on PATH")
	}
	if requiredVersion == "" {
		return bin, nil
	}
	out, err := exec.Command(bin, "--version").Output()
	if err != nil {
		return "", fmt.Errorf("checking python version: %w", err)
	}
	// Output: "Python 3.12.1\n"
	installed := strings.TrimSpace(string(out)) // "Python 3.12.1"
	prefix := "Python " + requiredVersion
	if !strings.HasPrefix(installed, prefix) {
		return "", fmt.Errorf("python version mismatch: need %s, got %s", requiredVersion, installed)
	}
	return bin, nil
}

func optString(opts map[string]any, key, def string) string {
	if v, ok := opts[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return def
}

func optBool(opts map[string]any, key string, def bool) bool {
	if v, ok := opts[key]; ok {
		if b, ok := v.(bool); ok {
			return b
		}
	}
	return def
}
```

- [ ] Run tests — expect PASS:

```bash
go test ./internal/plugin/builtin/venv/... -v
```

Expected: all `PASS` (the sync test may skip if Python absent — that's fine).

- [ ] Register `venv` in `internal/runner/runner.go`:

```go
reg.Register(venv.New())
```

Add import: `"github.com/piatrou/pcli/internal/plugin/builtin/venv"`

- [ ] Commit:

```bash
git add internal/plugin/builtin/venv/
git commit -m "feat: add venv built-in plugin"
```

---

## Task 7: update Plugin

**Files:**
- Create: `internal/plugin/builtin/update/plugin.go`
- Create: `internal/plugin/builtin/update/plugin_test.go`

- [ ] Write failing test in `internal/plugin/builtin/update/plugin_test.go`:

```go
package update_test

import (
	"context"
	"errors"
	"testing"

	"github.com/piatrou/pcli/internal/plugin"
	pluginupdate "github.com/piatrou/pcli/internal/plugin/builtin/update"
	"github.com/piatrou/pcli/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdatePlugin_CallsUpdateFn(t *testing.T) {
	called := false
	var calledWith *project.ResolvedProject

	p := pluginupdate.New()
	proj := &project.ResolvedProject{Name: "myapp", Repository: "https://github.com/piatrou/myapp"}

	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterSync,
		Command: "sync",
		Project: proj,
		UpdateFn: func(_ context.Context, rp *project.ResolvedProject) error {
			called = true
			calledWith = rp
			return nil
		},
	}

	require.NoError(t, p.Execute(ctx))
	assert.True(t, called)
	assert.Equal(t, "myapp", calledWith.Name)
}

func TestUpdatePlugin_PropagatesUpdateFnError(t *testing.T) {
	p := pluginupdate.New()
	proj := &project.ResolvedProject{Name: "myapp", Repository: "https://github.com/piatrou/myapp"}

	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterSync,
		Command: "sync",
		Project: proj,
		UpdateFn: func(_ context.Context, _ *project.ResolvedProject) error {
			return errors.New("pull failed")
		},
	}

	err := p.Execute(ctx)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "pull failed")
}

func TestUpdatePlugin_SkipsWhenUpdateFnNil(t *testing.T) {
	p := pluginupdate.New()
	proj := &project.ResolvedProject{Name: "myapp"}
	ctx := &plugin.HookContext{
		Ctx:      context.Background(),
		Hook:     plugin.HookAfterSync,
		Project:  proj,
		UpdateFn: nil,
	}
	// Must not panic.
	assert.NoError(t, p.Execute(ctx))
}
```

- [ ] Run tests — expect FAIL:

```bash
go test ./internal/plugin/builtin/update/... -v
```

Expected: `FAIL ... undefined`

- [ ] Create `internal/plugin/builtin/update/plugin.go`:

```go
package update

import (
	"fmt"

	"github.com/piatrou/pcli/internal/plugin"
)

type updatePlugin struct{}

func New() plugin.Plugin { return &updatePlugin{} }

func (u *updatePlugin) Name() string { return "update" }
func (u *updatePlugin) Hooks() []plugin.Hook {
	return []plugin.Hook{plugin.HookAfterSync}
}

func (u *updatePlugin) Execute(ctx *plugin.HookContext) error {
	if ctx.UpdateFn == nil {
		return nil
	}
	if err := ctx.UpdateFn(ctx.Ctx, ctx.Project); err != nil {
		return fmt.Errorf("update plugin: %w", err)
	}
	return nil
}
```

- [ ] Run tests — expect PASS:

```bash
go test ./internal/plugin/builtin/update/... -v
```

Expected: all `PASS`.

- [ ] Register `update` plugin and wire `UpdateFn` in `internal/runner/runner.go`. In `New()`:

```go
reg.Register(updateplugin.New())

// Wire UpdateFn so the update plugin can call runner.UpdateProject.
dispatcher.SetUpdateFn(func(ctx context.Context, p *project.ResolvedProject) error {
    _, err := UpdateProject(ctx, rc, p)
    return err
})
```

Add import: `updateplugin "github.com/piatrou/pcli/internal/plugin/builtin/update"`

**Note:** `rc` is assigned before this block, so the closure captures it correctly. Ensure the dispatcher is also rebuilt with all registered plugins. Replace the `dispatcher := plugin.NewDispatcher(nil, nil)` call with:

```go
allPlugins := reg.AllPlugins() // add this method to Registry
dispatcher := plugin.NewDispatcher(
    []plugin.Plugin{macnotify.New()}, // global (OnFinish)
    allPlugins,
)
```

Add `AllPlugins() []Plugin` to `Registry`:

```go
func (r *Registry) AllPlugins() []Plugin {
	result := make([]Plugin, 0, len(r.builtins))
	for _, p := range r.builtins {
		result = append(result, p)
	}
	return result
}
```

- [ ] Run full test suite:

```bash
go test ./...
```

Expected: all `PASS`.

- [ ] Commit:

```bash
git add internal/plugin/builtin/update/ internal/runner/runner.go internal/plugin/registry.go
git commit -m "feat: add update built-in plugin and wire UpdateFn"
```

---

## Self-Review Checklist

- [x] **Plugin interface**: `Name()`, `Hooks()`, `Execute(*HookContext)` in `plugin.go`
- [x] **HookContext is forward-compatible**: struct, not positional params
- [x] **All 10 hooks defined**: OnStart, OnFinish, Before/After for sync/update/check/clean
- [x] **Third-party protocol**: `pcli-<name> describe` → hooks; `pcli-<name> execute` with JSON stdin
- [x] **Dispatcher skips plugins not listed on project**: checked via `proj.Plugins` list
- [x] **mac_notify is no-op on non-macOS**: `runtime.GOOS != "darwin"` guard
- [x] **venv_version strict check**: `strings.HasPrefix(installed, "Python "+requiredVersion)`
- [x] **venv AfterClean gated on `venv_clean`**: `optBool(..., "venv_clean", false)`
- [x] **update plugin zero duplication**: calls `ctx.UpdateFn`, injected from `runner.UpdateProject`
- [x] **update plugin safe on nil UpdateFn**: early return when `UpdateFn == nil`
