package landingpages

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"

	"github.com/antiwork/gumroad-cli/internal/api"
	"github.com/antiwork/gumroad-cli/internal/cmdutil"
	"github.com/antiwork/gumroad-cli/internal/output"
	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	var product string

	cmd := &cobra.Command{
		Use:   "list",
		Short: "List landing pages for a product",
		Args:  cmdutil.ExactArgs(0),
		RunE: func(c *cobra.Command, args []string) error {
			opts := cmdutil.OptionsFrom(c)
			if product == "" {
				return cmdutil.MissingFlagError(c, "--product")
			}

			return cmdutil.RunRequest(opts, "Fetching landing pages...", "GET", cmdutil.JoinPath("products", product, "landing_pages"), url.Values{}, func(data json.RawMessage) error {
				var resp struct {
					LandingPages []struct {
						ID       string      `json:"id"`
						Slug     string      `json:"slug"`
						Name     string      `json:"name"`
						URL      string      `json:"url"`
						Position api.JSONInt `json:"position"`
					} `json:"landing_pages"`
				}
				if err := json.Unmarshal(data, &resp); err != nil {
					return fmt.Errorf("could not parse response: %w", err)
				}

				if len(resp.LandingPages) == 0 {
					return cmdutil.PrintInfo(opts, "No landing pages found.")
				}

				if opts.PlainOutput {
					var rows [][]string
					for _, lp := range resp.LandingPages {
						rows = append(rows, []string{
							lp.Slug,
							lp.Name,
							lp.URL,
							fmt.Sprintf("%d", lp.Position),
						})
					}
					return output.PrintPlain(opts.Out(), rows)
				}

				style := opts.Style()
				tbl := output.NewStyledTable(style, "SLUG", "NAME", "URL", "POSITION")
				for _, lp := range resp.LandingPages {
					tbl.AddRow(
						lp.Slug,
						lp.Name,
						lp.URL,
						fmt.Sprintf("%d", lp.Position),
					)
				}
				return output.WithPager(opts.Out(), opts.Err(), func(w io.Writer) error {
					return tbl.Render(w)
				})
			})
		},
	}

	cmd.Flags().StringVar(&product, "product", "", "Product ID (required)")

	return cmd
}
