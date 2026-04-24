package runner_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/piatrou/pcli/internal/conflict"
	"github.com/piatrou/pcli/internal/logging"
	"github.com/piatrou/pcli/internal/project"
	"github.com/piatrou/pcli/internal/runner"
	"github.com/piatrou/pcli/internal/vcs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeGit struct {
	cloned  map[string]string
	pulled  []string
	dirty   map[string]bool
	branch  map[string]string
	remotes map[string]string
}

func newFakeGit() *fakeGit {
	return &fakeGit{
		cloned:  make(map[string]string),
		dirty:   make(map[string]bool),
		branch:  make(map[string]string),
		remotes: make(map[string]string),
	}
}

func (f *fakeGit) Clone(url, dest string) error {
	f.cloned[dest] = url
	if err := os.MkdirAll(dest, 0755); err != nil {
		return err
	}
	f.remotes[dest] = url
	return nil
}
func (f *fakeGit) Pull(path string) error            { f.pulled = append(f.pulled, path); return nil }
func (f *fakeGit) IsDirty(path string) (bool, error) { return f.dirty[path], nil }
func (f *fakeGit) CurrentBranch(path string) (string, error) {
	b := f.branch[path]
	if b == "" {
		b = "main"
	}
	return b, nil
}
func (f *fakeGit) RemoteURL(path string) (string, error) { return f.remotes[path], nil }

func makeRunCtx(t *testing.T, g vcs.Git, projects ...*project.ResolvedProject) *runner.RunContext {
	t.Helper()
	return &runner.RunContext{
		Projects: projects,
		Params:   runner.InvocationParams{},
		Logger:   logging.New(0),
		VCS:      g,
		Resolver: conflict.AlwaysSkip(),
	}
}

// --- Sync tests ---

func TestSyncProject_ClonesWhenMissing(t *testing.T) {
	dir := t.TempDir()
	g := newFakeGit()
	proj := &project.ResolvedProject{
		Name:       "myapp",
		Path:       filepath.Join(dir, "myapp"),
		Repository: "https://github.com/piatrou/myapp",
	}
	rc := makeRunCtx(t, g, proj)

	err := runner.SyncProject(context.Background(), rc, proj)
	require.NoError(t, err)
	assert.Equal(t, "https://github.com/piatrou/myapp", g.cloned[proj.Path])
}

func TestSyncProject_SkipsWhenAlreadyCorrect(t *testing.T) {
	dir := t.TempDir()
	g := newFakeGit()
	projPath := filepath.Join(dir, "myapp")
	require.NoError(t, os.MkdirAll(projPath, 0755))
	g.remotes[projPath] = "https://github.com/piatrou/myapp"

	proj := &project.ResolvedProject{
		Name:       "myapp",
		Path:       projPath,
		Repository: "https://github.com/piatrou/myapp",
	}
	rc := makeRunCtx(t, g, proj)

	err := runner.SyncProject(context.Background(), rc, proj)
	require.NoError(t, err)
	assert.Empty(t, g.cloned, "should not re-clone when remote matches")
}

func TestSyncProject_ConflictWrongRemote_Skip(t *testing.T) {
	dir := t.TempDir()
	g := newFakeGit()
	projPath := filepath.Join(dir, "myapp")
	require.NoError(t, os.MkdirAll(projPath, 0755))
	g.remotes[projPath] = "https://github.com/other/repo"

	proj := &project.ResolvedProject{
		Name:       "myapp",
		Path:       projPath,
		Repository: "https://github.com/piatrou/myapp",
	}
	rc := makeRunCtx(t, g, proj)
	rc.Resolver = conflict.AlwaysSkip()

	err := runner.SyncProject(context.Background(), rc, proj)
	require.NoError(t, err)
	assert.Empty(t, g.cloned, "should not clone when conflict is skipped")
}

func TestSyncProject_NoRepo_CreatesDir(t *testing.T) {
	dir := t.TempDir()
	g := newFakeGit()
	projPath := filepath.Join(dir, "local-only")

	proj := &project.ResolvedProject{
		Name: "local-only",
		Path: projPath,
	}
	rc := makeRunCtx(t, g, proj)

	err := runner.SyncProject(context.Background(), rc, proj)
	require.NoError(t, err)
	assert.DirExists(t, projPath)
	assert.Empty(t, g.cloned, "should not clone a local-only project")
}

func TestSyncProject_DryRun(t *testing.T) {
	dir := t.TempDir()
	g := newFakeGit()
	proj := &project.ResolvedProject{
		Name:       "myapp",
		Path:       filepath.Join(dir, "myapp"),
		Repository: "https://github.com/piatrou/myapp",
	}
	rc := makeRunCtx(t, g, proj)
	rc.Params.DryRun = true

	err := runner.SyncProject(context.Background(), rc, proj)
	require.NoError(t, err)
	assert.Empty(t, g.cloned, "dry-run must not clone")
}
