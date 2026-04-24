package runner

import (
	"context"
	"log/slog"

	"github.com/piatrou/pcli/internal/conflict"
	"github.com/piatrou/pcli/internal/plugin"
	"github.com/piatrou/pcli/internal/project"
	"github.com/piatrou/pcli/internal/vcs"
)

type InvocationParams struct {
	Verbose         int
	Filters         []string
	AlwaysSkip      bool
	AlwaysOverwrite bool
	IncludePlugins  []string
	ExcludePlugins  []string
	DryRun          bool
	Safe            bool
}

type RunContext struct {
	Projects   []*project.ResolvedProject
	Params     InvocationParams
	Logger     *slog.Logger
	VCS        vcs.Git
	Resolver   conflict.Resolver
	Dispatcher *plugin.Dispatcher
	Dispatch   func(ctx context.Context, h plugin.Hook, p *project.ResolvedProject) error
}

func (rc *RunContext) Logf(level slog.Level, msg string, args ...any) {
	rc.Logger.Log(nil, level, msg, args...)
}
