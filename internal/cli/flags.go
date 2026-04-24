package cli

import "github.com/spf13/cobra"

func bindGlobalFlags(cmd *cobra.Command) {
	pf := cmd.PersistentFlags()
	pf.CountVarP(&appState.params.Verbose, "verbose", "v", "increase logging verbosity (repeat for more: -vv)")
	pf.StringArrayVarP(&appState.params.Filters, "filter", "f", nil, "filter projects by name regex (OR-match, repeatable)")
	pf.BoolVarP(&appState.params.AlwaysSkip, "skip", "s", false, "always skip on conflict")
	pf.BoolVarP(&appState.params.AlwaysOverwrite, "overwrite", "o", false, "always overwrite on conflict")
	pf.StringSliceVarP(&appState.params.IncludePlugins, "include-plugins", "p", nil, "comma-separated plugins to additionally enable")
	pf.StringSlice("exclude-plugins", nil, "comma-separated plugins to exclude")
}
