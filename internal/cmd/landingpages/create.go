package landingpages

import (
	"net/url"
	"strconv"

	"github.com/antiwork/gumroad-cli/internal/cmdutil"
	"github.com/antiwork/gumroad-cli/internal/output"
	"github.com/spf13/cobra"
)

type createLandingPageResponse struct {
	LandingPage struct {
		ID   string `json:"id"`
		Slug string `json:"slug"`
		URL  string `json:"url"`
		Name string `json:"name"`
	} `json:"landing_page"`
}

func newCreateCmd() *cobra.Command {
	var product, name, description, customSummary, customButtonText string
	var position int

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a landing page",
		Args:  cmdutil.ExactArgs(0),
		Long: `Create a landing page for a product.

The slug is auto-generated server-side and returned in the response.
All override fields are optional; a blank landing page renders the same
product page as the canonical URL.`,
		RunE: func(c *cobra.Command, args []string) error {
			if err := cmdutil.RequireNonNegativeIntFlag(c, "position", position); err != nil {
				return err
			}
			if product == "" {
				return cmdutil.MissingFlagError(c, "--product")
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

			opts := cmdutil.OptionsFrom(c)
			return cmdutil.RunRequestDecoded[createLandingPageResponse](opts,
				"Creating landing page...", "POST", cmdutil.JoinPath("products", product, "landing_pages"), params,
				func(resp createLandingPageResponse) error {
					lp := resp.LandingPage
					if opts.PlainOutput {
						return output.PrintPlain(opts.Out(), [][]string{{lp.Slug, lp.Name, lp.URL}})
					}
					if opts.Quiet {
						return nil
					}
					s := opts.Style()
					if err := output.Writef(opts.Out(), "%s %s\n", s.Bold("Created landing page:"), s.Dim(lp.Slug)); err != nil {
						return err
					}
					return output.Writef(opts.Out(), "URL: %s\n", lp.URL)
				})
		},
	}

	cmd.Flags().StringVar(&product, "product", "", "Product ID (required)")
	cmd.Flags().StringVar(&name, "name", "", "Override product name")
	cmd.Flags().StringVar(&description, "description", "", "Override product description (HTML allowed)")
	cmd.Flags().StringVar(&customSummary, "custom-summary", "", "Override product summary")
	cmd.Flags().StringVar(&customButtonText, "custom-button-text", "", "Override CTA button text")
	cmd.Flags().IntVar(&position, "position", 0, "Sort position in the dashboard list")

	return cmd
}
