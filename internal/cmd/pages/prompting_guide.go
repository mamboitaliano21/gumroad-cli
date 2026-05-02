package pages

// PromptingGuide is the agent guide bundled into `gumroad pages init`.
// Keep in sync with gumroad/app/models/pages/prompting_guide.rb.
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

Product identity:

- ` + "`{{product.name}}`" + ` — e.g. ` + "`Beautiful films widget`" + `
- ` + "`{{product.description}}`" + ` — rich-text description as HTML (sanitized server-side; prefer this over ad-hoc body copy)
- ` + "`{{product.url}}`" + ` — product page URL, e.g. ` + "`https://seller.gumroad.com/l/abc`" + `
- ` + "`{{product.checkout_url}}`" + ` — same URL with ` + "`?wanted=true`" + ` appended (instant checkout)

Pricing:

- ` + "`{{product.price}}`" + ` — formatted with currency symbol, e.g. ` + "`$5`" + ` or ` + "`€64`" + `
- ` + "`{{product.price_cents}}`" + ` — raw integer, e.g. ` + "`500`" + `

Social proof:

- ` + "`{{product.rating}}`" + ` — average rating, e.g. ` + "`4.8`" + ` (` + "`0.0`" + ` if no reviews)
- ` + "`{{product.review_count}}`" + ` — number of ratings, e.g. ` + "`213`" + ` (` + "`0`" + ` if no reviews)

Visuals:

- ` + "`{{product.thumbnail_url}}`" + ` — single thumbnail URL, empty string if none set
- ` + "`{{product.cover_url}}`" + ` — first cover image URL (the main hero shot), empty string if none
- ` + "`{{product.covers[N].url}}`" + ` — Nth cover image URL (0-indexed); empty string if N is out of bounds

Variants / pricing tiers:

- ` + "`{{product.variants[N].name}}`" + ` — Nth variant's name, e.g. ` + "`MacWhisper Pro`" + `
- ` + "`{{product.variants[N].price}}`" + ` — Nth variant's full price (base + price_difference), formatted with currency, e.g. ` + "`€64`" + `
- ` + "`{{product.variants[N].description}}`" + ` — Nth variant's description, e.g. ` + "`1 license, personal use`" + `

Seller:

- ` + "`{{seller.name}}`" + ` — display name (falls back to username)
- ` + "`{{seller.username}}`" + ` — handle, e.g. ` + "`gumbofilm`" + `
- ` + "`{{seller.avatar_url}}`" + ` — avatar URL (default placeholder if no avatar uploaded)

Indexed tokens (` + "`covers[N]`, `variants[N]`" + `) are 0-indexed. Out-of-bounds
indices resolve to an empty string — safe to template more slots than the
product has and have the extras render as nothing.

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

## Example (tiered product with cover gallery, social proof, and per-tier pricing)

` + "```html" + `
<header class="px-8 py-12 border-b-2 border-black">
  <div class="flex items-center gap-4">
    <img src="{{seller.avatar_url}}" class="w-12 h-12 rounded-full" alt="{{seller.name}}" />
    <span class="font-medium">{{seller.name}}</span>
  </div>
  <h1 class="text-6xl font-black mt-8">{{product.name}}</h1>
  <p class="mt-4 text-xl">★ {{product.rating}} · {{product.review_count}} reviews</p>
</header>

<section class="grid grid-cols-2 gap-2 px-8 py-8">
  <img src="{{product.covers[0].url}}" class="w-full" alt="" />
  <img src="{{product.covers[1].url}}" class="w-full" alt="" />
  <img src="{{product.covers[2].url}}" class="w-full" alt="" />
  <img src="{{product.covers[3].url}}" class="w-full" alt="" />
</section>

<article class="prose prose-lg mx-auto px-8 py-12">{{product.description}}</article>

<section class="px-8 py-12 bg-gray-50">
  <h2 class="text-3xl font-bold mb-8">Pricing</h2>
  <div class="grid grid-cols-3 gap-6">
    <div class="border-2 border-black p-6">
      <h3 class="text-xl font-bold">{{product.variants[0].name}}</h3>
      <p class="text-sm mt-2">{{product.variants[0].description}}</p>
      <p class="text-3xl font-black mt-6">{{product.variants[0].price}}</p>
    </div>
    <div class="border-2 border-black p-6">
      <h3 class="text-xl font-bold">{{product.variants[1].name}}</h3>
      <p class="text-sm mt-2">{{product.variants[1].description}}</p>
      <p class="text-3xl font-black mt-6">{{product.variants[1].price}}</p>
    </div>
    <div class="border-2 border-black p-6">
      <h3 class="text-xl font-bold">{{product.variants[2].name}}</h3>
      <p class="text-sm mt-2">{{product.variants[2].description}}</p>
      <p class="text-3xl font-black mt-6">{{product.variants[2].price}}</p>
    </div>
  </div>
  <a class="gumroad-button mt-12 inline-block bg-black text-white px-8 py-4"
     href="{{product.checkout_url}}"
     data-gumroad-overlay-checkout="true">Buy now</a>
</section>
` + "```" + `
`
