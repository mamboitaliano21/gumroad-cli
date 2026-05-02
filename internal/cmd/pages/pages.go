// Package pages implements the `gumroad pages` command tree, which lets
// creators ship sanitized HTML+Tailwind landing pages straight from
// Cursor / Claude Code into their gumroad.com profile.
package pages

import (
	"github.com/spf13/cobra"
)

// NewPagesCmd is registered in cmd/root.go alongside the other top-level
// command trees.
func NewPagesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pages",
		Short: "Author HTML+Tailwind Pages on gumroad.com",
		Example: `  # Scaffold a starter page + agent prompting guide
  gumroad pages init --template brutalist

  # Iterate locally with hot-reload + sanitizer feedback
  gumroad pages preview @gumroad-page.html

  # Publish
  gumroad pages create --title "Buy this" --content @gumroad-page.html --product abc123 --publish`,
	}

	cmd.AddCommand(newListCmd())
	cmd.AddCommand(newViewCmd())
	cmd.AddCommand(newCreateCmd())
	cmd.AddCommand(newUpdateCmd())
	cmd.AddCommand(newDeleteCmd())
	cmd.AddCommand(newPreviewCmd())
	cmd.AddCommand(newInitCmd())

	return cmd
}
