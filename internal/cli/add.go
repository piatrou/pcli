package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/piatrou/pcli/internal/config"
	"github.com/piatrou/pcli/internal/runner"
	"github.com/piatrou/pcli/internal/vcs"
	"github.com/spf13/cobra"
)

func newAddCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add <git_url>",
		Short: "Add a project to the config and clone it",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			repoURL := args[0]

			name, _ := cmd.Flags().GetString("name")
			if name == "" {
				return fmt.Errorf("--name / -n is required")
			}
			noClone, _ := cmd.Flags().GetBool("no-clone")

			segments := strings.Split(name, "/")

			workdir, err := runner.ResolveWorkdir(appState.cfg.Global.Workdir)
			if err != nil {
				return err
			}

			g := vcs.NewGoGit()
			return RunAdd(cmd.Context(), appState.cfg, appState.cfgPath, workdir, repoURL, segments, noClone,
				func(dest, url string) error {
					return g.Clone(url, dest)
				},
			)
		},
	}
	cmd.Flags().StringP("name", "n", "", "project name or path (e.g. path/to/project)")
	cmd.Flags().BoolP("no-clone", "N", false, "only add to config, do not clone")
	return cmd
}

// RunAdd inserts the project into cfg, writes the config, creates the parent
// directory, and optionally clones the repository via cloneFn.
func RunAdd(ctx context.Context, cfg *config.Config, cfgPath, workdir, repoURL string, segments []string, noClone bool, cloneFn func(dest, url string) error) error {
	params := &config.ProjectParameters{Repository: repoURL}
	if err := config.InsertProject(cfg, segments, params); err != nil {
		return err
	}
	if err := config.Write(cfg, cfgPath); err != nil {
		return err
	}

	dest := filepath.Join(append([]string{workdir}, segments...)...)

	parent := filepath.Dir(dest)
	if err := os.MkdirAll(parent, 0755); err != nil {
		return fmt.Errorf("add: creating parent dir: %w", err)
	}

	if noClone || cloneFn == nil {
		return nil
	}
	return cloneFn(dest, repoURL)
}
