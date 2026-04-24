package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/piatrou/pcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiscover_LocalFile(t *testing.T) {
	dir := t.TempDir()
	yaml := filepath.Join(dir, "projects.yaml")
	require.NoError(t, os.WriteFile(yaml, []byte("projects: {}"), 0644))

	orig, _ := os.Getwd()
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { os.Chdir(orig) })

	path, err := config.Discover()
	require.NoError(t, err)
	// Compare resolved paths to handle symlinks on macOS
	pathAbs, _ := filepath.EvalSymlinks(path)
	yamlAbs, _ := filepath.EvalSymlinks(yaml)
	assert.Equal(t, yamlAbs, pathAbs)
}

func TestDiscover_GlobalFile(t *testing.T) {
	// Point HOME to a temp dir so ~/.config/pcli.yaml resolves predictably
	home := t.TempDir()
	cfgDir := filepath.Join(home, ".config")
	require.NoError(t, os.MkdirAll(cfgDir, 0755))
	yaml := filepath.Join(cfgDir, "pcli.yaml")
	require.NoError(t, os.WriteFile(yaml, []byte("projects: {}"), 0644))

	t.Setenv("HOME", home)

	// Ensure no local projects.yaml exists
	dir := t.TempDir()
	orig, _ := os.Getwd()
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { os.Chdir(orig) })

	path, err := config.Discover()
	require.NoError(t, err)
	assert.Equal(t, yaml, path)
}

func TestDiscover_NotFound(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	dir := t.TempDir()
	orig, _ := os.Getwd()
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { os.Chdir(orig) })

	_, err := config.Discover()
	assert.ErrorIs(t, err, config.ErrConfigNotFound)
}

func TestDiscover_LocalTakesPrecedence(t *testing.T) {
	home := t.TempDir()
	cfgDir := filepath.Join(home, ".config")
	require.NoError(t, os.MkdirAll(cfgDir, 0755))
	globalYAML := filepath.Join(cfgDir, "pcli.yaml")
	require.NoError(t, os.WriteFile(globalYAML, []byte("projects: {}"), 0644))
	t.Setenv("HOME", home)

	dir := t.TempDir()
	localYAML := filepath.Join(dir, "projects.yaml")
	require.NoError(t, os.WriteFile(localYAML, []byte("projects: {}"), 0644))
	orig, _ := os.Getwd()
	require.NoError(t, os.Chdir(dir))
	t.Cleanup(func() { os.Chdir(orig) })

	path, err := config.Discover()
	require.NoError(t, err)
	// Compare resolved paths to handle symlinks on macOS
	pathAbs, _ := filepath.EvalSymlinks(path)
	yamlAbs, _ := filepath.EvalSymlinks(localYAML)
	assert.Equal(t, yamlAbs, pathAbs)
}

func TestLoad_Valid(t *testing.T) {
	f := filepath.Join(t.TempDir(), "projects.yaml")
	require.NoError(t, os.WriteFile(f, []byte(`
projects:
  myapp:
    spec:
      repository: https://github.com/piatrou/myapp
`), 0644))

	cfg, err := config.Load(f)
	require.NoError(t, err)
	require.Contains(t, cfg.Projects, "myapp")
	assert.Equal(t, "https://github.com/piatrou/myapp", cfg.Projects["myapp"].ProjSpec.Repository)
}

func TestLoad_InvalidYAML(t *testing.T) {
	f := filepath.Join(t.TempDir(), "projects.yaml")
	require.NoError(t, os.WriteFile(f, []byte(`{bad yaml`), 0644))

	_, err := config.Load(f)
	assert.Error(t, err)
}
