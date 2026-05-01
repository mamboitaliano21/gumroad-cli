package landingpages

import (
	"net/url"

	"github.com/antiwork/gumroad-cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

func newDeleteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <slug>",
		Short: "Delete a landing page",
		Args:  cmdutil.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			opts := cmdutil.OptionsFrom(c)

			ok, err := cmdutil.ConfirmAction(opts, "Delete landing page "+args[0]+"?")
			if err != nil {
				return err
			}
			if !ok {
				return cmdutil.PrintCancelledAction(opts, "delete landing page "+args[0], args[0])
			}

			return cmdutil.RunRequestWithSuccess(opts, "Deleting landing page...", "DELETE", cmdutil.JoinPath("landing_pages", args[0]), url.Values{}, args[0], "Landing page "+args[0]+" deleted.")
		},
	}

	return cmd
}
