// Package cli wires cobra commands and holds shared CLI state.
package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/khoanguyen/magcli/internal/config"
	"github.com/khoanguyen/magcli/internal/magnolia"
)

// State holds runtime values shared across all commands.
type State struct {
	Config     *config.Config
	ConfigPath string
	Dirty      bool // set to true when config has been modified and needs saving

	// OutputJSON controls whether commands emit JSON instead of text.
	OutputJSON bool

	// Out is the writer for command output (defaults to os.Stdout).
	Out io.Writer
	// ErrOut is the writer for error/diagnostic output (defaults to os.Stderr).
	ErrOut io.Writer
}

// NewState returns a State with sensible defaults.
func NewState() *State {
	return &State{
		Out:    os.Stdout,
		ErrOut: os.Stderr,
	}
}

// MagnoliaClient builds a magnolia.Client from the current config.
// It validates auth config before constructing.
func (s *State) MagnoliaClient() (*magnolia.Client, error) {
	if err := s.Config.ValidateAuth(); err != nil {
		return nil, err
	}

	var auth magnolia.AuthFunc
	switch s.Config.AuthType {
	case "bearer":
		auth = magnolia.BearerAuth(s.Config.Token)
	default:
		auth = magnolia.BasicAuth(s.Config.Username, s.Config.Password)
	}

	c, err := magnolia.NewClient(s.Config.BaseURL, auth)
	if err != nil {
		return nil, fmt.Errorf("creating magnolia client: %w", err)
	}
	return c, nil
}
