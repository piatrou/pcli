package runner

import (
	"context"
	"fmt"

	"github.com/piatrou/pcli/internal/conflict"
	"github.com/piatrou/pcli/internal/plugin"
	"github.com/piatrou/pcli/internal/project"
)

type UpdateResult struct {
	Name       string
	Branch     string
	Skipped    bool
	SkipReason string
}

// UpdateProject pulls the latest commit for p.
func UpdateProject(ctx context.Context, rc *RunContext, p *project.ResolvedProject) (UpdateResult, error) {
	if rc.Dispatch != nil {
		if err := rc.Dispatch(ctx, plugin.HookBeforeUpdate, p); err != nil {
			return UpdateResult{}, err
		}
	}
	result, err := doUpdate(ctx, rc, p)
	if err != nil {
		return UpdateResult{}, err
	}
	if rc.Dispatch != nil && !result.Skipped {
		if err := rc.Dispatch(ctx, plugin.HookAfterUpdate, p); err != nil {
			return UpdateResult{}, err
		}
	}
	return result, nil
}

func doUpdate(ctx context.Context, rc *RunContext, p *project.ResolvedProject) (UpdateResult, error) {
	log := rc.Logger.With("project", p.Name)

	if p.Repository == "" {
		return UpdateResult{Name: p.Name, Skipped: true, SkipReason: "local-only project"}, nil
	}

	dirty, err := rc.VCS.IsDirty(p.Path)
	if err != nil {
		return UpdateResult{}, fmt.Errorf("checking dirty state of %s: %w", p.Name, err)
	}
	if dirty {
		decision, err := rc.Resolver.Resolve(ctx, conflict.Conflict{
			Path:    p.Path,
			Kind:    "uncommitted-changes",
			Message: "repository has uncommitted changes",
		})
		if err != nil {
			return UpdateResult{}, err
		}
		if decision != conflict.DecisionOverwrite {
			return UpdateResult{Name: p.Name, Skipped: true, SkipReason: "uncommitted changes"}, nil
		}
	}

	branch, err := rc.VCS.CurrentBranch(p.Path)
	if err != nil {
		return UpdateResult{}, fmt.Errorf("getting branch of %s: %w", p.Name, err)
	}

	if rc.Params.DryRun {
		log.Info("dry-run: would pull", "branch", branch)
		return UpdateResult{Name: p.Name, Branch: branch}, nil
	}

	log.Info("pulling", "branch", branch)
	if err := rc.VCS.Pull(p.Path); err != nil {
		return UpdateResult{}, fmt.Errorf("pulling %s: %w", p.Name, err)
	}
	return UpdateResult{Name: p.Name, Branch: branch}, nil
}
