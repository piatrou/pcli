package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/piatrou/pcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInsertProject_TopLevel(t *testing.T) {
	cfg := &config.Config{Projects: map[string]*config.ProjectNode{}}
	params := &config.ProjectParameters{Repository: "git@github.com:user/myapp.git"}

	require.NoError(t, config.InsertProject(cfg, []string{"myapp"}, params))

	node, ok := cfg.Projects["myapp"]
	require.True(t, ok, "project node must exist")
	assert.Equal(t, config.KindProject, node.Kind)
	require.NotNil(t, node.ProjSpec)
	assert.Equal(t, "git@github.com:user/myapp.git", node.ProjSpec.Repository)
}

func TestInsertProject_Nested_CreatesDirectory(t *testing.T) {
	cfg := &config.Config{Projects: map[string]*config.ProjectNode{}}
	params := &config.ProjectParameters{Repository: "git@github.com:user/myapp.git"}

	require.NoError(t, config.InsertProject(cfg, []string{"personal", "myapp"}, params))

	dir, ok := cfg.Projects["personal"]
	require.True(t, ok, "directory node must exist")
	assert.Equal(t, config.KindDirectory, dir.Kind)
	require.NotNil(t, dir.DirSpec)

	node, ok := dir.DirSpec["myapp"]
	require.True(t, ok, "nested project must exist")
	assert.Equal(t, config.KindProject, node.Kind)
	require.NotNil(t, node.ProjSpec)
	assert.Equal(t, "git@github.com:user/myapp.git", node.ProjSpec.Repository)
}

func TestInsertProject_Nested_ExistingDirectory(t *testing.T) {
	existing := &config.ProjectNode{
		Kind:    config.KindProject,
		ProjSpec: &config.ProjectParameters{Repository: "git@github.com:user/other.git"},
	}
	cfg := &config.Config{
		Projects: map[string]*config.ProjectNode{
			"personal": {
				Kind:    config.KindDirectory,
				DirSpec: map[string]*config.ProjectNode{"other": existing},
			},
		},
	}
	params := &config.ProjectParameters{Repository: "git@github.com:user/myapp.git"}

	require.NoError(t, config.InsertProject(cfg, []string{"personal", "myapp"}, params))

	dir := cfg.Projects["personal"]
	assert.Len(t, dir.DirSpec, 2)
	assert.NotNil(t, dir.DirSpec["other"])
	assert.NotNil(t, dir.DirSpec["myapp"])
}

func TestInsertProject_ErrorOnDuplicate(t *testing.T) {
	cfg := &config.Config{
		Projects: map[string]*config.ProjectNode{
			"myapp": {Kind: config.KindProject},
		},
	}
	err := config.InsertProject(cfg, []string{"myapp"}, &config.ProjectParameters{})
	assert.Error(t, err)
}

func TestInsertProject_ErrorWhenPathSegmentIsProject(t *testing.T) {
	cfg := &config.Config{
		Projects: map[string]*config.ProjectNode{
			"personal": {Kind: config.KindProject},
		},
	}
	err := config.InsertProject(cfg, []string{"personal", "myapp"}, &config.ProjectParameters{})
	assert.Error(t, err)
}

func TestInsertProject_NilProjectsMap(t *testing.T) {
	cfg := &config.Config{}
	require.NoError(t, config.InsertProject(cfg, []string{"myapp"}, &config.ProjectParameters{}))
	assert.NotNil(t, cfg.Projects["myapp"])
}

func TestWrite_RoundTrip(t *testing.T) {
	cfg := &config.Config{
		Global: config.Global{Workdir: "~/projects"},
		Projects: map[string]*config.ProjectNode{
			"myapp": {
				Kind: config.KindProject,
				ProjSpec: &config.ProjectParameters{
					Repository: "git@github.com:user/myapp.git",
				},
			},
		},
	}

	path := filepath.Join(t.TempDir(), "projects.yaml")
	require.NoError(t, config.Write(cfg, path))

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.NotEmpty(t, data)

	loaded, err := config.Load(path)
	require.NoError(t, err)
	assert.Equal(t, cfg.Global.Workdir, loaded.Global.Workdir)
	node, ok := loaded.Projects["myapp"]
	require.True(t, ok)
	assert.Equal(t, config.KindProject, node.Kind)
	assert.Equal(t, "git@github.com:user/myapp.git", node.ProjSpec.Repository)
}

func TestWrite_CreatesFile(t *testing.T) {
	cfg := &config.Config{Projects: map[string]*config.ProjectNode{}}
	path := filepath.Join(t.TempDir(), "new.yaml")
	require.NoError(t, config.Write(cfg, path))
	_, err := os.Stat(path)
	assert.NoError(t, err)
}
