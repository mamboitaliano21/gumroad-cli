package landingpages

import (
	"net/url"
	"strconv"

	"github.com/antiwork/gumroad-cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

func newUpdateCmd() *cobra.Command {
	var name, description, customSummary, customButtonText string
	var position int

	cmd := &cobra.Command{
		Use:   "update <slug>",
		Short: "Update a landing page",
		Args:  cmdutil.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			opts := cmdutil.OptionsFrom(c)
			if err := cmdutil.RequireNonNegativeIntFlag(c, "position", position); err != nil {
				return err
			}
			if err := cmdutil.RequireAnyFlagChanged(c, "name", "description", "custom-summary", "custom-button-text", "position"); err != nil {
				return err
			}

			flags := c.Flags()
			params := url.Values{}
			if flags.Changed("name") {
				params.Set("name", name)
			}
			if flags.Changed("description") {
				params.Set("description", description)
			}
			if flags.Changed("custom-summary") {
				params.Set("custom_summary", customSummary)
			}
			if flags.Changed("custom-button-text") {
				params.Set("custom_button_text", customButtonText)
			}
			if flags.Changed("position") {
				params.Set("position", strconv.Itoa(position))
			}

			return cmdutil.RunRequestWithSuccess(opts, "Updating landing page...", "PUT", cmdutil.JoinPath("landing_pages", args[0]), params, args[0], "Landing page "+args[0]+" updated.")
		},
	}

	cmd.Flags().StringVar(&name, "name", "", "Override product name")
	cmd.Flags().StringVar(&description, "description", "", "Override product description (HTML allowed)")
	cmd.Flags().StringVar(&customSummary, "custom-summary", "", "Override product summary")
	cmd.Flags().StringVar(&customButtonText, "custom-button-text", "", "Override CTA button text")
	cmd.Flags().IntVar(&position, "position", 0, "Sort position in the dashboard list")

	return cmd
}
