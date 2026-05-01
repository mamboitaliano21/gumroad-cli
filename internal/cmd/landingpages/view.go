package landingpages

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/antiwork/gumroad-cli/internal/api"
	"github.com/antiwork/gumroad-cli/internal/cmdutil"
	"github.com/antiwork/gumroad-cli/internal/output"
	"github.com/spf13/cobra"
)

func newViewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "view <slug>",
		Short: "View a landing page",
		Args:  cmdutil.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			opts := cmdutil.OptionsFrom(c)

			return cmdutil.RunRequest(opts, "Fetching landing page...", "GET", cmdutil.JoinPath("landing_pages", args[0]), url.Values{}, func(data json.RawMessage) error {
				var resp struct {
					LandingPage struct {
						ID               string      `json:"id"`
						Slug             string      `json:"slug"`
						URL              string      `json:"url"`
						ProductID        string      `json:"product_id"`
						ProductPermalink string      `json:"product_permalink"`
						Name             string      `json:"name"`
						Description      string      `json:"description"`
						CustomSummary    string      `json:"custom_summary"`
						CustomButtonText string      `json:"custom_button_text"`
						Position         api.JSONInt `json:"position"`
					} `json:"landing_page"`
				}
				if err := json.Unmarshal(data, &resp); err != nil {
					return fmt.Errorf("could not parse response: %w", err)
				}

				lp := resp.LandingPage
				style := opts.Style()

				if opts.PlainOutput {
					return output.PrintPlain(opts.Out(), [][]string{
						{lp.Slug, lp.Name, lp.URL, lp.ProductPermalink},
					})
				}

				if lp.Name != "" {
					if err := output.Writeln(opts.Out(), style.Bold(lp.Name)); err != nil {
						return err
					}
				}
				if err := output.Writef(opts.Out(), "Slug: %s\n", lp.Slug); err != nil {
					return err
				}
				if err := output.Writef(opts.Out(), "URL: %s\n", lp.URL); err != nil {
					return err
				}
				if err := output.Writef(opts.Out(), "Product: %s\n", lp.ProductPermalink); err != nil {
					return err
				}
				if lp.CustomSummary != "" {
					if err := output.Writef(opts.Out(), "Summary: %s\n", lp.CustomSummary); err != nil {
						return err
					}
				}
				if lp.CustomButtonText != "" {
					if err := output.Writef(opts.Out(), "Button: %s\n", lp.CustomButtonText); err != nil {
						return err
					}
				}
				return output.Writef(opts.Out(), "Position: %d\n", lp.Position)
			})
		},
	}

	return cmd
}
