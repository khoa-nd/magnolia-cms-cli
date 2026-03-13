package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// NewPagesCmd builds the `pages` command group.
func NewPagesCmd(state *State) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pages",
		Short: "Manage Magnolia CMS pages",
	}

	cmd.AddCommand(
		newPagesListCmd(state),
		newPagesGetCmd(state),
		newPagesPublishCmd(state),
	)
	return cmd
}

func newPagesListCmd(state *State) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List pages in the website workspace",
		Aliases: []string{"ls"},
		Example: `  magcli pages list
  magcli pages list --json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := state.MagnoliaClient()
			if err != nil {
				return err
			}

			pages, err := client.ListPages(cmd.Context())
			if err != nil {
				return fmt.Errorf("listing pages: %w", err)
			}

			if state.OutputJSON {
				return PrintJSON(state.Out, pages)
			}

			tbl := NewTable(state.Out, "PATH", "TITLE", "TEMPLATE", "STATUS")
			for _, p := range pages {
				tbl.Row(p.Path, p.Title, p.Template, p.Status)
			}
			return tbl.Flush()
		},
	}
}

func newPagesGetCmd(state *State) *cobra.Command {
	return &cobra.Command{
		Use:   "get <path>",
		Short: "Get details of a page",
		Args:  cobra.ExactArgs(1),
		Example: `  magcli pages get /home
  magcli pages get /about --json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := state.MagnoliaClient()
			if err != nil {
				return err
			}

			page, err := client.GetPage(cmd.Context(), args[0])
			if err != nil {
				return fmt.Errorf("getting page: %w", err)
			}

			if state.OutputJSON {
				return PrintJSON(state.Out, page)
			}

			tbl := NewTable(state.Out, "FIELD", "VALUE")
			tbl.Row("path", page.Path)
			tbl.Row("name", page.Name)
			tbl.Row("title", page.Title)
			tbl.Row("template", page.Template)
			tbl.Row("status", page.Status)
			return tbl.Flush()
		},
	}
}

func newPagesPublishCmd(state *State) *cobra.Command {
	return &cobra.Command{
		Use:   "publish <path>",
		Short: "Publish a page",
		Args:  cobra.ExactArgs(1),
		Example: `  magcli pages publish /home
  magcli pages publish /about`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := state.MagnoliaClient()
			if err != nil {
				return err
			}

			if err := client.PublishPage(cmd.Context(), args[0]); err != nil {
				return fmt.Errorf("publishing page: %w", err)
			}

			fmt.Fprintf(state.Out, "Page %s published.\n", args[0])
			return nil
		},
	}
}
