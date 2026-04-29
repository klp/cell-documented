# Customizing cell-documented

This is the deep-end guide. For most adaptations, `AGENTS.md` is enough — read it first. Come here when you want to do one of the things listed below.

## Re-skin to a different brand color

Open `internal/site/styles.go` and change the three `--accent*` variables:

```css
:root {
  --accent:      #3B5AF0;   /* primary brand color */
  --accent-soft: #E8ECFE;   /* tinted background — usually 5–8% tint of accent */
  --accent-ink:  #1E3AC0;   /* text-on-light variant — usually 25% darker than accent */
}
```

The matching pairs are not auto-derived; pick them deliberately. A useful tool: paste your accent into [hsluv.org](https://www.hsluv.org/) and pick visually-equal-lightness tints.

## Disable the iridescent stripe

Set `--stripe: none;` in `:root`. The `.wrap::before` rule still runs but the gradient becomes invisible.

To remove the rule entirely, delete the `.wrap::before` block in styles.go. Saves ~100 bytes of CSS.

## Change the brand mark

The `◆` glyph in the nav comes from `navFragment` in `chrome.go`:

```go
<span class="brand-mark">◆</span>
```

Replace with any single Unicode glyph, an inline SVG, or remove the span entirely. The CSS class `.brand-mark` only sets color and font size; you don't need to update CSS unless your replacement requires different sizing.

## Add a page that lives in a subdirectory

If you want pages at `/docs/<slug>.html` (rather than `/<slug>.html`), you need parallel chrome fragments because relative paths to `styles.css` differ.

Add to `chrome.go`:

```go
const headFragmentSubdir = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Chrome.PageTitle}} — {{.Chrome.SiteTitle}}</title>
<link rel="stylesheet" href="../styles.css">
</head>
<body>
<div class="wrap">
`

const navFragmentSubdir = /* same as navFragment, but with "../" before each {{link ...}} */
```

Compose subpages as `headFragmentSubdir + navFragmentSubdir + body + footerFragment`.

## Add a JS dependency to one page only

Don't put `<script>` in `headFragment`. Instead, thread a `UsesX bool` through your page's view model:

```go
m := struct {
    Chrome  Chrome
    UsesMermaid bool
}{
    Chrome:  NewChrome(...),
    UsesMermaid: docHasMermaidBlocks(doc),
}
```

In your page-specific head fragment:

```html
{{if .UsesMermaid}}<script type="module">
  import mermaid from "https://cdn.jsdelivr.net/npm/mermaid@10/dist/mermaid.esm.min.mjs";
  mermaid.initialize({ startOnLoad: true });
</script>{{end}}
```

Other pages stay JS-free. This pattern is documented as "Pattern D" in `AGENTS.md`.

## Add a new status pill

In `styles.go`, append next to the existing pill rules:

```css
.pill-myproject { background: var(--accent-soft); color: var(--accent-ink); }
```

Use `pill-myproject` as the modifier on `<span class="pill pill-myproject">My state</span>`. Prefer semantic names (`pill-pending-review`) over visual names (`pill-orange`) — semantic names survive a re-skin.

## Add a per-page see-also block

Already supported — see `render_index.go` for the pattern:

```html
<nav class="see-also" aria-label="See also">
  <h2 class="section-eyebrow">Where to next</h2>
  <ul>
    <li><a href="...">Link 1 &rarr; Page</a></li>
    <li><a href="...">Link 2 &rarr; Page</a></li>
  </ul>
</nav>
```

The `&rarr;` (→) at the end of each label is part of the convention — it signals "this leads somewhere else" visually.

## Use the kit without GitHub Pages

Delete `.github/workflows/pages.yml`. Build into any directory:

```sh
go run ./cmd/celldoc build --out-dir public
```

Serve with anything: nginx, S3, Cloudflare Pages, Netlify, `python3 -m http.server`. The site is plain static HTML with no runtime requirements.

## Embed assets

If you want images, fonts, or other assets in your site, the simplest approach is:

1. Create an `assets/` directory at the repo root.
2. Add an asset-copy step to `build.go`:

   ```go
   if err := copyDir("assets", filepath.Join(cfg.OutDir, "assets")); err != nil {
       return fmt.Errorf("site: copy assets: %w", err)
   }
   ```

3. Reference assets in HTML as `<img src="assets/logo.svg">`.

For a small, self-contained build, prefer `embed.FS` and Go's `//go:embed` directive — assets live in the binary, no copying needed.

## Vendoring Mermaid (or any CDN-loaded library)

CDN is fine for development and most production cases. To vendor, download the library to `assets/vendor/<lib>/<lib>.js` and reference locally instead of via CDN. Track upstream version in a file comment so future updates are easy.

## Print stylesheet

The default print stylesheet (at the bottom of styles.go) strips nav, see-also, footer, and the iridescent stripe. To customize:

```css
@media print {
  .my-class-to-hide { display: none !important; }
  .my-class-to-restyle { /* print-specific rules */ }
}
```

`!important` is correct here — print rules need to override component CSS that uses normal specificity.

## Adding tests

This template ships without tests because the surface is tiny and visual. If your fork grows substantively (multiple page renderers, content transformations, dynamic data), add tests:

- **Renderer smoke tests** (`render_*_test.go`): execute each renderer to a `bytes.Buffer`, assert no error, assert key strings are present.
- **Link-resolution tests** (`chrome_test.go`): every Page constant has a `pageFile` entry; `Link()` doesn't panic for any constant.
- **CSS sanity** (`styles_test.go`): the CSS const parses (`css/parser` from a third-party lib) and contains required tokens (`:root`, `.pill`, etc.).

The source project (risk-management-updates) has examples of all three.
