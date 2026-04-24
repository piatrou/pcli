package runner_test

import (
	"testing"

	"github.com/piatrou/pcli/internal/config"
	"github.com/piatrou/pcli/internal/runner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNew_BasicWalkAndFilter(t *testing.T) {
	cfg := &config.Config{
		Projects: map[string]*config.ProjectNode{
			"myapp": {Kind: config.KindProject},
			"utils": {Kind: config.KindProject},
		},
	}
	params := runner.InvocationParams{
		Filters: []string{"myapp"},
	}
	ctx, err := runner.New(cfg, "/workdir", params)
	require.NoError(t, err)
	require.Len(t, ctx.Projects, 1)
	assert.Equal(t, "myapp", ctx.Projects[0].Name)
}

func TestNew_NoFilter_ReturnsAll(t *testing.T) {
	cfg := &config.Config{
		Projects: map[string]*config.ProjectNode{
			"a": {Kind: config.KindProject},
			"b": {Kind: config.KindProject},
		},
	}
	ctx, err := runner.New(cfg, "/workdir", runner.InvocationParams{})
	require.NoError(t, err)
	assert.Len(t, ctx.Projects, 2)
}

func TestNew_InvalidFilter(t *testing.T) {
	cfg := &config.Config{
		Projects: map[string]*config.ProjectNode{"a": {Kind: config.KindProject}},
	}
	_, err := runner.New(cfg, "/workdir", runner.InvocationParams{Filters: []string{"[invalid"}})
	assert.Error(t, err)
}
