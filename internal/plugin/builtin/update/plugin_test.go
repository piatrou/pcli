package update_test

import (
	"context"
	"errors"
	"testing"

	"github.com/piatrou/pcli/internal/plugin"
	"github.com/piatrou/pcli/internal/plugin/builtin/update"
	"github.com/piatrou/pcli/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdate_CallsUpdateFn(t *testing.T) {
	called := false
	var calledProject *project.ResolvedProject

	proj := &project.ResolvedProject{Name: "myapp", Path: "/tmp/myapp"}
	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterSync,
		Command: "sync",
		Project: proj,
		UpdateFn: func(c context.Context, p *project.ResolvedProject) error {
			called = true
			calledProject = p
			return nil
		},
	}

	p := update.New()
	require.NoError(t, p.Execute(ctx))
	assert.True(t, called)
	assert.Equal(t, proj, calledProject)
}

func TestUpdate_PropagatesUpdateFnError(t *testing.T) {
	boom := errors.New("update failed")
	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterSync,
		Command: "sync",
		Project: &project.ResolvedProject{Name: "myapp"},
		UpdateFn: func(c context.Context, p *project.ResolvedProject) error {
			return boom
		},
	}

	p := update.New()
	err := p.Execute(ctx)
	assert.ErrorIs(t, err, boom)
}

func TestUpdate_NoUpdateFn_ReturnsError(t *testing.T) {
	ctx := &plugin.HookContext{
		Ctx:     context.Background(),
		Hook:    plugin.HookAfterSync,
		Command: "sync",
		Project: &project.ResolvedProject{Name: "myapp"},
	}

	p := update.New()
	err := p.Execute(ctx)
	assert.Error(t, err)
}

func TestUpdate_Name(t *testing.T) {
	p := update.New()
	assert.Equal(t, "update", p.Name())
}

func TestUpdate_Hooks(t *testing.T) {
	p := update.New()
	assert.Equal(t, []plugin.Hook{plugin.HookAfterSync}, p.Hooks())
}
