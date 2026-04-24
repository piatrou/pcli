package cli_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/piatrou/pcli/internal/cli"
	"github.com/piatrou/pcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunAdd_InsertsAndWritesConfig(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "projects.yaml")
	cfg := &config.Config{Projects: map[string]*config.ProjectNode{}}
	require.NoError(t, config.Write(cfg, cfgPath))

	cloneCalls := 0
	err := cli.RunAdd(context.Background(), cfg, cfgPath, dir, "git@github.com:user/myapp.git", []string{"myapp"}, false,
		func(dest, url string) error { cloneCalls++; return nil },
	)
	require.NoError(t, err)

	loaded, err := config.Load(cfgPath)
	require.NoError(t, err)
	node, ok := loaded.Projects["myapp"]
	require.True(t, ok)
	assert.Equal(t, config.KindProject, node.Kind)
	assert.Equal(t, "git@github.com:user/myapp.git", node.ProjSpec.Repository)
	assert.Equal(t, 1, cloneCalls)
}

func TestRunAdd_NoClone_SkipsClone(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "projects.yaml")
	cfg := &config.Config{Projects: map[string]*config.ProjectNode{}}
	require.NoError(t, config.Write(cfg, cfgPath))

	cloneCalled := false
	err := cli.RunAdd(context.Background(), cfg, cfgPath, dir, "git@github.com:user/myapp.git", []string{"myapp"}, true,
		func(dest, url string) error { cloneCalled = true; return nil },
	)
	require.NoError(t, err)
	assert.False(t, cloneCalled, "clone must not be called when noClone is true")
}

func TestRunAdd_ClonesIntoCorrectPath(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "projects.yaml")
	cfg := &config.Config{Projects: map[string]*config.ProjectNode{}}
	require.NoError(t, config.Write(cfg, cfgPath))

	var gotDest, gotURL string
	err := cli.RunAdd(context.Background(), cfg, cfgPath, dir, "git@github.com:user/myapp.git", []string{"myapp"}, false,
		func(dest, url string) error {
			gotDest = dest
			gotURL = url
			return nil
		},
	)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "myapp"), gotDest)
	assert.Equal(t, "git@github.com:user/myapp.git", gotURL)
}

func TestRunAdd_NestedPath_ClonesCorrectly(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "projects.yaml")
	cfg := &config.Config{Projects: map[string]*config.ProjectNode{}}
	require.NoError(t, config.Write(cfg, cfgPath))

	var gotDest string
	err := cli.RunAdd(context.Background(), cfg, cfgPath, dir, "git@github.com:user/myapp.git", []string{"personal", "myapp"}, false,
		func(dest, url string) error {
			gotDest = dest
			return nil
		},
	)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "personal", "myapp"), gotDest)

	loaded, err := config.Load(cfgPath)
	require.NoError(t, err)
	dir2, ok := loaded.Projects["personal"]
	require.True(t, ok)
	assert.Equal(t, config.KindDirectory, dir2.Kind)
	assert.NotNil(t, dir2.DirSpec["myapp"])
}

func TestRunAdd_CreatesMissingParentDir(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "projects.yaml")
	cfg := &config.Config{Projects: map[string]*config.ProjectNode{}}
	require.NoError(t, config.Write(cfg, cfgPath))

	err := cli.RunAdd(context.Background(), cfg, cfgPath, dir, "git@github.com:user/myapp.git", []string{"personal", "myapp"}, true, nil)
	require.NoError(t, err)

	info, err := os.Stat(filepath.Join(dir, "personal"))
	require.NoError(t, err)
	assert.True(t, info.IsDir())
}
