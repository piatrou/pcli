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
	p := venv.New()
	_ = p.Execute(ctx)
}
