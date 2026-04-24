package macnotify

import (
	"fmt"
	"os/exec"
	"runtime"

	"github.com/piatrou/pcli/internal/plugin"
)

type Plugin struct{}

func New() plugin.Plugin { return &Plugin{} }

func (p *Plugin) Name() string { return "mac_notify" }
func (p *Plugin) Hooks() []plugin.Hook {
	return []plugin.Hook{plugin.HookOnFinish}
}

func (p *Plugin) Execute(ctx *plugin.HookContext) error {
	if runtime.GOOS != "darwin" {
		return nil
	}
	msg := fmt.Sprintf("pcli %s completed", ctx.Command)
	script := fmt.Sprintf(`display notification "%s" with title "pcli"`, msg)
	cmd := exec.CommandContext(ctx.Ctx, "osascript", "-e", script)
	if err := cmd.Run(); err != nil {
		ctx.Logger.Warn("mac_notify: osascript failed", "err", err)
	}
	return nil
}
