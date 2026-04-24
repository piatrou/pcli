package runner

import (
	"context"
	"fmt"
	"os"

	"github.com/piatrou/pcli/internal/conflict"
	"github.com/piatrou/pcli/internal/fsops"
	"github.com/piatrou/pcli/internal/plugin"
	"github.com/piatrou/pcli/internal/project"
)

// CleanProject removes files and directories matching the project's TmpPatterns.
func CleanProject(ctx context.Context, rc *RunContext, p *project.ResolvedProject) error {
	if rc.Dispatch != nil {
		if err := rc.Dispatch(ctx, plugin.HookBeforeClean, p); err != nil {
			return err
		}
	}
	if err := doClean(ctx, rc, p); err != nil {
		return err
	}
	if rc.Dispatch != nil {
		return rc.Dispatch(ctx, plugin.HookAfterClean, p)
	}
	return nil
}

func doClean(ctx context.Context, rc *RunContext, p *project.ResolvedProject) error {
	if len(p.TmpPatterns) == 0 {
		return nil
	}

	matches, err := fsops.MatchingPaths(p.Path, p.TmpPatterns)
	if err != nil {
		return fmt.Errorf("scanning %s: %w", p.Name, err)
	}

	for _, match := range matches {
		if rc.Params.DryRun {
			rc.Logger.Info("dry-run: would remove", "path", match)
			continue
		}
		if rc.Params.Safe {
			decision, err := rc.Resolver.Resolve(ctx, conflict.Conflict{
				Path:    match,
				Kind:    "delete-confirm",
				Message: fmt.Sprintf("delete %s?", match),
			})
			if err != nil {
				return err
			}
			if decision != conflict.DecisionOverwrite {
				rc.Logger.Info("skipped", "path", match)
				continue
			}
		}
		rc.Logger.Info("removing", "path", match)
		if err := os.RemoveAll(match); err != nil {
			return fmt.Errorf("removing %s: %w", match, err)
		}
	}
	return nil
}
