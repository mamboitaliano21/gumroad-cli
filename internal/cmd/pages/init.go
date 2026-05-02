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

const brutalistTemplate = `<section class="bg-yellow-300 border-b-[8px] border-black py-32">
  <div class="max-w-5xl mx-auto px-8">
    <h1 class="font-mono text-[160px] leading-none font-black text-black uppercase">
      Buy<br/>this<br/>now.
    </h1>
    <p class="font-mono text-2xl mt-8 max-w-2xl">
      A 4-hour course on building dumb things that work.
    </p>
    <a class="gumroad-button mt-12 inline-block bg-black text-yellow-300 font-mono text-3xl px-8 py-4 border-[8px] border-black"
       href="https://gumroad.com/l/abc123"
       data-gumroad-overlay-checkout="true">
      Get it →
    </a>
  </div>
</section>
`

const heroTemplate = `<section class="bg-white py-32">
  <div class="max-w-5xl mx-auto px-8 text-center">
    <h1 class="text-6xl font-bold mb-6">A simple hero page</h1>
    <p class="text-xl text-gray-600 mb-12">Replace this with your story, then add a buy button.</p>
    <a class="gumroad-button inline-block bg-black text-white px-8 py-4 rounded-lg text-lg"
       href="https://gumroad.com/l/abc123"
       data-gumroad-overlay-checkout="true">
      Buy now
    </a>
  </div>
</section>
`

const profileTemplate = `<section class="bg-gray-50 py-24">
  <div class="max-w-4xl mx-auto px-6">
    <h1 class="text-4xl font-bold mb-4">Your name</h1>
    <p class="text-lg text-gray-700 mb-12">Short bio goes here.</p>
    <div class="grid grid-cols-3 gap-4">
      <div class="gumroad-product-embed" data-gumroad-product-id="abc123"></div>
      <div class="gumroad-product-embed" data-gumroad-product-id="def456"></div>
      <div class="gumroad-product-embed" data-gumroad-product-id="ghi789"></div>
    </div>
  </div>
</section>
`

func newInitCmd() *cobra.Command {
	var template string
	var force bool

	cmd := &cobra.Command{
		Use:   "init",
		Short: "Scaffold a Page starter file plus agent prompting guides",
		Long: `Writes three files into the current directory:

  gumroad-page.html              Starter HTML to iterate on
  CLAUDE.md                      Prompting guide (appended if exists)
  .cursor/rules/gumroad-pages.mdc  Cursor rule mirror of the prompting guide

Templates: brutalist (default), hero, profile.`,
		Args: cmdutil.ExactArgs(0),
		RunE: func(c *cobra.Command, args []string) error {
			opts := cmdutil.OptionsFrom(c)
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}

			body, err := pickTemplate(template)
			if err != nil {
				return err
			}

			if err := writeFile(filepath.Join(cwd, "gumroad-page.html"), body, force); err != nil {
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

	cmd.Flags().StringVar(&template, "template", "brutalist", "Starter template: brutalist | hero | profile")
	cmd.Flags().BoolVar(&force, "force", false, "Overwrite existing gumroad-page.html")

	return cmd
}

func pickTemplate(name string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "", "brutalist":
		return brutalistTemplate, nil
	case "hero":
		return heroTemplate, nil
	case "profile":
		return profileTemplate, nil
	default:
		return "", fmt.Errorf("unknown template: %s (expected brutalist | hero | profile)", name)
	}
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
