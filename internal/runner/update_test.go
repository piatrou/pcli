package runner_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/piatrou/pcli/internal/conflict"
	"github.com/piatrou/pcli/internal/project"
	"github.com/piatrou/pcli/internal/runner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateProject_PullsCleanRepo(t *testing.T) {
	dir := t.TempDir()
	g := newFakeGit()
	projPath := filepath.Join(dir, "myapp")
	g.remotes[projPath] = "https://github.com/piatrou/myapp"

	proj := &project.ResolvedProject{Name: "myapp", Path: projPath, Repository: "https://github.com/piatrou/myapp"}
	rc := makeRunCtx(t, g, proj)
	rc.Resolver = conflict.AlwaysSkip()

	result, err := runner.UpdateProject(context.Background(), rc, proj)
	require.NoError(t, err)
	assert.Equal(t, "myapp", result.Name)
	assert.Equal(t, "main", result.Branch)
	assert.False(t, result.Skipped)
	assert.Contains(t, g.pulled, projPath)
}

func TestUpdateProject_SkipsLocalOnly(t *testing.T) {
	dir := t.TempDir()
	g := newFakeGit()
	proj := &project.ResolvedProject{Name: "local", Path: filepath.Join(dir, "local")}
	rc := makeRunCtx(t, g, proj)

	result, err := runner.UpdateProject(context.Background(), rc, proj)
	require.NoError(t, err)
	assert.True(t, result.Skipped)
	assert.Contains(t, result.SkipReason, "local-only")
}

func TestUpdateProject_SkipsDirtyRepo(t *testing.T) {
	dir := t.TempDir()
	g := newFakeGit()
	projPath := filepath.Join(dir, "myapp")
	g.dirty[projPath] = true
	g.remotes[projPath] = "https://github.com/piatrou/myapp"

	proj := &project.ResolvedProject{Name: "myapp", Path: projPath, Repository: "https://github.com/piatrou/myapp"}
	rc := makeRunCtx(t, g, proj)
	rc.Resolver = conflict.AlwaysSkip()

	result, err := runner.UpdateProject(context.Background(), rc, proj)
	require.NoError(t, err)
	assert.True(t, result.Skipped)
	assert.Contains(t, result.SkipReason, "uncommitted")
}

func TestUpdateProject_DryRun(t *testing.T) {
	dir := t.TempDir()
	g := newFakeGit()
	projPath := filepath.Join(dir, "myapp")
	g.remotes[projPath] = "https://github.com/piatrou/myapp"

	proj := &project.ResolvedProject{Name: "myapp", Path: projPath, Repository: "https://github.com/piatrou/myapp"}
	rc := makeRunCtx(t, g, proj)
	rc.Params.DryRun = true

	_, err := runner.UpdateProject(context.Background(), rc, proj)
	require.NoError(t, err)
	assert.Empty(t, g.pulled, "dry-run must not pull")
}
