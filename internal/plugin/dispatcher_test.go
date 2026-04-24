package plugin_test

import (
	"context"
	"errors"
	"testing"

	"github.com/piatrou/pcli/internal/plugin"
	"github.com/piatrou/pcli/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type recordPlugin struct {
	name  string
	hooks []plugin.Hook
	calls []*plugin.HookContext
	err   error
}

func (r *recordPlugin) Name() string         { return r.name }
func (r *recordPlugin) Hooks() []plugin.Hook { return r.hooks }
func (r *recordPlugin) Execute(ctx *plugin.HookContext) error {
	r.calls = append(r.calls, ctx)
	return r.err
}

func TestDispatcher_FiresForMatchingHook(t *testing.T) {
	rec := &recordPlugin{name: "rec", hooks: []plugin.Hook{plugin.HookAfterSync}}
	d := plugin.NewDispatcher(nil, []plugin.Plugin{rec})

	proj := &project.ResolvedProject{Name: "myapp", Plugins: []string{"rec"}}
	err := d.Dispatch(context.Background(), plugin.HookAfterSync, "sync", proj, false)
	require.NoError(t, err)
	assert.Len(t, rec.calls, 1)
	assert.Equal(t, "myapp", rec.calls[0].Project.Name)
}

func TestDispatcher_SkipsUnrelatedHook(t *testing.T) {
	rec := &recordPlugin{name: "rec", hooks: []plugin.Hook{plugin.HookAfterSync}}
	d := plugin.NewDispatcher(nil, []plugin.Plugin{rec})

	proj := &project.ResolvedProject{Name: "myapp", Plugins: []string{"rec"}}
	err := d.Dispatch(context.Background(), plugin.HookOnFinish, "sync", proj, false)
	require.NoError(t, err)
	assert.Empty(t, rec.calls)
}

func TestDispatcher_PluginNotInProjectList_IsSkipped(t *testing.T) {
	rec := &recordPlugin{name: "rec", hooks: []plugin.Hook{plugin.HookAfterSync}}
	d := plugin.NewDispatcher(nil, []plugin.Plugin{rec})

	proj := &project.ResolvedProject{Name: "myapp", Plugins: nil}
	err := d.Dispatch(context.Background(), plugin.HookAfterSync, "sync", proj, false)
	require.NoError(t, err)
	assert.Empty(t, rec.calls)
}

func TestDispatcher_PropagatesError(t *testing.T) {
	rec := &recordPlugin{
		name:  "rec",
		hooks: []plugin.Hook{plugin.HookAfterSync},
		err:   errors.New("plugin failure"),
	}
	d := plugin.NewDispatcher(nil, []plugin.Plugin{rec})
	proj := &project.ResolvedProject{Name: "myapp", Plugins: []string{"rec"}}
	err := d.Dispatch(context.Background(), plugin.HookAfterSync, "sync", proj, false)
	assert.ErrorContains(t, err, "plugin failure")
}

func TestDispatcher_OnStartOnFinish_NilProject(t *testing.T) {
	rec := &recordPlugin{name: "global", hooks: []plugin.Hook{plugin.HookOnStart, plugin.HookOnFinish}}
	d := plugin.NewDispatcher([]plugin.Plugin{rec}, nil)

	err := d.Dispatch(context.Background(), plugin.HookOnStart, "sync", nil, false)
	require.NoError(t, err)
	assert.Len(t, rec.calls, 1)
	assert.Nil(t, rec.calls[0].Project)
}
