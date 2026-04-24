package runner_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/piatrou/pcli/internal/conflict"
	"github.com/piatrou/pcli/internal/project"
	"github.com/piatrou/pcli/internal/runner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCleanProject_RemovesMatchingFiles(t *testing.T) {
	dir := t.TempDir()
	projPath := filepath.Join(dir, "myapp")
	require.NoError(t, os.MkdirAll(projPath, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(projPath, "foo.tmp"), []byte("x"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(projPath, "keep.go"), []byte("x"), 0644))

	proj := &project.ResolvedProject{
		Name:        "myapp",
		Path:        projPath,
		TmpPatterns: []string{`\.tmp$`},
	}
	g := newFakeGit()
	rc := makeRunCtx(t, g, proj)

	err := runner.CleanProject(context.Background(), rc, proj)
	require.NoError(t, err)
	assert.NoFileExists(t, filepath.Join(projPath, "foo.tmp"))
	assert.FileExists(t, filepath.Join(projPath, "keep.go"))
}

func TestCleanProject_DryRun(t *testing.T) {
	dir := t.TempDir()
	projPath := filepath.Join(dir, "myapp")
	require.NoError(t, os.MkdirAll(projPath, 0755))
	tmpFile := filepath.Join(projPath, "foo.tmp")
	require.NoError(t, os.WriteFile(tmpFile, []byte("x"), 0644))

	proj := &project.ResolvedProject{
		Name:        "myapp",
		Path:        projPath,
		TmpPatterns: []string{`\.tmp$`},
	}
	g := newFakeGit()
	rc := makeRunCtx(t, g, proj)
	rc.Params.DryRun = true

	err := runner.CleanProject(context.Background(), rc, proj)
	require.NoError(t, err)
	assert.FileExists(t, tmpFile, "dry-run must not delete")
}

func TestCleanProject_SafeMode_Skip(t *testing.T) {
	dir := t.TempDir()
	projPath := filepath.Join(dir, "myapp")
	require.NoError(t, os.MkdirAll(projPath, 0755))
	tmpFile := filepath.Join(projPath, "foo.tmp")
	require.NoError(t, os.WriteFile(tmpFile, []byte("x"), 0644))

	proj := &project.ResolvedProject{
		Name:        "myapp",
		Path:        projPath,
		TmpPatterns: []string{`\.tmp$`},
	}
	g := newFakeGit()
	rc := makeRunCtx(t, g, proj)
	rc.Resolver = conflict.AlwaysSkip()
	rc.Params.Safe = true

	err := runner.CleanProject(context.Background(), rc, proj)
	require.NoError(t, err)
	assert.FileExists(t, tmpFile, "file must be kept when skip is chosen")
}
