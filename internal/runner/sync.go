package runner

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/piatrou/pcli/internal/conflict"
	"github.com/piatrou/pcli/internal/fsops"
	"github.com/piatrou/pcli/internal/plugin"
	"github.com/piatrou/pcli/internal/project"
)

// SyncProject ensures the project directory exists and the correct repo is cloned.
func SyncProject(ctx context.Context, rc *RunContext, p *project.ResolvedProject) error {
	if rc.Dispatch != nil {
		if err := rc.Dispatch(ctx, plugin.HookBeforeSync, p); err != nil {
			return err
		}
	}
	if err := doSync(ctx, rc, p); err != nil {
		return err
	}
	if rc.Dispatch != nil {
		return rc.Dispatch(ctx, plugin.HookAfterSync, p)
	}
	return nil
}

func doSync(ctx context.Context, rc *RunContext, p *project.ResolvedProject) error {
	log := rc.Logger.With("project", p.Name)

	if p.Repository == "" {
		if rc.Params.DryRun {
			log.Info("dry-run: would create directory", "path", p.Path)
			return nil
		}
		return fsops.MkdirAll(p.Path)
	}

	if !fsops.Exists(p.Path) {
		if rc.Params.DryRun {
			log.Info("dry-run: would clone", "url", p.Repository, "path", p.Path)
			return nil
		}
		log.Info("cloning", "url", p.Repository, "path", p.Path)
		return rc.VCS.Clone(p.Repository, p.Path)
	}

	remoteURL, err := rc.VCS.RemoteURL(p.Path)
	if err != nil {
		remoteURL = ""
	}

	if remoteURL == p.Repository {
		log.Debug("already correct, skipping", "path", p.Path)
		return nil
	}

	msg := fmt.Sprintf("expected remote %q but found %q", p.Repository, remoteURL)
	decision, err := rc.Resolver.Resolve(ctx, conflict.Conflict{
		Path:    p.Path,
		Kind:    "wrong-remote",
		Message: msg,
	})
	if err != nil {
		return err
	}
	switch decision {
	case conflict.DecisionSkip:
		log.Info("skipping conflict", slog.String("path", p.Path))
		return nil
	case conflict.DecisionOverwrite:
		if rc.Params.DryRun {
			log.Info("dry-run: would re-clone", "path", p.Path)
			return nil
		}
		log.Info("re-cloning (overwrite)", "path", p.Path)
		return rc.VCS.Clone(p.Repository, p.Path)
	default:
		return fmt.Errorf("aborted at %s: %s", p.Path, msg)
	}
}
