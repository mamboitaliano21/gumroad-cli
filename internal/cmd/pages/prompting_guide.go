package pages

// PromptingGuide is the body of the agent prompting guide bundled into
// `gumroad pages init`. It's the same content that lives at
// gumroad.com/help/article/4915-pages-prompting-guide. See
// gumroad/app/models/pages/prompting_guide.rb — keep these in sync.
// (A spec on the gumroad side asserts the two strings match byte-for-byte.)
const PromptingGuide = `# Designing Gumroad Pages

A Gumroad Page is sanitized HTML rendered on gumroad.com. Output a single HTML
fragment using only the allowed tags below. Style with Tailwind classes.

## Allowed tags

Structural: ` + "`div`, `section`, `article`, `header`, `footer`, `main`, `aside`, `nav`" + `
Text: ` + "`h1`–`h6`, `p`, `span`, `strong`, `em`, `b`, `i`, `u`, `s`, `small`, `br`, `hr`" + `
Lists: ` + "`ul`, `ol`, `li`, `dl`, `dt`, `dd`" + `
Media: ` + "`img`, `figure`, `figcaption`, `picture`, `source`, `video`, `audio`" + `
Tables: ` + "`table`, `thead`, `tbody`, `tr`, `th`, `td`, `caption`" + `
Code: ` + "`pre`, `code`, `blockquote`, `cite`, `kbd`" + `
SVG: ` + "`svg`, `path`, `circle`, `ellipse`, `rect`, `line`, `polyline`, `polygon`, `g`, `defs`, `text`, `tspan`, `use`" + `
Links: ` + "`a` (http/https only)" + `
Fonts: ` + "`<link rel=\"stylesheet\" href=\"https://fonts.googleapis.com/...\">` (also `fonts.bunny.net`, `cdn.jsdelivr.net/npm/@fontsource/*`)" + `

## Banned (sanitizer strips silently in lossy mode, errors in strict mode)

` + "`<script>`, `<style>`, `<iframe>`, `<embed>`, `<object>`, `<link rel>`" + ` (except font hosts),
` + "`<meta>`, `<base>`, `<form>`, `<input>`, `<button>`, `<select>`, `<textarea>`" + `.
All ` + "`on*`" + ` event handlers (` + "`onclick`, `onload`" + `, …).
Inline ` + "`style`" + ` attribute (use Tailwind classes instead).
` + "`javascript:`, `data:text/html`, `vbscript:`" + ` URL schemes.

## Gumroad commerce — buy button

` + "```html" + `
<a class="gumroad-button"
   href="https://gumroad.com/l/<permalink>"
   data-gumroad-overlay-checkout="true">Buy now</a>
` + "```" + `

The ` + "`gumroad-button`" + ` class is required to bind the click handler.
The class composes with Tailwind: ` + "`class=\"gumroad-button bg-black text-white px-8 py-4\"`" + `.
The ` + "`href`" + ` must be a valid Gumroad product URL.

## Gumroad commerce — product card embed

` + "```html" + `
<div class="gumroad-product-embed"
     data-gumroad-product-id="<permalink>"></div>
` + "```" + `

Renders a product card iframe inline. Wrap multiple in a Tailwind grid for a
product grid:

` + "```html" + `
<div class="grid grid-cols-3 gap-4">
  <div class="gumroad-product-embed" data-gumroad-product-id="abc"></div>
  <div class="gumroad-product-embed" data-gumroad-product-id="def"></div>
  <div class="gumroad-product-embed" data-gumroad-product-id="ghi"></div>
</div>
` + "```" + `

## Product metadata interpolation

Pages can reference the linked product's data with ` + "`{{token}}`" + ` placeholders.
Tokens are expanded server-side BEFORE sanitization, so the resulting URLs
and text flow through the same allowlist as anything else you write.
Use these instead of hardcoding the product name/price/URL — that way the
Page stays correct when the product is renamed or repriced.

Available tokens (resolve against the FIRST linked product):

- ` + "`{{product.name}}`" + ` — e.g. ` + "`Beautiful films widget`" + `
- ` + "`{{product.price}}`" + ` — formatted with currency symbol, e.g. ` + "`$5`" + `
- ` + "`{{product.price_cents}}`" + ` — raw integer, e.g. ` + "`500`" + `
- ` + "`{{product.url}}`" + ` — product page URL, e.g. ` + "`https://seller.gumroad.com/l/abc`" + `
- ` + "`{{product.checkout_url}}`" + ` — same URL with ` + "`?wanted=true`" + ` appended (instant checkout)
- ` + "`{{product.thumbnail_url}}`" + ` — image URL, empty string if no thumbnail
- ` + "`{{seller.name}}`" + ` — display name (falls back to username)
- ` + "`{{seller.username}}`" + ` — handle, e.g. ` + "`gumbofilm`" + `

Unknown tokens (typos, future tokens) are left literally in the output so
you can spot them. Tokens inside ` + "`<script>`/`<style>`" + ` make no difference —
those tags get stripped regardless.

## Tailwind tips

Arbitrary values for one-off needs: ` + "`rotate-[3deg]`, `text-[180px]`, `shadow-[20px_20px_0_#000]`" + `.
Brutalist aesthetic — heavy borders, monospace, bold colors:
` + "`border-[8px] border-black`, `font-mono`, `bg-yellow-300`" + `.

## Example (brutalist hero with interpolation)

` + "```html" + `
<section class="bg-yellow-300 border-b-[8px] border-black py-32">
  <h1 class="font-mono text-[160px] leading-none font-black uppercase">{{product.name}}</h1>
  <p class="font-mono text-2xl mt-8">{{product.price}} from {{seller.name}}</p>
  <a class="gumroad-button mt-12 inline-block bg-black text-yellow-300 font-mono text-3xl px-8 py-4 border-[8px]"
     href="{{product.checkout_url}}"
     data-gumroad-overlay-checkout="true">Get it →</a>
</section>
` + "```" + `
`
