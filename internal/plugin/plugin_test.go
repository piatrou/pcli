package plugin_test

import (
	"testing"

	"github.com/piatrou/pcli/internal/plugin"
	"github.com/stretchr/testify/assert"
)

type dummyPlugin struct{ calls []string }

func (d *dummyPlugin) Name() string         { return "dummy" }
func (d *dummyPlugin) Hooks() []plugin.Hook { return []plugin.Hook{plugin.HookOnFinish} }
func (d *dummyPlugin) Execute(ctx *plugin.HookContext) error {
	d.calls = append(d.calls, string(ctx.Hook))
	return nil
}

func TestPlugin_Interface(t *testing.T) {
	var p plugin.Plugin = &dummyPlugin{}
	assert.Equal(t, "dummy", p.Name())
	assert.Equal(t, []plugin.Hook{plugin.HookOnFinish}, p.Hooks())
}

func TestHookContext_Fields(t *testing.T) {
	ctx := &plugin.HookContext{
		Hook:    plugin.HookAfterSync,
		Command: "sync",
		DryRun:  true,
	}
	assert.Equal(t, plugin.HookAfterSync, ctx.Hook)
	assert.Equal(t, "sync", ctx.Command)
	assert.True(t, ctx.DryRun)
}
