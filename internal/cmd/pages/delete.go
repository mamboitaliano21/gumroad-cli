package pages

import (
	"net/url"

	"github.com/antiwork/gumroad-cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

func newDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <slug>",
		Short: "Delete a Page",
		Args:  cmdutil.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			opts := cmdutil.OptionsFrom(c)
			slug := args[0]
			ok, err := cmdutil.ConfirmAction(opts, "Delete page "+slug+"?")
			if err != nil {
				return err
			}
			if !ok {
				return cmdutil.PrintCancelledAction(opts, "delete page "+slug, slug)
			}
			return cmdutil.RunRequestWithSuccess(opts, "Deleting page...", "DELETE", cmdutil.JoinPath("pages", slug), url.Values{}, slug, "Page "+slug+" deleted.")
		},
	}
	return cmd
}
