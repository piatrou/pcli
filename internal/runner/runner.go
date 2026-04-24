package runner

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/piatrou/pcli/internal/config"
	"github.com/piatrou/pcli/internal/logging"
	"github.com/piatrou/pcli/internal/project"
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

	return &RunContext{
		Projects: filtered,
		Params:   params,
		Logger:   logging.New(params.Verbose),
	}, nil
}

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

// Logf is a convenience helper for command implementations.
func (rc *RunContext) Logf(level slog.Level, msg string, args ...any) {
	rc.Logger.Log(nil, level, msg, args...)
}
