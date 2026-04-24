package runner

import (
	"log/slog"

	"github.com/piatrou/pcli/internal/project"
)

// InvocationParams holds parsed global CLI flags for the current invocation.
type InvocationParams struct {
	Verbose         int
	Filters         []string
	AlwaysSkip      bool
	AlwaysOverwrite bool
	IncludePlugins  []string
	ExcludePlugins  []string
	DryRun          bool
}

// RunContext is passed to every command handler. It carries resolved projects,
// flags, and injectable services (logger, VCS, resolver, dispatcher).
type RunContext struct {
	Projects []*project.ResolvedProject
	Params   InvocationParams
	Logger   *slog.Logger
}
