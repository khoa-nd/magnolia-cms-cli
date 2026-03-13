package cli

import (
	"fmt"

	"github.com/khoanguyen/magcli/internal/version"
	"github.com/spf13/cobra"
)

// NewVersionsCmd builds the `versions` command.
func NewVersionsCmd(state *State) *cobra.Command {
	return &cobra.Command{
		Use:   "versions",
		Short: "Show magcli and Magnolia CMS version info",
		Example: `  magcli versions
  magcli versions --json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			info := struct {
				CLI      string `json:"cli_version"`
				Magnolia string `json:"magnolia_version,omitempty"`
			}{
				CLI:      version.Info(),
				Magnolia: "", // TODO: fetch from Magnolia /.rest/info endpoint
			}

			if state.OutputJSON {
				return PrintJSON(state.Out, info)
			}

			fmt.Fprintln(state.Out, info.CLI)
			if info.Magnolia != "" {
				fmt.Fprintf(state.Out, "Magnolia CMS: %s\n", info.Magnolia)
			} else {
				fmt.Fprintln(state.Out, "Magnolia CMS: (not connected)")
			}
			return nil
		},
	}
}
