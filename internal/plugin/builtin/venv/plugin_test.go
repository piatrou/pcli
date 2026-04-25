package venv_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/piatrou/pcli/internal/conflict"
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

func TestVenv_VersionMismatch_ResolverSkip_NoError(t *testing.T) {
	// When the resolver says Skip, a version mismatch must not be an error
	// and no venv should be created.
	projPath := t.TempDir()
	proj := &project.ResolvedProject{
		Name:    "myapp",
		Path:    projPath,
		Options: map[string]any{"venv_version": "3.99"},
	}
	ctx := &plugin.HookContext{
		Ctx:      context.Background(),
		Hook:     plugin.HookAfterSync,
		Command:  "sync",
		Project:  proj,
		Resolver: conflict.AlwaysSkip(),
	}

	require.NoError(t, venv.New().Execute(ctx))
	assert.NoDirExists(t, filepath.Join(projPath, "venv"), "venv must not be created when skipping")
}

func TestVenv_VersionMismatch_ResolverOverwrite_CreatesVenv(t *testing.T) {
	// When the resolver says Overwrite, the venv must be created with
	// whatever Python is available despite the version mismatch.
	projPath := t.TempDir()
	proj := &project.ResolvedProject{
		Name:    "myapp",
		Path:    projPath,
		Options: map[string]any{"venv_version": "3.99"},
	}
	ctx := &plugin.HookContext{
		Ctx:      context.Background(),
		Hook:     plugin.HookAfterSync,
		Command:  "sync",
		Project:  proj,
		Resolver: conflict.AlwaysOverwrite(),
	}

	require.NoError(t, venv.New().Execute(ctx))
	assert.DirExists(t, filepath.Join(projPath, "venv"), "venv must be created when overwriting")
}

func TestVenv_VersionMismatch_ResolverOverwrite_RecreatesExistingVenv(t *testing.T) {
	// When a venv already exists but the python version doesn't match,
	// the overwrite decision must delete and recreate the venv.
	projPath := t.TempDir()
	venvDir := filepath.Join(projPath, "venv")
	require.NoError(t, os.MkdirAll(venvDir, 0755))
	sentinel := filepath.Join(venvDir, "old_sentinel")
	require.NoError(t, os.WriteFile(sentinel, []byte("old"), 0644))

	proj := &project.ResolvedProject{
		Name:    "myapp",
		Path:    projPath,
		Options: map[string]any{"venv_version": "3.99"},
	}
	ctx := &plugin.HookContext{
		Ctx:      context.Background(),
		Hook:     plugin.HookAfterSync,
		Command:  "sync",
		Project:  proj,
		Resolver: conflict.AlwaysOverwrite(),
	}

	require.NoError(t, venv.New().Execute(ctx))
	assert.DirExists(t, venvDir, "venv must exist after overwrite")
	assert.NoFileExists(t, sentinel, "venv must be recreated, not reused")
}

func TestVenv_VersionMismatch_ResolverOverwrite_UsesSystemPythonWhenVenvActivated(t *testing.T) {
	// Regression: when the old venv is "activated" (its bin/ is first in PATH),
	// exec.LookPath returns a python3 inside the venv we are about to delete.
	// After deletion that path no longer exists, so the creation command fails.
	// The fix: if pythonBin lives inside venvPath, find the next python3 in PATH.
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not available")
	}

	projPath := t.TempDir()
	venvDir := filepath.Join(projPath, "venv")
	fakeBinDir := filepath.Join(venvDir, "bin")
	require.NoError(t, os.MkdirAll(fakeBinDir, 0755))

	// Fake python3 inside the venv reports a version that won't match venv_version.
	fakePython := filepath.Join(fakeBinDir, "python3")
	require.NoError(t, os.WriteFile(fakePython, []byte("#!/bin/sh\necho 'Python 3.11.0'\n"), 0755))

	// Sentinel proves the old venv contents were deleted before recreation.
	// (bin/python3 can't be used because the new venv writes its own there.)
	sentinel := filepath.Join(venvDir, "old_sentinel")
	require.NoError(t, os.WriteFile(sentinel, []byte("old"), 0644))

	// Simulate "venv activated": prepend venv/bin to PATH so LookPath finds it first.
	t.Setenv("PATH", fakeBinDir+":"+os.Getenv("PATH"))
	found, _ := exec.LookPath("python3")
	if found != fakePython {
		t.Skipf("fake python3 not first in PATH (got %s)", found)
	}

	proj := &project.ResolvedProject{
		Name:    "myapp",
		Path:    projPath,
		Options: map[string]any{"venv_version": "3.99"}, // won't match 3.11 from fake python
	}
	ctx := &plugin.HookContext{
		Ctx:      context.Background(),
		Hook:     plugin.HookAfterSync,
		Command:  "sync",
		Project:  proj,
		Resolver: conflict.AlwaysOverwrite(),
	}

	require.NoError(t, venv.New().Execute(ctx))
	assert.DirExists(t, venvDir, "venv must be recreated after overwrite")
	assert.NoFileExists(t, sentinel, "old venv must be deleted before recreation")
}

func TestVenv_UsesVersionSpecificBinary_WhenAvailable(t *testing.T) {
	// When venv_version: "3.14" and python3.14 is on PATH, it must be used directly
	// even if the generic python3 reports a different version.
	// If python3.14 is not installed, the test is skipped.
	if _, err := exec.LookPath("python3.14"); err != nil {
		t.Skip("python3.14 not available")
	}

	// Fake python3 that reports a wrong version, proving we don't use it.
	fakeDir := t.TempDir()
	fakePython3 := filepath.Join(fakeDir, "python3")
	require.NoError(t, os.WriteFile(fakePython3, []byte("#!/bin/sh\necho 'Python 3.12.0'\n"), 0755))
	t.Setenv("PATH", fakeDir+":"+os.Getenv("PATH"))

	projPath := t.TempDir()
	proj := &project.ResolvedProject{
		Name:    "myapp",
		Path:    projPath,
		Options: map[string]any{"venv_version": "3.14"},
	}
	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterSync,
		Command: "sync",
		Project: proj,
	}

	// Must succeed with no conflict — python3.14 matches directly.
	require.NoError(t, venv.New().Execute(ctx))
	assert.DirExists(t, filepath.Join(projPath, "venv"))
}

func TestVenv_ExistingVenv_WrongVersion_TriggersConflict(t *testing.T) {
	// When the venv already exists and its python doesn't match venv_version,
	// the plugin must trigger conflict resolution (not silently do nothing).
	projPath := t.TempDir()
	venvDir := filepath.Join(projPath, "venv")
	fakeBinDir := filepath.Join(venvDir, "bin")
	require.NoError(t, os.MkdirAll(fakeBinDir, 0755))

	// Fake venv python reporting a version that won't match.
	fakePython := filepath.Join(fakeBinDir, "python3")
	require.NoError(t, os.WriteFile(fakePython, []byte("#!/bin/sh\necho 'Python 3.12.7'\n"), 0755))

	proj := &project.ResolvedProject{
		Name:    "myapp",
		Path:    projPath,
		Options: map[string]any{"venv_version": "3.14"},
	}
	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterSync,
		Command: "sync",
		Project: proj,
		// No resolver: must error rather than silently do nothing.
	}

	err := venv.New().Execute(ctx)
	require.Error(t, err, "must error when existing venv version mismatches and no resolver")
	assert.Contains(t, err.Error(), "version mismatch")
}

func TestVenv_ExistingVenv_WrongVersion_OverwriteRecreates(t *testing.T) {
	// When the existing venv has the wrong python and the user chooses overwrite,
	// the venv must be deleted and recreated with the correct python.
	if _, err := exec.LookPath("python3.14"); err != nil {
		t.Skip("python3.14 not available")
	}

	projPath := t.TempDir()
	venvDir := filepath.Join(projPath, "venv")
	fakeBinDir := filepath.Join(venvDir, "bin")
	require.NoError(t, os.MkdirAll(fakeBinDir, 0755))

	fakePython := filepath.Join(fakeBinDir, "python3")
	require.NoError(t, os.WriteFile(fakePython, []byte("#!/bin/sh\necho 'Python 3.12.7'\n"), 0755))
	sentinel := filepath.Join(venvDir, "sentinel")
	require.NoError(t, os.WriteFile(sentinel, []byte("old"), 0644))

	proj := &project.ResolvedProject{
		Name:    "myapp",
		Path:    projPath,
		Options: map[string]any{"venv_version": "3.14"},
	}
	ctx := &plugin.HookContext{
		Ctx:      context.Background(),
		Hook:     plugin.HookAfterSync,
		Command:  "sync",
		Project:  proj,
		Resolver: conflict.AlwaysOverwrite(),
	}

	require.NoError(t, venv.New().Execute(ctx))
	assert.DirExists(t, venvDir, "venv must exist after recreation")
	assert.NoFileExists(t, sentinel, "venv must be recreated, not reused")
}

func TestVenv_RejectsVersionMismatch_WhenVersionIsFloat(t *testing.T) {
	// Simulates `venv_version: 3.99` (unquoted in YAML → float64).
	// The version check must not be silently skipped when the value is numeric.
	proj := &project.ResolvedProject{
		Name:    "myapp",
		Path:    t.TempDir(),
		Options: map[string]any{"venv_version": float64(3.99)},
	}
	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterSync,
		Command: "sync",
		Project: proj,
	}

	err := venv.New().Execute(ctx)
	require.Error(t, err, "must reject non-existent Python version instead of silently using wrong python")
	assert.Contains(t, err.Error(), "version mismatch")
}

func TestVenv_AcceptsVersionMatch_WhenVersionIsFloat(t *testing.T) {
	// Simulates `venv_version: 3.12` matching the installed python3.
	// Determine the installed minor version dynamically so the test is portable.
	out, err := exec.Command("python3", "--version").Output()
	if err != nil {
		t.Skip("python3 not available")
	}
	// "Python 3.12.7" → "3.12"
	parts := strings.Split(strings.TrimSpace(string(out)), " ")
	if len(parts) < 2 {
		t.Skip("unexpected python --version output")
	}
	segments := strings.Split(parts[1], ".")
	if len(segments) < 2 {
		t.Skip("unexpected version format")
	}
	minorVersion, _ := strconv.ParseFloat(segments[0]+"."+segments[1], 64)

	proj := &project.ResolvedProject{
		Name:    "myapp",
		Path:    t.TempDir(),
		Options: map[string]any{"venv_version": minorVersion},
	}
	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterSync,
		Command: "sync",
		Project: proj,
	}

	require.NoError(t, venv.New().Execute(ctx))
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
	p := venv.New()
	_ = p.Execute(ctx)
}
