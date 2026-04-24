package plugin_test

import (
	"testing"

	"github.com/piatrou/pcli/internal/plugin"
	"github.com/piatrou/pcli/internal/project"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegistry_ResolveForProject(t *testing.T) {
	reg := plugin.NewRegistry()
	reg.Register(&dummyPlugin{})

	proj := &project.ResolvedProject{Plugins: []string{"dummy"}}
	plugins, err := reg.Resolve(proj, nil, nil)
	require.NoError(t, err)
	require.Len(t, plugins, 1)
	assert.Equal(t, "dummy", plugins[0].Name())
}

func TestRegistry_IncludePlugins(t *testing.T) {
	reg := plugin.NewRegistry()
	reg.Register(&dummyPlugin{})

	proj := &project.ResolvedProject{Plugins: nil}
	plugins, err := reg.Resolve(proj, []string{"dummy"}, nil)
	require.NoError(t, err)
	assert.Len(t, plugins, 1)
}

func TestRegistry_ExcludePlugins(t *testing.T) {
	reg := plugin.NewRegistry()
	reg.Register(&dummyPlugin{})

	proj := &project.ResolvedProject{Plugins: []string{"dummy"}}
	plugins, err := reg.Resolve(proj, nil, []string{"dummy"})
	require.NoError(t, err)
	assert.Empty(t, plugins)
}

func TestRegistry_UnknownPlugin_IsIgnored(t *testing.T) {
	reg := plugin.NewRegistry()
	proj := &project.ResolvedProject{Plugins: []string{"nonexistent"}}
	plugins, err := reg.Resolve(proj, nil, nil)
	require.NoError(t, err)
	_ = plugins
}
