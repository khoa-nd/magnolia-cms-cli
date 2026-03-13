package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// NewConfigCmd builds the `config` command group.
func NewConfigCmd(state *State) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage magcli configuration",
	}

	cmd.AddCommand(
		newConfigShowCmd(state),
		newConfigSetCmd(state),
	)
	return cmd
}

func newConfigShowCmd(state *State) *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Display current configuration",
		Example: `  magcli config show
  magcli config show --json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if state.OutputJSON {
				return PrintJSON(state.Out, state.Config)
			}

			cfg := state.Config
			tbl := NewTable(state.Out, "KEY", "VALUE")
			tbl.Row("base_url", cfg.BaseURL)
			tbl.Row("username", cfg.Username)
			tbl.Row("auth_type", cfg.AuthType)
			tbl.Row("config_path", state.ConfigPath)
			if cfg.Token != "" {
				tbl.Row("token", cfg.Token[:min(8, len(cfg.Token))]+"…")
			}
			return tbl.Flush()
		},
	}
}

func newConfigSetCmd(state *State) *cobra.Command {
	var (
		baseURL  string
		username string
		password string
		authType string
	)

	cmd := &cobra.Command{
		Use:   "set",
		Short: "Set configuration values",
		Example: `  magcli config set --base-url http://localhost:8080
  magcli config set --username admin --auth-type basic`,
		RunE: func(cmd *cobra.Command, args []string) error {
			changed := false
			if cmd.Flags().Changed("base-url") {
				state.Config.BaseURL = baseURL
				changed = true
			}
			if cmd.Flags().Changed("username") {
				state.Config.Username = username
				changed = true
			}
			if cmd.Flags().Changed("password") {
				state.Config.Password = password
				changed = true
			}
			if cmd.Flags().Changed("auth-type") {
				state.Config.AuthType = authType
				changed = true
			}

			if !changed {
				return fmt.Errorf("no flags provided; use --help for usage")
			}

			state.Dirty = true
			fmt.Fprintln(state.Out, "Configuration updated.")
			return nil
		},
	}

	cmd.Flags().StringVar(&baseURL, "base-url", "", "Magnolia instance base URL")
	cmd.Flags().StringVar(&username, "username", "", "Username for authentication")
	cmd.Flags().StringVar(&password, "password", "", "Password for authentication")
	cmd.Flags().StringVar(&authType, "auth-type", "", "Authentication type (basic|bearer)")

	return cmd
}
