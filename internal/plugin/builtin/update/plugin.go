package update

import (
	"fmt"

	"github.com/piatrou/pcli/internal/plugin"
)

type updatePlugin struct{}

func New() plugin.Plugin { return &updatePlugin{} }

func (u *updatePlugin) Name() string { return "update" }
func (u *updatePlugin) Hooks() []plugin.Hook {
	return []plugin.Hook{plugin.HookAfterSync}
}

func (u *updatePlugin) Execute(ctx *plugin.HookContext) error {
	if ctx.UpdateFn == nil {
		return fmt.Errorf("update plugin: UpdateFn not set")
	}
	return ctx.UpdateFn(ctx.Ctx, ctx.Project)
}
