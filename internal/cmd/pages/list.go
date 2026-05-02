package pages

import (
	"encoding/json"
	"fmt"
	"io"
	"net/url"

	"github.com/antiwork/gumroad-cli/internal/cmdutil"
	"github.com/antiwork/gumroad-cli/internal/output"
	"github.com/spf13/cobra"
)

type pageSummary struct {
	Slug      string `json:"slug"`
	Title     string `json:"title"`
	Published bool   `json:"published"`
	URL       string `json:"url"`
}

type pageListResponse struct {
	Pages []pageSummary `json:"pages"`
}

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List your Pages",
		Args:  cmdutil.ExactArgs(0),
		RunE: func(c *cobra.Command, args []string) error {
			opts := cmdutil.OptionsFrom(c)
			return cmdutil.RunRequest(opts, "Fetching pages...", "GET", cmdutil.JoinPath("pages"), url.Values{}, func(data json.RawMessage) error {
				var resp pageListResponse
				if err := json.Unmarshal(data, &resp); err != nil {
					return fmt.Errorf("could not parse response: %w", err)
				}
				if len(resp.Pages) == 0 {
					return cmdutil.PrintInfo(opts, "No pages found.")
				}
				if opts.PlainOutput {
					rows := make([][]string, 0, len(resp.Pages))
					for _, p := range resp.Pages {
						rows = append(rows, []string{p.Slug, p.Title, formatPublished(p.Published), p.URL})
					}
					return output.PrintPlain(opts.Out(), rows)
				}
				style := opts.Style()
				tbl := output.NewStyledTable(style, "SLUG", "TITLE", "PUBLISHED", "URL")
				for _, p := range resp.Pages {
					tbl.AddRow(p.Slug, p.Title, formatPublished(p.Published), p.URL)
				}
				return output.WithPager(opts.Out(), opts.Err(), func(w io.Writer) error {
					return tbl.Render(w)
				})
			})
		},
	}
	return cmd
}

func formatPublished(b bool) string {
	if b {
		return "yes"
	}
	return "draft"
}
