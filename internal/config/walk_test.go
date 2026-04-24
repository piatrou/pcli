package config_test

import (
	"path/filepath"
	"testing"

	"github.com/piatrou/pcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWalk_FlatProjects(t *testing.T) {
	cfg := &config.Config{
		Projects: map[string]*config.ProjectNode{
			"myapp": {
				Kind: config.KindProject,
				ProjSpec: &config.ProjectParameters{
					Repository: "https://github.com/piatrou/myapp",
				},
			},
		},
	}
	projects, err := config.Walk(cfg, "/home/user/projects")
	require.NoError(t, err)
	require.Len(t, projects, 1)
	assert.Equal(t, "myapp", projects[0].Name)
	assert.Equal(t, filepath.Join("/home/user/projects", "myapp"), projects[0].Path)
	assert.Equal(t, "https://github.com/piatrou/myapp", projects[0].Repository)
}

func TestWalk_NestedDirectory(t *testing.T) {
	cfg := &config.Config{
		Projects: map[string]*config.ProjectNode{
			"libs": {
				Kind: config.KindDirectory,
				DirSpec: map[string]*config.ProjectNode{
					"utils": {
						Kind: config.KindProject,
						ProjSpec: &config.ProjectParameters{
							Repository: "https://github.com/piatrou/utils",
						},
					},
					"core": {
						Kind: config.KindProject,
					},
				},
			},
		},
	}
	projects, err := config.Walk(cfg, "/workdir")
	require.NoError(t, err)
	require.Len(t, projects, 2)

	names := map[string]bool{}
	for _, p := range projects {
		names[p.Name] = true
	}
	assert.True(t, names["libs/utils"])
	assert.True(t, names["libs/core"])
}

func TestWalk_EmptyDirectory(t *testing.T) {
	cfg := &config.Config{
		Projects: map[string]*config.ProjectNode{
			"empty-dir": {Kind: config.KindDirectory},
		},
	}
	projects, err := config.Walk(cfg, "/workdir")
	require.NoError(t, err)
	assert.Empty(t, projects)
}

func TestWalk_GlobalDefaultsMerged(t *testing.T) {
	cfg := &config.Config{
		Global: config.Global{
			Project: &config.ProjectParameters{
				Plugins: []string{"venv"},
				Tmp:     []string{".cache"},
			},
		},
		Projects: map[string]*config.ProjectNode{
			"myapp": {Kind: config.KindProject},
		},
	}
	projects, err := config.Walk(cfg, "/workdir")
	require.NoError(t, err)
	require.Len(t, projects, 1)
	assert.Contains(t, projects[0].Plugins, "venv")
	assert.Contains(t, projects[0].TmpPatterns, ".cache")
}

func TestWalk_ProjectSpecOverridesGlobal(t *testing.T) {
	cfg := &config.Config{
		Global: config.Global{
			Project: &config.ProjectParameters{
				Repository: "https://global-default.com/repo",
				Plugins:    []string{"venv"},
			},
		},
		Projects: map[string]*config.ProjectNode{
			"myapp": {
				Kind: config.KindProject,
				ProjSpec: &config.ProjectParameters{
					Repository: "https://github.com/piatrou/myapp",
					Plugins:    []string{"update"},
				},
			},
		},
	}
	projects, err := config.Walk(cfg, "/workdir")
	require.NoError(t, err)
	require.Len(t, projects, 1)
	assert.Equal(t, "https://github.com/piatrou/myapp", projects[0].Repository)
	assert.Contains(t, projects[0].Plugins, "venv")
	assert.Contains(t, projects[0].Plugins, "update")
}
