# Testing

## Unit tests

Each package has `*_test.go` files using `testing` + `testify/assert` +
`testify/require`. No external mock libraries — fakes are hand-written structs
that implement the relevant interface.

### Runner tests (`internal/runner/*_test.go`)

`FakeGit` (defined in `sync_test.go`) implements `vcs.Git` with maps and
slices that record every call:

```go
type FakeGit struct {
    cloned   map[string]string // destPath → repoURL
    pulled   []string          // paths that were pulled
    dirty    map[string]bool   // controlled dirty state
    remotes  map[string]string // controlled remote URLs
    cloneErr error             // optionally inject failure
}
```

Tests construct a `RunContext` with a `FakeGit` and `conflict.AlwaysSkip()`
or `conflict.AlwaysOverwrite()`, then call the runner function directly.
Assertions check `fakeGit.cloned`, `fakeGit.pulled`, and filesystem state.

### Plugin tests (`internal/plugin/builtin/*/plugin_test.go`)

Plugin tests call `p.Execute(ctx)` directly with a handcrafted `HookContext`.
No dispatcher involved. Key patterns:

- Use `t.TempDir()` for project path
- Use `conflict.AlwaysSkip()` / `conflict.AlwaysOverwrite()` for resolver
- Use `t.Setenv("PATH", ...)` to inject fake binaries (e.g. fake `python3`)
- For tests that require a real binary (e.g. `python3.14`), guard with
  `exec.LookPath` and `t.Skip` if absent

Example (venv plugin, testing version mismatch with overwrite):

```go
func TestVenv_ExistingVenv_WrongVersion_OverwriteRecreates(t *testing.T) {
    if _, err := exec.LookPath("python3.14"); err != nil {
        t.Skip("python3.14 not available")
    }
    projPath := t.TempDir()
    // set up fake venv with wrong python
    // ...
    ctx := &plugin.HookContext{
        Ctx:      context.Background(),
        Hook:     plugin.HookAfterSync,
        Project:  proj,
        Resolver: conflict.AlwaysOverwrite(),
    }
    require.NoError(t, venv.New().Execute(ctx))
    assert.DirExists(t, venvDir)
    assert.NoFileExists(t, sentinel)
}
```

### Dispatcher tests (`internal/plugin/dispatcher_test.go`)

`RecordPlugin` captures every `Execute` call (hook, project name). Tests
verify call ordering, that plugins not declaring a hook are skipped, and that
errors from `Execute` propagate correctly.

### VCS tests (`internal/vcs/gogit_test.go`)

Tests use real temporary git repos created with `exec.Command("git", ...)`:

```go
func makeBareRepo(t *testing.T) string {
    bare := t.TempDir()
    // git init --bare, clone to seed, commit, push
    return bare
}
```

All five `Git` interface methods are tested against real filesystem repos.
SSH tests use a fake `git` shell script prepended to `PATH`:

```go
fakeGit := filepath.Join(fakeDir, "git")
script := "#!/bin/sh\nif [ \"$1\" = \"clone\" ]; then mkdir -p \"$3\"; fi\n"
os.WriteFile(fakeGit, []byte(script), 0755)
t.Setenv("PATH", fakeDir+":"+os.Getenv("PATH"))
```

### Config tests (`internal/config/`)

`load_test.go` covers discovery (local vs global path) and YAML parsing.
`walk_test.go` covers project resolution, option merging, and directory
nesting. Tests write YAML to `t.TempDir()` and call `config.Load` or
`config.Walk` directly. `t.Setenv("HOME", ...)` isolates the global config
path.

## End-to-end tests (`test/e2e/`)

E2E tests compile the real binary and run it as a subprocess.

### Setup (`TestMain`)

```go
func TestMain(m *testing.M) {
    // go build -o <tmpdir>/pcli ./cmd/pcli
    // set pcliPath global
    os.Exit(m.Run())
}
```

### Helper functions

```go
makeRepo(t)                  // creates a git repo with one commit (file:// URL)
makeConfig(t, workdir, yaml) // writes projects.yaml to workdir
runPcli(t, workdir, args...) // execs pcli, returns (stdout, stderr, error)
```

### Test structure

```go
func TestSync_ClonesRepo(t *testing.T) {
    repo := makeRepo(t)
    workdir := t.TempDir()
    makeConfig(t, workdir, fmt.Sprintf(`
global:
  workdir: %s
projects:
  myapp:
    spec:
      repository: %s
`, workdir, repo))

    _, _, err := runPcli(t, workdir, "sync")
    require.NoError(t, err)
    assert.DirExists(t, filepath.Join(workdir, "myapp"))
}
```

### What is tested E2E vs unit

| Concern | Unit | E2E |
|---------|------|-----|
| Config parsing | ✓ | ✓ |
| Project filtering | ✓ | — |
| VCS operations | ✓ (real git in vcs tests) | ✓ |
| Plugin dispatch | ✓ (dispatcher tests) | — |
| Flag parsing | — | ✓ |
| Dry-run flag | ✓ | ✓ |
| `pcli add` config write | — | ✓ |
| Error output format | — | ✓ |

## Running tests

```bash
go test ./...                          # all tests
go test ./internal/plugin/builtin/venv/... -v  # single package, verbose
go test ./test/e2e/... -v             # E2E (builds binary first)
go test ./... -run TestSync           # filter by test name
```

E2E tests are not skipped in CI — they require `git` on PATH and a working Go
toolchain to compile the binary, both of which are present in the CI
environment (see `.github/workflows/ci.yml`).
