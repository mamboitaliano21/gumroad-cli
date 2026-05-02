package pages

import (
	"net/url"
	"strings"

	"github.com/antiwork/gumroad-cli/internal/cmdutil"
	"github.com/spf13/cobra"
)

func newUpdateCmd() *cobra.Command {
	var (
		title    string
		content  string
		products []string
		mode     string
		publish  string
	)

	cmd := &cobra.Command{
		Use:   "update <slug>",
		Short: "Update a Page",
		Args:  cmdutil.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			opts := cmdutil.OptionsFrom(c)
			slug := args[0]

			flags := c.Flags()
			if !flags.Changed("title") && !flags.Changed("content") && !flags.Changed("product") && !flags.Changed("publish") {
				return cmdutil.UsageErrorf(c, "at least one of --title, --content, --product, --publish must be provided")
			}

			params := url.Values{}
			if flags.Changed("title") {
				params.Set("title", title)
			}
			if flags.Changed("content") {
				html, err := readContent(content)
				if err != nil {
					return err
				}
				params.Set("content_html", html)
				params.Set("mode", normalizeMode(mode))
			}
			if flags.Changed("publish") {
				params.Set("published", normalizeBool(publish))
			}
			if flags.Changed("product") {
				for _, p := range products {
					for _, slug := range strings.Split(p, ",") {
						slug = strings.TrimSpace(slug)
						if slug != "" {
							params.Add("product_permalinks[]", slug)
						}
					}
				}
				if len(params["product_permalinks[]"]) == 0 {
					params.Add("product_permalinks[]", "")
				}
			}

			return cmdutil.RunRequestWithSuccess(opts, "Updating page...", "PUT", cmdutil.JoinPath("pages", slug), params, slug, "Page "+slug+" updated.")
		},
	}

	cmd.Flags().StringVar(&title, "title", "", "Page title")
	cmd.Flags().StringVar(&content, "content", "", "HTML content. Use @file.html or @-")
	cmd.Flags().StringSliceVar(&products, "product", nil, "Product permalinks to associate (replaces the list)")
	cmd.Flags().StringVar(&mode, "mode", "strict", "Sanitization mode: strict | lossy")
	cmd.Flags().StringVar(&publish, "publish", "", "true or false")

	return cmd
}

func normalizeBool(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "yes", "1", "on":
		return "true"
	default:
		return "false"
	}
}
