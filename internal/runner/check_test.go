package runner_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/piatrou/pcli/internal/project"
	"github.com/piatrou/pcli/internal/runner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckProject_Clean(t *testing.T) {
	dir := t.TempDir()
	g := newFakeGit()
	proj := &project.ResolvedProject{
		Name:       "myapp",
		Path:       filepath.Join(dir, "myapp"),
		Repository: "https://github.com/piatrou/myapp",
	}
	rc := makeRunCtx(t, g, proj)

	dirty, err := runner.CheckProject(context.Background(), rc, proj)
	require.NoError(t, err)
	assert.False(t, dirty)
}

func TestCheckProject_Dirty(t *testing.T) {
	dir := t.TempDir()
	g := newFakeGit()
	projPath := filepath.Join(dir, "myapp")
	g.dirty[projPath] = true

	proj := &project.ResolvedProject{Name: "myapp", Path: projPath, Repository: "https://github.com/piatrou/myapp"}
	rc := makeRunCtx(t, g, proj)

	dirty, err := runner.CheckProject(context.Background(), rc, proj)
	require.NoError(t, err)
	assert.True(t, dirty)
}

func TestCheckProject_LocalOnly(t *testing.T) {
	dir := t.TempDir()
	g := newFakeGit()
	proj := &project.ResolvedProject{Name: "local", Path: filepath.Join(dir, "local")}
	rc := makeRunCtx(t, g, proj)

	dirty, err := runner.CheckProject(context.Background(), rc, proj)
	require.NoError(t, err)
	assert.False(t, dirty, "local-only projects cannot be dirty")
}
