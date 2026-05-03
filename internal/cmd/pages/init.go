package pages

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/antiwork/gumroad-cli/internal/cmdutil"
	"github.com/antiwork/gumroad-cli/internal/output"
	"github.com/spf13/cobra"
)

const starterTemplate = `<!--
  Replace this scaffold with your design.
  Tokens like {{product.name}} resolve server-side from the linked product.
  See CLAUDE.md (also written by ` + "`gumroad pages init`" + `) for the full token list,
  allowed tags, and sanitizer gotchas.
-->
<section class="px-8 py-32 text-center">
  <h1 class="text-6xl font-bold">{{product.name}}</h1>
  <p class="mt-6 text-xl text-gray-600 max-w-2xl mx-auto">
    {{product.description}}
  </p>
  <a href="{{product.checkout_url}}"
     class="mt-12 inline-block bg-black text-white text-xl px-10 py-5 rounded-lg">
    Buy for {{product.price}}
  </a>
</section>
`

func newInitCmd() *cobra.Command {
	var force bool

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Scaffold a Page starter file plus agent prompting guides",
		Long: `Writes three files into the current directory:

  gumroad-page.html              Starter HTML to iterate on
  CLAUDE.md                      Prompting guide (appended if exists)
  .cursor/rules/gumroad-pages.mdc  Cursor rule mirror of the prompting guide`,
		Args: cmdutil.ExactArgs(0),
		RunE: func(c *cobra.Command, args []string) error {
			opts := cmdutil.OptionsFrom(c)
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}

			if err := writeFile(filepath.Join(cwd, "gumroad-page.html"), starterTemplate, force); err != nil {
				return err
			}
			if err := output.Writef(opts.Out(), "✓ Wrote gumroad-page.html\n"); err != nil {
				return err
			}

			if err := appendFile(filepath.Join(cwd, "CLAUDE.md"), PromptingGuide); err != nil {
				return err
			}
			if err := output.Writef(opts.Out(), "✓ Wrote CLAUDE.md (agent instructions for Gumroad Pages)\n"); err != nil {
				return err
			}

			cursorDir := filepath.Join(cwd, ".cursor", "rules")
			if err := os.MkdirAll(cursorDir, 0o755); err != nil {
				return fmt.Errorf("could not create %s: %w", cursorDir, err)
			}
			cursorBody := "---\ndescription: Gumroad Pages design rules\nalwaysApply: true\n---\n\n" + PromptingGuide
			if err := writeFile(filepath.Join(cursorDir, "gumroad-pages.mdc"), cursorBody, true); err != nil {
				return err
			}
			if err := output.Writef(opts.Out(), "✓ Wrote .cursor/rules/gumroad-pages.mdc\n"); err != nil {
				return err
			}

			if !opts.Quiet {
				if err := output.Writef(opts.Out(), "\nNext: gumroad pages preview @gumroad-page.html\n"); err != nil {
					return err
				}
			}
			return nil
		},
	}

	cmd.Flags().BoolVar(&force, "force", false, "Overwrite existing gumroad-page.html")

	return cmd
}

func writeFile(path, body string, overwrite bool) error {
	if !overwrite {
		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("%s already exists (use --force to overwrite)", path)
		}
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil { //nolint:gosec // G306: scaffold files are not secrets
		return fmt.Errorf("could not write %s: %w", path, err)
	}
	return nil
}

func appendFile(path, body string) error {
	if _, err := os.Stat(path); err != nil {
		return os.WriteFile(path, []byte(body), 0o644) //nolint:gosec // G306: scaffold files are not secrets
	}
	existing, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("could not read %s: %w", path, err)
	}
	if strings.Contains(string(existing), "# Designing Gumroad Pages") {
		return nil
	}
	separator := "\n\n"
	if strings.HasSuffix(string(existing), "\n") {
		separator = "\n"
	}
	return os.WriteFile(path, []byte(string(existing)+separator+body), 0o644) //nolint:gosec // G306: scaffold files are not secrets
}
