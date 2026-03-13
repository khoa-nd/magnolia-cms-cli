package cli

import (
	"fmt"
	"os"

	"github.com/khoanguyen/magcli/internal/config"
	"github.com/khoanguyen/magcli/internal/version"
	"github.com/spf13/cobra"
)

// NewRootCmd builds the top-level magcli command with all subcommands attached.
func NewRootCmd(state *State) *cobra.Command {
	root := &cobra.Command{
		Use:           "magcli",
		Short:         "CLI for Magnolia CMS",
		Long:          "magcli is a command-line tool for interacting with Magnolia CMS instances.",
		Version:       version.Short(),
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return loadConfig(state)
		},
		PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
			return saveConfigIfDirty(state)
		},
	}

	// Persistent flags available to all commands.
	root.PersistentFlags().StringVar(&state.ConfigPath, "config", "", "config file path (default: $XDG_CONFIG_HOME/magcli/config.json)")
	root.PersistentFlags().BoolVar(&state.OutputJSON, "json", false, "output as JSON")

	// Register command groups.
	root.AddCommand(
		NewConfigCmd(state),
		NewLoginCmd(state),
		NewLogoutCmd(state),
		NewPagesCmd(state),
		NewModulesCmd(state),
		NewVersionsCmd(state),
	)

	return root
}

// loadConfig resolves the config path and loads the config into state.
func loadConfig(state *State) error {
	if state.ConfigPath == "" {
		p, err := config.DefaultPath()
		if err != nil {
			return err
		}
		state.ConfigPath = p
	}

	cfg, err := config.Load(state.ConfigPath)
	if err != nil {
		return err
	}
	config.ApplyEnvOverrides(cfg)
	state.Config = cfg
	return nil
}

// saveConfigIfDirty writes the config file only when it was modified during command execution.
func saveConfigIfDirty(state *State) error {
	if !state.Dirty || state.Config == nil {
		return nil
	}
	if err := config.Save(state.ConfigPath, state.Config); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not save config: %v\n", err)
	}
	return nil
}
