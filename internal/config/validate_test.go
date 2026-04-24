package config_test

import (
	"testing"

	"github.com/piatrou/pcli/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidate_Empty(t *testing.T) {
	cfg := &config.Config{}
	assert.NoError(t, config.Validate(cfg))
}

func TestValidate_ValidProject(t *testing.T) {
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
	assert.NoError(t, config.Validate(cfg))
}

func TestValidate_NilNode(t *testing.T) {
	cfg := &config.Config{
		Projects: map[string]*config.ProjectNode{
			"broken": nil,
		},
	}
	assert.Error(t, config.Validate(cfg))
}

func TestValidate_NestedDirectory(t *testing.T) {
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
				},
			},
		},
	}
	assert.NoError(t, config.Validate(cfg))
}

func TestValidate_NestedNilNode(t *testing.T) {
	cfg := &config.Config{
		Projects: map[string]*config.ProjectNode{
			"libs": {
				Kind: config.KindDirectory,
				DirSpec: map[string]*config.ProjectNode{
					"broken": nil,
				},
			},
		},
	}
	err := config.Validate(cfg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "libs/broken")
}
