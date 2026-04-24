package cli

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/piatrou/pcli/internal/config"
	"github.com/piatrou/pcli/internal/logging"
	"github.com/piatrou/pcli/internal/version"
	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "pcli",
		Short:         "Minimalist local project manager",
		Version:       version.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	bindGlobalFlags(root)

	root.PersistentPreRunE = func(cmd *cobra.Command, args []string) error {
		slog.SetDefault(logging.New(appState.params.Verbose))

		if appState.params.AlwaysSkip && appState.params.AlwaysOverwrite {
			return fmt.Errorf("--skip and --overwrite are mutually exclusive")
		}

		if excl, err := cmd.Root().PersistentFlags().GetStringSlice("exclude-plugins"); err == nil {
			appState.params.ExcludePlugins = excl
		}

		path, err := config.Discover()
		if err != nil {
			if errors.Is(err, config.ErrConfigNotFound) {
				return fmt.Errorf(
					"config file not found\n\n" +
						"Create one at either location:\n" +
						"  ./projects.yaml\n" +
						"  ~/.config/pcli.yaml\n\n" +
						"Example:\n" +
						"  global:\n" +
						"    workdir: ~/projects\n" +
						"  projects:\n" +
						"    myapp:\n" +
						"      spec:\n" +
						"        repository: https://github.com/you/myapp",
				)
			}
			return err
		}

		cfg, err := config.Load(path)
		if err != nil {
			return err
		}
		if err := config.Validate(cfg); err != nil {
			return err
		}

		appState.cfg = cfg
		appState.cfgPath = path
		slog.Debug("loaded config", "path", path)
		return nil
	}

	root.AddCommand(
		newSyncCmd(),
		newUpdateCmd(),
		newCheckCmd(),
		newCleanCmd(),
		newAddCmd(),
	)

	return root
}
