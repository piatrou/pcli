package exec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"

	"github.com/piatrou/pcli/internal/plugin"
)

type execPlugin struct {
	name     string
	execPath string
	hooks    []plugin.Hook
}

type describeResponse struct {
	Hooks []string `json:"hooks"`
}

type executeResponse struct {
	Error string `json:"error"`
}

// Discover looks for `pcli-<name>` on PATH. Returns (nil, nil) if not found.
func Discover(name string) (plugin.Plugin, error) {
	execPath, err := exec.LookPath("pcli-" + name)
	if err != nil {
		return nil, nil
	}

	out, err := exec.Command(execPath, "describe").Output()
	if err != nil {
		return nil, fmt.Errorf("calling pcli-%s describe: %w", name, err)
	}

	var resp describeResponse
	if err := json.Unmarshal(out, &resp); err != nil {
		return nil, fmt.Errorf("parsing pcli-%s describe response: %w", name, err)
	}

	hooks := make([]plugin.Hook, len(resp.Hooks))
	for i, h := range resp.Hooks {
		hooks[i] = plugin.Hook(h)
	}

	return &execPlugin{name: name, execPath: execPath, hooks: hooks}, nil
}

func (p *execPlugin) Name() string         { return p.name }
func (p *execPlugin) Hooks() []plugin.Hook { return p.hooks }

func (p *execPlugin) Execute(ctx *plugin.HookContext) error {
	payload, err := json.Marshal(ctx.ToJSON())
	if err != nil {
		return fmt.Errorf("marshalling hook context for pcli-%s: %w", p.name, err)
	}

	cmd := exec.CommandContext(ctx.Ctx, p.execPath, "execute")
	cmd.Stdin = bytes.NewReader(payload)
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("pcli-%s execute failed: %w", p.name, err)
	}

	var resp executeResponse
	if err := json.Unmarshal(out, &resp); err != nil {
		return fmt.Errorf("parsing pcli-%s execute response: %w", p.name, err)
	}
	if resp.Error != "" {
		return fmt.Errorf("pcli-%s: %s", p.name, resp.Error)
	}
	return nil
}
