package plugin

import (
	"context"
	"log/slog"

	"github.com/piatrou/pcli/internal/conflict"
	"github.com/piatrou/pcli/internal/project"
)

type Hook string

const (
	HookOnStart      Hook = "OnStart"
	HookOnFinish     Hook = "OnFinish"
	HookBeforeSync   Hook = "BeforeSync"
	HookAfterSync    Hook = "AfterSync"
	HookBeforeUpdate Hook = "BeforeUpdate"
	HookAfterUpdate  Hook = "AfterUpdate"
	HookBeforeCheck  Hook = "BeforeCheck"
	HookAfterCheck   Hook = "AfterCheck"
	HookBeforeClean  Hook = "BeforeClean"
	HookAfterClean   Hook = "AfterClean"
)

// HookContext carries all information a plugin needs.
type HookContext struct {
	Ctx     context.Context
	Hook    Hook
	Command string
	Project *project.ResolvedProject
	Logger   *slog.Logger
	DryRun   bool
	Resolver conflict.Resolver
	// UpdateFn allows plugins to trigger update logic without importing runner.
	UpdateFn func(ctx context.Context, p *project.ResolvedProject) error
}

// HookContextJSON is the wire format for exec-based third-party plugins.
type HookContextJSON struct {
	Hook        string         `json:"hook"`
	Command     string         `json:"command"`
	ProjectName string         `json:"project_name,omitempty"`
	ProjectPath string         `json:"project_path,omitempty"`
	Repository  string         `json:"repository,omitempty"`
	Options     map[string]any `json:"options,omitempty"`
	DryRun      bool           `json:"dry_run"`
}

func (hc *HookContext) ToJSON() HookContextJSON {
	j := HookContextJSON{
		Hook:    string(hc.Hook),
		Command: hc.Command,
		DryRun:  hc.DryRun,
	}
	if hc.Project != nil {
		j.ProjectName = hc.Project.Name
		j.ProjectPath = hc.Project.Path
		j.Repository = hc.Project.Repository
		j.Options = hc.Project.Options
	}
	return j
}

// Plugin is implemented by both compiled-in plugins and exec-plugin wrappers.
type Plugin interface {
	Name() string
	Hooks() []Hook
	Execute(ctx *HookContext) error
}
