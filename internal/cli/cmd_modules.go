package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// NewModulesCmd builds the `modules` command group.
func NewModulesCmd(state *State) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "modules",
		Short: "Manage Magnolia CMS modules",
	}

	cmd.AddCommand(newModulesListCmd(state))
	return cmd
}

func newModulesListCmd(state *State) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List installed modules",
		Aliases: []string{"ls"},
		Example: `  magcli modules list
  magcli modules list --json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := state.MagnoliaClient()
			if err != nil {
				return err
			}

			modules, err := client.ListModules(cmd.Context())
			if err != nil {
				return fmt.Errorf("listing modules: %w", err)
			}

			if state.OutputJSON {
				return PrintJSON(state.Out, modules)
			}

			tbl := NewTable(state.Out, "NAME", "VERSION")
			for _, m := range modules {
				tbl.Row(m.Name, m.Version)
			}
			return tbl.Flush()
		},
	}
}
