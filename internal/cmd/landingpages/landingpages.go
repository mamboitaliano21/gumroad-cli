package landingpages

import (
	"github.com/spf13/cobra"
)

func NewLandingPagesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "landing-pages",
		Aliases: []string{"lp"},
		Short:   "Manage landing pages",
		Long: `Manage landing pages for a product.

A landing page renders the same product (same checkout, price, SKU) with override copy
at gumroad.com/l/<product>?lp=<slug>. Use it to A/B test ad campaigns by pointing
separate ads at separate slugs.`,
		Example: `  gumroad landing-pages list --product <id>
  gumroad landing-pages view <slug>`,
	}

	cmd.AddCommand(newListCmd())
	cmd.AddCommand(newViewCmd())

	return cmd
}
