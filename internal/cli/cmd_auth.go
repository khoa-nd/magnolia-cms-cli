package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/khoanguyen/magcli/internal/magnolia"
	"github.com/spf13/cobra"
)

// NewLoginCmd builds the `login` command.
func NewLoginCmd(state *State) *cobra.Command {
	var (
		username string
		password string
	)

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate with a Magnolia CMS instance",
		Long: `Authenticate with a Magnolia CMS instance using basic auth or token-based auth.
Credentials are stored in the config file for subsequent commands.`,
		Example: `  magcli login --username admin --password admin
  magcli login  # interactive prompt`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := state.Config.Validate(); err != nil {
				return err
			}

			// Interactive prompts for missing credentials.
			if username == "" {
				username = prompt(state, "Username: ")
			}
			if password == "" {
				password = prompt(state, "Password: ")
			}
			if username == "" {
				return fmt.Errorf("username is required")
			}

			// Use basic auth for the login request itself.
			client, err := magnolia.NewClient(
				state.Config.BaseURL,
				magnolia.BasicAuth(username, password),
			)
			if err != nil {
				return fmt.Errorf("creating client: %w", err)
			}

			// TODO: once Magnolia auth endpoint is known, use the response token.
			result, err := client.Login(cmd.Context(), username, password)
			if err != nil {
				return fmt.Errorf("login failed: %w", err)
			}

			state.Config.Username = username
			if result.Token != "" {
				state.Config.Token = result.Token
				state.Config.AuthType = "bearer"
			} else {
				state.Config.Password = password
				state.Config.AuthType = "basic"
			}
			state.Dirty = true

			fmt.Fprintln(state.Out, "Logged in successfully.")
			return nil
		},
	}

	cmd.Flags().StringVarP(&username, "username", "u", "", "Magnolia username")
	cmd.Flags().StringVarP(&password, "password", "p", "", "Magnolia password")

	return cmd
}

// NewLogoutCmd builds the `logout` command.
func NewLogoutCmd(state *State) *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Clear stored credentials",
		RunE: func(cmd *cobra.Command, args []string) error {
			state.Config.Token = ""
			state.Config.Password = ""
			state.Config.AuthType = ""
			state.Dirty = true
			fmt.Fprintln(state.Out, "Logged out. Credentials cleared.")
			return nil
		},
	}
}

// prompt reads a line from stdin with the given message.
func prompt(state *State, msg string) string {
	fmt.Fprint(state.ErrOut, msg)
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text())
	}
	return ""
}
