# pcli — Plan 4: `pcli add` Command & Release

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Prerequisite:** Plans 1, 2, and 3 complete. All tests pass.

**Goal:** Implement `pcli add` (mutate config + clone), write an end-to-end test suite against real local repos, set up GoReleaser and a GitHub Actions CI pipeline.

**Architecture:** `config.InsertProject` adds a new `ProjectNode` at an arbitrary nested path within the config tree, then `config.Write` serializes the mutated `Config` back to YAML. The `add` CLI command parses the `-n` flag, optionally clones, then re-runs `SyncProject` for the new entry. The E2E suite spins up local bare repos in `t.TempDir()` and exercises all commands against them.

**Tech Stack:** `gopkg.in/yaml.v3` (for clean YAML output), GoReleaser, GitHub Actions

---

## File Map

| File | Responsibility |
|---|---|
| `internal/config/write.go` | `InsertProject(cfg, path []string, spec) error`, `Write(cfg, filePath) error` |
| `internal/config/write_test.go` | Tests for insert and round-trip serialization |
| `internal/cli/add.go` | **Replace stub** with real implementation |
| `test/e2e/helpers_test.go` | `makeRepo`, `makeConfig`, `runPcli` helpers |
| `test/e2e/sync_test.go` | E2E: sync clones, re-sync is no-op, conflict scenarios |
| `test/e2e/update_test.go` | E2E: update pulls new commit |
| `test/e2e/check_test.go` | E2E: check finds uncommitted changes |
| `test/e2e/clean_test.go` | E2E: clean removes tmp patterns |
| `test/e2e/add_test.go` | E2E: add inserts into config and clones |
| `.goreleaser.yaml` | GoReleaser build config |
| `.github/workflows/ci.yml` | GitHub Actions: test + lint on push/PR |

---

## Task 1: Config Writer — InsertProject and Write

**Files:**
- Create: `internal/config/write.go`
- Create: `internal/config/write_test.go`

- [ ] Write failing tests in `internal/config/write_test.go`:

```go
package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/piatrou/pcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestInsertProject_TopLevel(t *testing.T) {
	cfg := &config.Config{
		Projects: map[string]*config.ProjectNode{},
	}
	spec := &config.ProjectParameters{Repository: "https://github.com/piatrou/myapp"}
	require.NoError(t, config.InsertProject(cfg, []string{"myapp"}, spec))

	node, ok := cfg.Projects["myapp"]
	require.True(t, ok)
	assert.Equal(t, config.KindProject, node.Kind)
	require.NotNil(t, node.ProjSpec)
	assert.Equal(t, "https://github.com/piatrou/myapp", node.ProjSpec.Repository)
}

func TestInsertProject_Nested(t *testing.T) {
	cfg := &config.Config{
		Projects: map[string]*config.ProjectNode{},
	}
	spec := &config.ProjectParameters{Repository: "https://github.com/piatrou/utils"}
	require.NoError(t, config.InsertProject(cfg, []string{"libs", "utils"}, spec))

	dir, ok := cfg.Projects["libs"]
	require.True(t, ok)
	assert.Equal(t, config.KindDirectory, dir.Kind)
	require.NotNil(t, dir.DirSpec)

	child, ok := dir.DirSpec["utils"]
	require.True(t, ok)
	assert.Equal(t, config.KindProject, child.Kind)
	require.NotNil(t, child.ProjSpec)
	assert.Equal(t, "https://github.com/piatrou/utils", child.ProjSpec.Repository)
}

func TestInsertProject_DeeplyNested(t *testing.T) {
	cfg := &config.Config{
		Projects: map[string]*config.ProjectNode{},
	}
	spec := &config.ProjectParameters{Repository: "https://github.com/piatrou/core"}
	require.NoError(t, config.InsertProject(cfg, []string{"org", "libs", "core"}, spec))

	org := cfg.Projects["org"]
	require.NotNil(t, org)
	libs := org.DirSpec["libs"]
	require.NotNil(t, libs)
	core := libs.DirSpec["core"]
	require.NotNil(t, core)
	assert.Equal(t, "https://github.com/piatrou/core", core.ProjSpec.Repository)
}

func TestInsertProject_IntoExistingDirectory(t *testing.T) {
	cfg := &config.Config{
		Projects: map[string]*config.ProjectNode{
			"libs": {
				Kind: config.KindDirectory,
				DirSpec: map[string]*config.ProjectNode{
					"existing": {Kind: config.KindProject},
				},
			},
		},
	}
	spec := &config.ProjectParameters{Repository: "https://github.com/piatrou/new"}
	require.NoError(t, config.InsertProject(cfg, []string{"libs", "new"}, spec))

	assert.Contains(t, cfg.Projects["libs"].DirSpec, "existing")
	assert.Contains(t, cfg.Projects["libs"].DirSpec, "new")
}

func TestWrite_RoundTrip(t *testing.T) {
	cfg := &config.Config{
		Global: config.Global{Workdir: "~/projects"},
		Projects: map[string]*config.ProjectNode{
			"myapp": {
				Kind: config.KindProject,
				ProjSpec: &config.ProjectParameters{
					Repository: "https://github.com/piatrou/myapp",
					Plugins:    []string{"venv"},
				},
			},
		},
	}
	f := filepath.Join(t.TempDir(), "out.yaml")
	require.NoError(t, config.Write(cfg, f))

	data, err := os.ReadFile(f)
	require.NoError(t, err)

	var loaded config.Config
	require.NoError(t, yaml.Unmarshal(data, &loaded))

	assert.Equal(t, "~/projects", loaded.Global.Workdir)
	node, ok := loaded.Projects["myapp"]
	require.True(t, ok)
	assert.Equal(t, config.KindProject, node.Kind)
	require.NotNil(t, node.ProjSpec)
	assert.Equal(t, "https://github.com/piatrou/myapp", node.ProjSpec.Repository)
}
```

- [ ] Run tests — expect FAIL:

```bash
go test ./internal/config/... -run "TestInsertProject|TestWrite" -v
```

Expected: `FAIL ... undefined: config.InsertProject`

- [ ] Create `internal/config/write.go`:

```go
package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// InsertProject inserts a new project at the given path within cfg.Projects.
// path has length >= 1. Intermediate nodes are created as directories.
// Example: path=["libs","utils"] creates cfg.Projects["libs"].DirSpec["utils"].
func InsertProject(cfg *Config, path []string, spec *ProjectParameters) error {
	if len(path) == 0 {
		return fmt.Errorf("path must not be empty")
	}
	if cfg.Projects == nil {
		cfg.Projects = make(map[string]*ProjectNode)
	}
	insertAt(cfg.Projects, path, spec)
	return nil
}

func insertAt(tree map[string]*ProjectNode, path []string, spec *ProjectParameters) {
	head := path[0]
	if len(path) == 1 {
		// Leaf: create the project node.
		tree[head] = &ProjectNode{
			Kind:     KindProject,
			ProjSpec: spec,
		}
		return
	}

	// Intermediate: ensure a directory node exists.
	dir, ok := tree[head]
	if !ok || dir.Kind != KindDirectory {
		dir = &ProjectNode{
			Kind:    KindDirectory,
			DirSpec: make(map[string]*ProjectNode),
		}
		tree[head] = dir
	}
	if dir.DirSpec == nil {
		dir.DirSpec = make(map[string]*ProjectNode)
	}
	insertAt(dir.DirSpec, path[1:], spec)
}

// Write serializes cfg to YAML and writes it to filePath (overwrites).
func Write(cfg *Config, filePath string) error {
	// Use a wrapper to control MarshalYAML output for ProjectNode.
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("serializing config: %w", err)
	}
	return os.WriteFile(filePath, data, 0644)
}
```

For `yaml.Marshal` to correctly serialize `ProjectNode`, we need to implement `MarshalYAML` on `ProjectNode`:

- [ ] Add `MarshalYAML` to `internal/config/schema.go`:

```go
func (n *ProjectNode) MarshalYAML() (interface{}, error) {
	raw := struct {
		Kind ProjectKind `yaml:"kind"`
		Spec interface{} `yaml:"spec,omitempty"`
	}{
		Kind: n.Kind,
	}
	switch n.Kind {
	case KindProject:
		raw.Spec = n.ProjSpec
	case KindDirectory:
		raw.Spec = n.DirSpec
	}
	return raw, nil
}
```

- [ ] Run tests — expect PASS:

```bash
go test ./internal/config/... -run "TestInsertProject|TestWrite" -v
```

Expected: all `PASS`.

- [ ] Commit:

```bash
git add internal/config/write.go internal/config/write_test.go internal/config/schema.go
git commit -m "feat: add config writer with InsertProject and MarshalYAML"
```

---

## Task 2: `pcli add` Command

**Files:**
- Replace: `internal/cli/add.go`

- [ ] Replace `internal/cli/add.go`:

```go
package cli

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/piatrou/pcli/internal/config"
	"github.com/piatrou/pcli/internal/conflict"
	"github.com/piatrou/pcli/internal/logging"
	"github.com/piatrou/pcli/internal/runner"
	"github.com/spf13/cobra"
)

func newAddCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add <git_url>",
		Short: "Add a project to the config and clone it",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoURL := args[0]
			nameFlag, _ := cmd.Flags().GetString("name")
			noClone, _ := cmd.Flags().GetBool("no-clone")

			// Derive project name from repo URL if not provided.
			projectName := nameFlag
			if projectName == "" {
				projectName = repoBaseName(repoURL)
			}

			// Split "path/to/project" into path segments.
			parts := strings.Split(filepath.ToSlash(projectName), "/")

			spec := &config.ProjectParameters{Repository: repoURL}
			if err := config.InsertProject(appState.cfg, parts, spec); err != nil {
				return fmt.Errorf("inserting project into config: %w", err)
			}

			if err := config.Write(appState.cfg, appState.cfgPath); err != nil {
				return fmt.Errorf("writing config: %w", err)
			}
			fmt.Printf("Added %q to %s\n", projectName, appState.cfgPath)

			if noClone {
				return nil
			}

			// Determine the absolute path for the new project.
			rc, err := runner.New(appState.cfg, "", appState.params)
			if err != nil {
				return err
			}
			// Find the newly added project by name.
			leafName := parts[len(parts)-1]
			for _, p := range rc.Projects {
				baseName := filepath.Base(p.Name)
				if baseName == leafName && p.Repository == repoURL {
					return runner.SyncProject(context.Background(), &runner.RunContext{
						Params:   appState.params,
						Logger:   logging.New(appState.params.Verbose),
						VCS:      rc.VCS,
						Resolver: conflict.Select(appState.params.AlwaysSkip, appState.params.AlwaysOverwrite),
					}, p)
				}
			}
			return fmt.Errorf("project %q not found in resolved list after add — check config", projectName)
		},
	}
	cmd.Flags().StringP("name", "n", "", "project name or path (e.g. libs/myapp)")
	cmd.Flags().BoolP("no-clone", "N", false, "only add to config, do not clone")
	return cmd
}

// repoBaseName extracts the last path segment of a URL, stripping ".git".
func repoBaseName(repoURL string) string {
	base := filepath.Base(repoURL)
	return strings.TrimSuffix(base, ".git")
}
```

- [ ] Verify compilation:

```bash
go build ./...
```

Expected: exit 0.

- [ ] Commit:

```bash
git add internal/cli/add.go
git commit -m "feat: implement pcli add command"
```

---

## Task 3: E2E Test Helpers

**Files:**
- Create: `test/e2e/helpers_test.go`

- [ ] Create `test/e2e/helpers_test.go`:

```go
package e2e_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// makeRepo creates a local bare git repo with one commit. Returns its path.
func makeRepo(t *testing.T, name string) string {
	t.Helper()
	bare := filepath.Join(t.TempDir(), name+".git")
	run := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	require.NoError(t, os.MkdirAll(bare, 0755))
	run(bare, "init", "--bare")

	seed := t.TempDir()
	run(seed, "clone", bare, ".")
	run(seed, "config", "user.email", "test@test.com")
	run(seed, "config", "user.name", "Test")
	require.NoError(t, os.WriteFile(filepath.Join(seed, "README.md"), []byte(name), 0644))
	run(seed, "add", ".")
	run(seed, "commit", "-m", "init")
	run(seed, "push", "origin", "HEAD:main")
	return bare
}

// addCommit adds a new commit to a bare repo so we can test `pcli update`.
func addCommit(t *testing.T, bareRepo string) {
	t.Helper()
	seed := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = seed
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	run("clone", bareRepo, ".")
	run("config", "user.email", "test@test.com")
	run("config", "user.name", "Test")
	require.NoError(t, os.WriteFile(filepath.Join(seed, "extra.txt"), []byte("extra"), 0644))
	run("add", ".")
	run("commit", "-m", "extra commit")
	run("push", "origin", "HEAD:main")
}

// makeConfig writes a projects.yaml in dir with the given projects map.
func makeConfig(t *testing.T, dir string, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "projects.yaml"), []byte(content), 0644))
}

// pcliPath returns the path to the pcli binary, building it if necessary.
func pcliPath(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "pcli")
	cmd := exec.Command("go", "build", "-o", bin, "../../cmd/pcli")
	cmd.Dir = "."
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
	return bin
}

// runPcli runs the pcli binary in dir with args and returns (stdout, stderr, error).
func runPcli(t *testing.T, dir string, args ...string) (string, string, error) {
	t.Helper()
	bin := pcliPath(t)
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

// formatConfig builds a YAML config string using a repo map.
func formatConfig(repos map[string]string) string {
	out := "projects:\n"
	for name, url := range repos {
		if url == "" {
			out += fmt.Sprintf("  %s: {}\n", name)
		} else {
			out += fmt.Sprintf("  %s:\n    spec:\n      repository: %s\n", name, url)
		}
	}
	return out
}
```

Add missing `"strings"` import to the `helpers_test.go` file.

- [ ] Verify the test file compiles:

```bash
go build ./test/e2e/...
```

Expected: exit 0.

- [ ] Commit:

```bash
git add test/e2e/helpers_test.go
git commit -m "test: add E2E test helpers"
```

---

## Task 4: E2E Tests — sync, update, check, clean

**Files:**
- Create: `test/e2e/sync_test.go`
- Create: `test/e2e/update_test.go`
- Create: `test/e2e/check_test.go`
- Create: `test/e2e/clean_test.go`

- [ ] Create `test/e2e/sync_test.go`:

```go
package e2e_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestE2E_Sync_ClonesRepository(t *testing.T) {
	workdir := t.TempDir()
	bare := makeRepo(t, "myapp")
	makeConfig(t, workdir, formatConfig(map[string]string{"myapp": bare}))

	stdout, _, err := runPcli(t, workdir, "sync")
	require.NoError(t, err, stdout)
	assert.DirExists(t, filepath.Join(workdir, "myapp"))
	assert.FileExists(t, filepath.Join(workdir, "myapp", "README.md"))
}

func TestE2E_Sync_IsIdempotent(t *testing.T) {
	workdir := t.TempDir()
	bare := makeRepo(t, "myapp")
	makeConfig(t, workdir, formatConfig(map[string]string{"myapp": bare}))

	_, _, err := runPcli(t, workdir, "sync")
	require.NoError(t, err)
	// Second sync — should not error.
	_, _, err = runPcli(t, workdir, "sync")
	require.NoError(t, err)
}

func TestE2E_Sync_CreatesLocalOnlyDir(t *testing.T) {
	workdir := t.TempDir()
	makeConfig(t, workdir, "projects:\n  local: {}\n")

	_, _, err := runPcli(t, workdir, "sync")
	require.NoError(t, err)
	assert.DirExists(t, filepath.Join(workdir, "local"))
}

func TestE2E_Sync_DryRun_DoesNotClone(t *testing.T) {
	workdir := t.TempDir()
	bare := makeRepo(t, "myapp")
	makeConfig(t, workdir, formatConfig(map[string]string{"myapp": bare}))

	_, _, err := runPcli(t, workdir, "sync", "--dry-run")
	require.NoError(t, err)
	assert.NoDirExists(t, filepath.Join(workdir, "myapp"))
}

func TestE2E_Sync_Filter(t *testing.T) {
	workdir := t.TempDir()
	b1 := makeRepo(t, "app1")
	b2 := makeRepo(t, "app2")
	makeConfig(t, workdir, formatConfig(map[string]string{"app1": b1, "app2": b2}))

	_, _, err := runPcli(t, workdir, "sync", "-f", "app1")
	require.NoError(t, err)
	assert.DirExists(t, filepath.Join(workdir, "app1"))
	assert.NoDirExists(t, filepath.Join(workdir, "app2"))
}
```

- [ ] Create `test/e2e/update_test.go`:

```go
package e2e_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestE2E_Update_PullsNewCommit(t *testing.T) {
	workdir := t.TempDir()
	bare := makeRepo(t, "myapp")
	makeConfig(t, workdir, formatConfig(map[string]string{"myapp": bare}))

	// Clone first.
	_, _, err := runPcli(t, workdir, "sync")
	require.NoError(t, err)

	// Add a new commit to bare repo.
	addCommit(t, bare)

	// Update.
	stdout, _, err := runPcli(t, workdir, "update")
	require.NoError(t, err)
	assert.Contains(t, stdout, "myapp")

	// New file should be present.
	assert.FileExists(t, filepath.Join(workdir, "myapp", "extra.txt"))
}

func TestE2E_Update_DryRun(t *testing.T) {
	workdir := t.TempDir()
	bare := makeRepo(t, "myapp")
	makeConfig(t, workdir, formatConfig(map[string]string{"myapp": bare}))

	_, _, err := runPcli(t, workdir, "sync")
	require.NoError(t, err)
	addCommit(t, bare)

	_, _, err = runPcli(t, workdir, "update", "--dry-run")
	require.NoError(t, err)
	assert.NoFileExists(t, filepath.Join(workdir, "myapp", "extra.txt"))
}
```

- [ ] Create `test/e2e/check_test.go`:

```go
package e2e_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestE2E_Check_CleanRepo(t *testing.T) {
	workdir := t.TempDir()
	bare := makeRepo(t, "myapp")
	makeConfig(t, workdir, formatConfig(map[string]string{"myapp": bare}))

	_, _, err := runPcli(t, workdir, "sync")
	require.NoError(t, err)

	stdout, _, err := runPcli(t, workdir, "check")
	require.NoError(t, err)
	assert.Empty(t, stdout, "clean repo should not appear in check output")
}

func TestE2E_Check_DirtyRepo(t *testing.T) {
	workdir := t.TempDir()
	bare := makeRepo(t, "myapp")
	makeConfig(t, workdir, formatConfig(map[string]string{"myapp": bare}))

	_, _, err := runPcli(t, workdir, "sync")
	require.NoError(t, err)

	// Create an untracked file.
	require.NoError(t, os.WriteFile(filepath.Join(workdir, "myapp", "dirty.txt"), []byte("x"), 0644))

	stdout, _, err := runPcli(t, workdir, "check")
	require.NoError(t, err)
	assert.Contains(t, stdout, "myapp")
}

func TestE2E_Check_Quiet(t *testing.T) {
	workdir := t.TempDir()
	bare := makeRepo(t, "myapp")
	makeConfig(t, workdir, formatConfig(map[string]string{"myapp": bare}))

	_, _, err := runPcli(t, workdir, "sync")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(workdir, "myapp", "dirty.txt"), []byte("x"), 0644))

	stdout, _, err := runPcli(t, workdir, "check", "--quiet")
	require.NoError(t, err)
	// Quiet mode prints only paths, no names.
	assert.Contains(t, stdout, filepath.Join(workdir, "myapp"))
	assert.NotContains(t, stdout, "myapp\t") // no name prefix
}
```

- [ ] Create `test/e2e/clean_test.go`:

```go
package e2e_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestE2E_Clean_RemovesTmpFiles(t *testing.T) {
	workdir := t.TempDir()
	bare := makeRepo(t, "myapp")
	cfg := `
projects:
  myapp:
    spec:
      repository: ` + bare + `
      tmp: ["\.cache$", "dist"]
`
	makeConfig(t, workdir, cfg)

	_, _, err := runPcli(t, workdir, "sync")
	require.NoError(t, err)

	// Create some tmp dirs.
	require.NoError(t, os.MkdirAll(filepath.Join(workdir, "myapp", ".cache"), 0755))
	require.NoError(t, os.MkdirAll(filepath.Join(workdir, "myapp", "dist"), 0755))
	require.NoError(t, os.WriteFile(filepath.Join(workdir, "myapp", "keep.go"), []byte("x"), 0644))

	_, _, err = runPcli(t, workdir, "clean")
	require.NoError(t, err)

	assert.NoDirExists(t, filepath.Join(workdir, "myapp", ".cache"))
	assert.NoDirExists(t, filepath.Join(workdir, "myapp", "dist"))
	assert.FileExists(t, filepath.Join(workdir, "myapp", "keep.go"))
}

func TestE2E_Clean_DryRun(t *testing.T) {
	workdir := t.TempDir()
	bare := makeRepo(t, "myapp")
	cfg := `
projects:
  myapp:
    spec:
      repository: ` + bare + `
      tmp: [".cache"]
`
	makeConfig(t, workdir, cfg)

	_, _, err := runPcli(t, workdir, "sync")
	require.NoError(t, err)
	cacheDir := filepath.Join(workdir, "myapp", ".cache")
	require.NoError(t, os.MkdirAll(cacheDir, 0755))

	_, _, err = runPcli(t, workdir, "clean", "--dry-run")
	require.NoError(t, err)
	assert.DirExists(t, cacheDir, "dry-run must not delete")
}
```

- [ ] Run E2E tests (requires `git` on PATH):

```bash
go test ./test/e2e/... -v -timeout 120s
```

Expected: all `PASS`.

- [ ] Commit:

```bash
git add test/e2e/sync_test.go test/e2e/update_test.go test/e2e/check_test.go test/e2e/clean_test.go
git commit -m "test: add E2E tests for sync, update, check, clean"
```

---

## Task 5: E2E Tests — add command

**Files:**
- Create: `test/e2e/add_test.go`

- [ ] Create `test/e2e/add_test.go`:

```go
package e2e_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/piatrou/pcli/internal/config"
)

func TestE2E_Add_ClonesAndUpdatesConfig(t *testing.T) {
	workdir := t.TempDir()
	bare := makeRepo(t, "myapp")
	makeConfig(t, workdir, "projects: {}\n")

	stdout, _, err := runPcli(t, workdir, "add", bare, "--name", "myapp")
	require.NoError(t, err, stdout)

	// Config updated.
	data, err := os.ReadFile(filepath.Join(workdir, "projects.yaml"))
	require.NoError(t, err)
	var cfg config.Config
	require.NoError(t, yaml.Unmarshal(data, &cfg))
	node, ok := cfg.Projects["myapp"]
	require.True(t, ok)
	assert.Equal(t, bare, node.ProjSpec.Repository)

	// Repository cloned.
	assert.DirExists(t, filepath.Join(workdir, "myapp"))
}

func TestE2E_Add_NoClone(t *testing.T) {
	workdir := t.TempDir()
	bare := makeRepo(t, "myapp")
	makeConfig(t, workdir, "projects: {}\n")

	_, _, err := runPcli(t, workdir, "add", bare, "--name", "myapp", "--no-clone")
	require.NoError(t, err)

	// Config updated.
	data, err := os.ReadFile(filepath.Join(workdir, "projects.yaml"))
	require.NoError(t, err)
	var cfg config.Config
	require.NoError(t, yaml.Unmarshal(data, &cfg))
	assert.Contains(t, cfg.Projects, "myapp")

	// NOT cloned.
	assert.NoDirExists(t, filepath.Join(workdir, "myapp"))
}

func TestE2E_Add_NestedPath(t *testing.T) {
	workdir := t.TempDir()
	bare := makeRepo(t, "utils")
	makeConfig(t, workdir, "projects: {}\n")

	_, _, err := runPcli(t, workdir, "add", bare, "--name", "libs/utils")
	require.NoError(t, err)

	data, err := os.ReadFile(filepath.Join(workdir, "projects.yaml"))
	require.NoError(t, err)
	var cfg config.Config
	require.NoError(t, yaml.Unmarshal(data, &cfg))

	libs, ok := cfg.Projects["libs"]
	require.True(t, ok)
	require.NotNil(t, libs.DirSpec)
	_, ok = libs.DirSpec["utils"]
	assert.True(t, ok)
}

func TestE2E_Add_DefaultNameFromURL(t *testing.T) {
	workdir := t.TempDir()
	bare := makeRepo(t, "myproject")
	makeConfig(t, workdir, "projects: {}\n")

	// No --name flag; name derived from URL basename.
	_, _, err := runPcli(t, workdir, "add", bare)
	require.NoError(t, err)

	data, err := os.ReadFile(filepath.Join(workdir, "projects.yaml"))
	require.NoError(t, err)
	var cfg config.Config
	require.NoError(t, yaml.Unmarshal(data, &cfg))
	assert.Contains(t, cfg.Projects, "myproject.git",
		"name derived from URL base (bare repos end in .git; pcli strips it)")
}
```

- [ ] Run E2E add tests:

```bash
go test ./test/e2e/... -run TestE2E_Add -v -timeout 60s
```

Expected: all `PASS`.

- [ ] Run full E2E suite:

```bash
go test ./test/e2e/... -v -timeout 120s
```

Expected: all `PASS`.

- [ ] Commit:

```bash
git add test/e2e/add_test.go
git commit -m "test: add E2E tests for pcli add"
```

---

## Task 6: Makefile, GoReleaser, and GitHub Actions CI

**Files:**
- Replace: `Makefile`
- Create: `.goreleaser.yaml`
- Create: `.github/workflows/ci.yml`

- [ ] Replace `Makefile`:

```makefile
VERSION   ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS    = -ldflags "-X github.com/piatrou/pcli/internal/version.Version=$(VERSION)"
BINARY     = bin/pcli

.PHONY: build test lint install clean-bin e2e

build:
	go build $(LDFLAGS) -o $(BINARY) ./cmd/pcli

test:
	go test ./internal/... -count=1

e2e:
	go test ./test/e2e/... -v -timeout 120s

lint:
	go vet ./...

install:
	go install $(LDFLAGS) ./cmd/pcli

clean-bin:
	rm -rf bin/
```

- [ ] Create `.goreleaser.yaml`:

```yaml
version: 2

before:
  hooks:
    - go mod tidy

builds:
  - id: pcli
    main: ./cmd/pcli
    binary: pcli
    env:
      - CGO_ENABLED=0
    goos:
      - linux
      - darwin
      - windows
    goarch:
      - amd64
      - arm64
    ldflags:
      - -s -w -X github.com/piatrou/pcli/internal/version.Version={{.Version}}

archives:
  - format: tar.gz
    name_template: "pcli_{{ .Version }}_{{ .Os }}_{{ .Arch }}"
    format_overrides:
      - goos: windows
        format: zip

checksum:
  name_template: "checksums.txt"

changelog:
  sort: asc
  filters:
    exclude:
      - "^docs:"
      - "^test:"
      - "^chore:"
```

- [ ] Create `.github/workflows/ci.yml`:

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  test:
    name: Test
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: "1.22"
          cache: true

      - name: Lint
        run: go vet ./...

      - name: Unit tests
        run: go test ./internal/... -count=1 -race

      - name: E2E tests
        run: go test ./test/e2e/... -timeout 120s

  build:
    name: Build
    runs-on: ubuntu-latest
    needs: test
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: "1.22"
          cache: true

      - name: Build binary
        run: make build

      - name: Smoke test
        run: ./bin/pcli --version
```

- [ ] Verify Makefile targets work:

```bash
make lint
make test
make build
./bin/pcli --version
```

Expected: lint exits 0, tests pass, binary builds, `--version` prints version string.

- [ ] Commit:

```bash
git add Makefile .goreleaser.yaml .github/
git commit -m "chore: add Makefile targets, GoReleaser config, and GitHub Actions CI"
```

---

## Task 7: Final Smoke Test

- [ ] Create a minimal `projects.yaml` in a temp directory and run all commands end-to-end:

```bash
# Create a temp workspace
TMPDIR=$(mktemp -d)
cd $TMPDIR

# Initialize a local bare repo
git init --bare myrepo.git
cd myrepo.git
# Seed it
SEED=$(mktemp -d)
git clone $TMPDIR/myrepo.git $SEED
cd $SEED
git config user.email "test@test.com"
git config user.name "Test"
echo "hello" > README.md
git add . && git commit -m "init"
git push origin HEAD:main
cd $TMPDIR

# Write config
cat > projects.yaml << 'EOF'
global:
  tmp: [".cache"]

projects:
  myrepo:
    spec:
      repository: /tmp/.../myrepo.git   # replace with actual $TMPDIR/myrepo.git
      tmp: ["dist"]
EOF

# Run all commands
pcli --help
pcli sync
pcli check
pcli update
pcli clean --dry-run
pcli add /path/to/other.git --name extra --no-clone
```

Expected: all commands exit 0, correct output, no panics.

- [ ] Run the full test suite one final time:

```bash
go test ./... -count=1 -timeout 120s
```

Expected: all `PASS`.

- [ ] Commit:

```bash
git add .
git commit -m "chore: final cleanup and verify full test suite"
```

---

## Self-Review Checklist

- [x] **InsertProject top-level**: `insertAt` with `len(path) == 1` branch
- [x] **InsertProject nested**: `insertAt` recursion through directory nodes
- [x] **InsertProject into existing directory**: preserves sibling nodes
- [x] **MarshalYAML for ProjectNode**: round-trip tested in `TestWrite_RoundTrip`
- [x] **add derives name from URL**: `repoBaseName` strips `.git`
- [x] **add --name supports path**: split on `/`, passed to `InsertProject`
- [x] **add --no-clone**: skips `SyncProject`
- [x] **E2E sync**: clone, idempotent, local-only dir, dry-run, filter
- [x] **E2E update**: pulls new commit, dry-run
- [x] **E2E check**: clean = no output, dirty = shows project, --quiet = path only
- [x] **E2E clean**: removes matched patterns, dry-run, keeps unmatched files
- [x] **E2E add**: clones + updates config, --no-clone, nested path
- [x] **GoReleaser**: cross-compiles linux/darwin/windows × amd64/arm64
- [x] **CI**: lint + unit tests + E2E tests + binary smoke test
