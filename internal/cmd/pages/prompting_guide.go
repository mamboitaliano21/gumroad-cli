package pages

// PromptingGuide is the agent guide bundled into `gumroad pages init`.
// Keep in sync with gumroad/app/models/pages/prompting_guide.rb.
const PromptingGuide = `# Designing Gumroad Pages

A Gumroad Page is sanitized HTML rendered on gumroad.com. Output a single HTML
fragment using only the allowed tags below. Style with Tailwind classes.

## Starting from ` + "`gumroad pages init <permalink>`" + `

` + "`gumroad-page.html`" + ` already shows the real linked product — name, price,
description, cover, and per-tier pricing cards are concrete values pre-baked
from ` + "`GET /v2/products/<permalink>`" + `. Iterate on the design, not on
placeholder copy. The visual you see in the browser is the visual a buyer sees.

The only tokens left in the file are per-tier ` + "`{{product.variants[N].checkout_url}}`" + `
on the Buy buttons — those expand server-side at render so the published
checkout pre-selects the correct tier. Replace any concrete value with a
token from the table below if you want auto-sync (e.g. swap the hardcoded
price for ` + "`{{product.price}}`" + ` so the page tracks future repricing).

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
` + "`javascript:`, `data:text/html`, `vbscript:`, `mailto:`, `tel:`" + ` URL schemes,
and hash anchors like ` + "`href=\"#features\"`" + ` — only ` + "`http://`/`https://`" + ` survive.

## Sanitizer gotchas

These look fine but get rejected. Skip the cycle.

- **No in-page hash anchors.** ` + "`<a href=\"#pricing\">`" + ` for jump links is rejected
  as a disallowed scheme. Pages render as a single scroll; if you want
  navigation between sections, leave it out or fall back to a plain
  ` + "`<button>`" + `… wait, ` + "`<button>`" + ` is also banned. Single-page scroll only.
- **No ` + "`mailto:`" + ` (or ` + "`tel:`" + `) anywhere — including inside ` + "`{{product.description}}`" + `.**
  Token expansion happens BEFORE sanitization, so any ` + "`<a href=\"mailto:…\">`" + `
  inside the source product's description is submitted to the sanitizer
  as if you had typed it. If the product's description contains
  ` + "`mailto:`" + ` links and you template ` + "`{{product.description}}`" + `, strict mode
  will fail. Either replace the token with hand-written copy, or pass
  ` + "`--mode lossy`" + ` to silently strip the offending links.
- **No ` + "`stroke-width`" + ` SVG attribute.** Heroicons-style outline icons use
  ` + "`<svg stroke=\"currentColor\" stroke-width=\"1.5\" fill=\"none\">`" + ` — the
  sanitizer accepts ` + "`stroke`" + ` and ` + "`fill`" + ` but not ` + "`stroke-width`" + `. Use the
  Tailwind class instead: ` + "`<svg class=\"stroke-[1.5]\" …>`" + `. Or use solid
  icons (no stroke needed at all).

## Buy buttons

Use a plain ` + "`<a>`" + ` pointing at ` + "`{{product.checkout_url}}`" + `:

` + "```html" + `
<a href="{{product.checkout_url}}"
   class="inline-block bg-black text-white px-8 py-4 rounded">
  Buy for {{product.price}}
</a>
` + "```" + `

` + "`{{product.checkout_url}}`" + ` resolves directly to the checkout page
(` + "`gumroad.com/checkout?product=<perm>`" + `), so the buyer skips the product
page entirely. Use Tailwind classes for all styling — every Tailwind class works.

## Product card embed

For grids of multiple products (a profile or store front), drop in a
prebuilt card iframe. This one is fine because it's a ` + "`<div>`" + `, not a button:

` + "```html" + `
<div class="gumroad-product-embed"
     data-gumroad-product-id="<permalink>"></div>
` + "```" + `

Wrap multiple in a Tailwind grid:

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
- ` + "`{{product.description}}`" + ` — rich-text description as HTML (sanitized server-side; prefer this over ad-hoc body copy, but mind the ` + "`mailto:`" + ` gotcha above)
- ` + "`{{product.url}}`" + ` — product page URL, e.g. ` + "`https://seller.gumroad.com/l/abc`" + `
- ` + "`{{product.checkout_url}}`" + ` — direct checkout page URL (` + "`gumroad.com/checkout?product=<perm>`" + `), bypasses the product page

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
- ` + "`{{product.variants[N].checkout_url}}`" + ` — direct checkout URL with the Nth tier pre-selected (` + "`gumroad.com/checkout?product=<perm>&option=<external_id>`" + `). Use this on per-tier CTAs — bare ` + "`{{product.checkout_url}}`" + ` lets the checkout page default the tier, which on a tiered product with a Free/PWYW tier first silently routes paid-tier CTAs to a $0 checkout.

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
For SVG icon stroke widths use ` + "`stroke-[1.5]`" + ` (the ` + "`stroke-width`" + ` attr is banned).

## Example (single-product hero)

` + "```html" + `
<section class="px-8 py-32 text-center">
  <h1 class="text-6xl font-bold">{{product.name}}</h1>
  <p class="mt-6 text-xl text-gray-600 max-w-2xl mx-auto">
    {{product.description}}
  </p>
  <p class="mt-8 text-lg">
    ★ {{product.rating}} · {{product.review_count}} reviews
  </p>
  <a href="{{product.checkout_url}}"
     class="mt-12 inline-block bg-black text-white text-xl px-10 py-5 rounded-lg">
    Buy for {{product.price}}
  </a>
</section>
` + "```" + `

## Example (tiered product with cover gallery and per-tier pricing)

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
  <a href="{{product.variants[1].checkout_url}}"
     class="mt-12 inline-block bg-black text-white px-8 py-4 rounded">
    Buy {{product.variants[1].name}}
  </a>
</section>
` + "```" + `
`
