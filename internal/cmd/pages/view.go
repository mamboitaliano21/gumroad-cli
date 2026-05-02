package pages

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/antiwork/gumroad-cli/internal/cmdutil"
	"github.com/antiwork/gumroad-cli/internal/output"
	"github.com/spf13/cobra"
)

type pageDetail struct {
	Slug              string   `json:"slug"`
	Title             string   `json:"title"`
	Published         bool     `json:"published"`
	URL               string   `json:"url"`
	ContentHTML       string   `json:"content_html"`
	ProductPermalinks []string `json:"product_permalinks"`
}

type pageDetailResponse struct {
	Page pageDetail `json:"page"`
}

func newViewCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "view <slug>",
		Short: "View a Page",
		Args:  cmdutil.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			opts := cmdutil.OptionsFrom(c)
			return cmdutil.RunRequest(opts, "Fetching page...", "GET", cmdutil.JoinPath("pages", args[0]), url.Values{}, func(data json.RawMessage) error {
				var resp pageDetailResponse
				if err := json.Unmarshal(data, &resp); err != nil {
					return fmt.Errorf("could not parse response: %w", err)
				}
				p := resp.Page
				style := opts.Style()
				if opts.PlainOutput {
					return output.PrintPlain(opts.Out(), [][]string{{p.Slug, p.Title, formatPublished(p.Published), p.URL}})
				}
				if err := output.Writeln(opts.Out(), style.Bold(p.Title)); err != nil {
					return err
				}
				if err := output.Writef(opts.Out(), "Slug: %s\n", p.Slug); err != nil {
					return err
				}
				if err := output.Writef(opts.Out(), "URL: %s\n", p.URL); err != nil {
					return err
				}
				if err := output.Writef(opts.Out(), "Published: %s\n", formatPublished(p.Published)); err != nil {
					return err
				}
				if len(p.ProductPermalinks) > 0 {
					if err := output.Writef(opts.Out(), "Products: %v\n", p.ProductPermalinks); err != nil {
						return err
					}
				}
				return nil
			})
		},
	}
	return cmd
}
