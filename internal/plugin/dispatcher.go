package plugin

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/piatrou/pcli/internal/conflict"
	"github.com/piatrou/pcli/internal/project"
)

// Dispatcher fires hooks for the appropriate plugins.
type Dispatcher struct {
	global     []Plugin
	registered map[string]Plugin
	updateFn   func(context.Context, *project.ResolvedProject) error
	resolver   conflict.Resolver
}

// NewDispatcher creates a Dispatcher.
// globalPlugins are called for OnStart/OnFinish (nil project).
// allPlugins is the pool available for per-project hooks.
func NewDispatcher(globalPlugins, allPlugins []Plugin) *Dispatcher {
	registered := make(map[string]Plugin, len(allPlugins))
	for _, p := range allPlugins {
		registered[p.Name()] = p
	}
	return &Dispatcher{global: globalPlugins, registered: registered}
}

// SetUpdateFn injects the runner's UpdateProject function so the `update`
// plugin can call it without a circular import.
func (d *Dispatcher) SetUpdateFn(fn func(context.Context, *project.ResolvedProject) error) {
	d.updateFn = fn
}

// SetResolver injects the conflict resolver so plugins can prompt the user.
func (d *Dispatcher) SetResolver(r conflict.Resolver) {
	d.resolver = r
}

// Dispatch calls all plugins that declared hook h and are applicable for proj.
// proj is nil for OnStart/OnFinish.
func (d *Dispatcher) Dispatch(ctx context.Context, h Hook, command string, proj *project.ResolvedProject, dryRun bool) error {
	hctx := &HookContext{
		Ctx:      ctx,
		Hook:     h,
		Command:  command,
		Project:  proj,
		Logger:   slog.Default(),
		DryRun:   dryRun,
		Resolver: d.resolver,
		UpdateFn: d.updateFn,
	}

	if proj == nil {
		for _, p := range d.global {
			if !declares(p, h) {
				continue
			}
			if err := p.Execute(hctx); err != nil {
				return fmt.Errorf("plugin %s hook %s: %w", p.Name(), h, err)
			}
		}
		return nil
	}

	for _, name := range proj.Plugins {
		p, ok := d.registered[name]
		if !ok {
			continue
		}
		if !declares(p, h) {
			continue
		}
		if err := p.Execute(hctx); err != nil {
			return fmt.Errorf("plugin %s hook %s on %s: %w", name, h, proj.Name, err)
		}
	}
	return nil
}

func declares(p Plugin, h Hook) bool {
	for _, declared := range p.Hooks() {
		if declared == h {
			return true
		}
	}
	return false
}
