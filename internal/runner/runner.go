package runner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/piatrou/pcli/internal/config"
	"github.com/piatrou/pcli/internal/conflict"
	"github.com/piatrou/pcli/internal/logging"
	"github.com/piatrou/pcli/internal/plugin"
	"github.com/piatrou/pcli/internal/plugin/builtin/macnotify"
	"github.com/piatrou/pcli/internal/plugin/builtin/update"
	"github.com/piatrou/pcli/internal/plugin/builtin/venv"
	"github.com/piatrou/pcli/internal/project"
	"github.com/piatrou/pcli/internal/vcs"
)

// New builds a RunContext from the loaded config and invocation parameters.
// workdir is passed explicitly so tests can use a temp directory.
func New(cfg *config.Config, workdir string, params InvocationParams) (*RunContext, error) {
	if workdir == "" {
		var err error
		workdir, err = resolveWorkdir(cfg.Global.Workdir)
		if err != nil {
			return nil, err
		}
	}

	all, err := config.Walk(cfg, workdir)
	if err != nil {
		return nil, fmt.Errorf("walking config: %w", err)
	}

	filtered, err := project.Filter(all, params.Filters)
	if err != nil {
		return nil, fmt.Errorf("applying filters: %w", err)
	}

	for _, p := range filtered {
		p.Plugins = applyPluginOverrides(p.Plugins, params.IncludePlugins, params.ExcludePlugins)
	}

	reg := plugin.NewRegistry()
	reg.Register(macnotify.New())
	reg.Register(venv.New())
	reg.Register(update.New())

	dispatcher := plugin.NewDispatcher(
		[]plugin.Plugin{macnotify.New()},
		reg.AllPlugins(),
	)

	rc := &RunContext{
		Projects:   filtered,
		Params:     params,
		Logger:     logging.New(params.Verbose),
		VCS:        vcs.NewGoGit(),
		Resolver:   conflict.Select(params.AlwaysSkip, params.AlwaysOverwrite),
		Dispatcher: dispatcher,
	}
	rc.Dispatch = func(ctx context.Context, h plugin.Hook, p *project.ResolvedProject) error {
		return dispatcher.Dispatch(ctx, h, "", p, params.DryRun)
	}
	dispatcher.SetResolver(rc.Resolver)
	dispatcher.SetUpdateFn(func(ctx context.Context, p *project.ResolvedProject) error {
		_, err := UpdateProject(ctx, rc, p)
		return err
	})
	return rc, nil
}

func ResolveWorkdir(cfgWorkdir string) (string, error) { return resolveWorkdir(cfgWorkdir) }

func resolveWorkdir(cfgWorkdir string) (string, error) {
	if cfgWorkdir == "" {
		return os.Getwd()
	}
	if len(cfgWorkdir) >= 2 && cfgWorkdir[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, cfgWorkdir[2:]), nil
	}
	return cfgWorkdir, nil
}

func applyPluginOverrides(base, include, exclude []string) []string {
	excl := make(map[string]bool, len(exclude))
	for _, e := range exclude {
		excl[e] = true
	}
	result := make([]string, 0, len(base)+len(include))
	seen := make(map[string]bool)
	for _, p := range append(base, include...) {
		if !excl[p] && !seen[p] {
			result = append(result, p)
			seen[p] = true
		}
	}
	return result
}
