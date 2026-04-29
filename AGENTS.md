# AGENTS.md

Direction for coding agents (pi, Claude Code, Cursor, Aider, Codex, etc.) working with this template.

This file is the source of truth for how the template is structured, what its conventions are, and how to adapt it for a new project. Read it once before making changes. It's intentionally narrative — read top to bottom.

## What this is

`cell-documented` is a starter template for static handbook-style sites in Go. It encodes a particular set of design decisions so a new project doesn't have to re-derive them:

- **Single Go binary** renders typed in-process data into HTML.
- **Single CSS file** for the entire site, driven by CSS custom properties at the top.
- **Zero JavaScript by default.** Add JS per-page via a conditional loader when (and only when) you need it.
- **No build-time dependencies** beyond Go stdlib.
- **One file per page**, one render function per file. Composition over abstraction.

The template is the *minimal* form factor. Several richer patterns exist (typed-block document model, docx export, dynamic-data adapter, decision-tree diagrams) but are not in this repo — they're documented at the bottom of this file with porting instructions.

## File map

```
cmd/celldoc/main.go              CLI plumbing. Single subcommand: build.
internal/site/chrome.go          Page enum, navItems, pageFile, Link(), Chrome,
                                 chromeFuncs, head/nav/footer template fragments.
                                 Brand wordmark is the const Brand here.
internal/site/styles.go          One CSS const for the whole site. :root theme block
                                 at top; component CSS below; print stylesheet at the
                                 bottom; project-specific section reserved at the very
                                 bottom for additions that don't belong upstream.
internal/site/build.go           Page registry. Build() iterates a slice of
                                 (filename, render-function) pairs.
internal/site/render_index.go    Sample home page that demonstrates every component.
                                 Replace this file's body when adapting; keep the
                                 structural pattern.
.github/workflows/pages.yml      GitHub Pages deploy on push to main.
README.md                        Human-facing intro.
docs/customizing.md              Deeper walkthrough for less-common edits.
skills/cell-documented/SKILL.md  pi skill: scaffold a new site from this template.
LICENSE                          Apache 2.0.
```

## The core conventions

**Convention 1 — One file per page, one function per file.**
`render_<slug>.go` exports `Render<Name>(w io.Writer) error`. Build() iterates a slice that maps filename → render function. Adding a page is three small edits in three files. Don't introduce a "renderer registry" abstraction; the slice in build.go *is* the registry.

**Convention 2 — Templates compose fragments.**
Every page template is parsed as `headFragment + navFragment + <pageBody> + footerFragment`. The fragments are declared as `const` in chrome.go. Don't fork the chrome per page — extend it (e.g. via a `headFragmentSubdir` variant if a page lives in a subdirectory and needs a different relative path to styles.css).

**Convention 3 — Link() everywhere; never hand-craft hrefs.**
`Link(PageX, "anchor")` returns the right relative path. If you typo the page name it panics at build time — that's the design, it's better than a silently-broken link in production.

**Convention 4 — One CSS file. Theme variables at the top. Components below. Project-specific at the bottom.**
The `:root { ... }` block in styles.go is the theme. Everything below uses `var(--accent)` etc. Re-skinning the whole site is a one-block edit. When a project grows component CSS that doesn't belong upstream (e.g. domain-specific cards), put it under the `Project-specific components` divider at the very bottom of the file.

**Convention 5 — Status colors are semantic, not visual.**
Use `pill-good` / `pill-info` / `pill-warn` / `pill-bad` / `pill-neutral`, not `pill-green` / `pill-blue`. The semantic name survives a re-skin; a color name doesn't. Same for callouts (`callout-warn` not `callout-amber`) and counts (`count-good` not `count-mint`).

**Convention 6 — Zero JS by default. Conditional loader when needed.**
Don't put `<script>` tags in `headFragment`. When a single page needs a client-side library (Mermaid, KaTeX, etc.), thread a boolean through to a `headFragmentSubdir` variant or pass `UsesMermaid bool` through the page's view model. The other pages stay JS-free. See "Patterns" below for an example port.

**Convention 7 — Generated files are gitignored. Source is data + Go.**
`site/` is gitignored. Pages regenerate from `render_*.go` plus whatever data those files reference. Don't hand-edit anything in `site/` and expect it to survive a rebuild.

## Adapting for a new project

When you (the agent) clone this template for a new project, do these things in order:

### 1. Rename the module

```sh
# In go.mod, change:
module github.com/klp/cell-documented
# to:
module github.com/<owner>/<your-project-name>
```

Then update the import path in `cmd/celldoc/main.go`. Verify with `go build ./...`.

### 2. Rename the CLI binary

If the project's CLI shouldn't be `celldoc`, rename `cmd/celldoc/` to `cmd/<your-name>/`. Update README.md and `.github/workflows/pages.yml` (the `go run` invocation).

### 3. Set the brand

`internal/site/chrome.go` has a single `const Brand = "cell-documented"`. Change it to your project's wordmark. Keep it short — it appears in 14px uppercase nav typography. Two-to-four words is the comfortable range.

### 4. Set the theme

Open `internal/site/styles.go`. Change the `:root { ... }` block. The most important variables:

- `--accent` — the brand color. Most callers use this.
- `--accent-ink` — text-on-light variant of the accent (darker; usually 25% darker than `--accent`).
- `--accent-soft` — tinted background variant (lighter; usually a 5–8% tint of `--accent`).
- `--stripe` — the iridescent left-edge gradient. Set to `none` to disable.

The semantic palette (`--mint`, `--amber`, `--rose`) rarely needs changing. Theme tweaking should take 5 minutes, not 5 hours.

### 5. Define your pages

In `chrome.go`:

```go
const (
    PageIndex Page = "index"
    PageGuide Page = "guide"   // example
    PageRefs  Page = "refs"
)

var navItems = []navItem{
    {PageIndex, "Home"},
    {PageGuide, "Guide"},
    {PageRefs, "References"},
}

var pageFile = map[Page]string{
    PageIndex: "index.html",
    PageGuide: "guide.html",
    PageRefs:  "refs.html",
}
```

For each page, write `render_<slug>.go` (model the structure on `render_index.go`) and append to `build.go`'s `pages` slice.

### 6. Replace the sample index

`render_index.go` is a demo page. Replace its body with your project's actual home page. Keep the structural pattern (NewChrome, template parse, Execute) — that's the convention every page follows.

### 7. Verify

```sh
go build ./...
go run ./cmd/celldoc build --verbose
open site/index.html
```

If the site renders and the nav highlights correctly across pages, you're done with the scaffolding step.

## Patterns from the source project (port on demand)

This template was extracted from `risk-management-updates` (a richer handbook). Several patterns there are useful but didn't make the minimal cut. When a project actually needs one, port it. Each entry below tells the agent enough to do the port.

### Pattern A — Typed-block document model

**When useful.** Any project rendering many handbook-style documents (job aids, guides, runbooks) where the content is data, not HTML. Lets you add a new doc by writing a Go literal of paragraphs/bullets/tables/callouts and pointing a renderer at it.

**Source.** `internal/site/content.go` (`DocBlock`, `DocBody`, `DocSection`, `QCDocument`, `QCDocumentsIndex`) and `internal/site/render_qc_documents.go` in `risk-management-updates`.

**Port summary.**

1. Add types to a new `internal/site/content.go` (rename `QCDocument` → `Doc`, `QCDocumentsIndex` → `DocIndex`):
   - `DocBlock{Kind, Text, Items, Table, Callout}` — typed block. Kind in `para|bullets|ordered|table|callout`.
   - `DocSection{Heading, Blocks []DocBlock}`.
   - `DocBody{AtAGlance []string, Sections []DocSection}`.
   - `Doc{Slug, Title, Subtitle, Audience, Form, Status, Version, Body DocBody, ...}`.
2. Add `render_docs.go` and `render_doc.go` from the source.
3. Add a `Page` constant + nav entry + pageFile entry for the docs landing page.
4. The doc subpages live under `docs/` (or your slug) — that means a `headFragmentSubdir` and `navFragmentSubdir` constant in chrome.go that pulls `styles.css` from the parent directory.
5. CSS: append the `.doc-*` rules from the source project's styles.go into the project-specific section at the bottom of styles.go.

### Pattern B — OOXML docx export (zero-dep)

**When useful.** Project needs to export the same content as Word documents (.docx) for offline review, comment threads in Word, etc. The source project uses this for Quality-Compliance review of draft job aids.

**Source.** `internal/docx/docx.go` and `internal/docx/templates.go` in `risk-management-updates`. Plus `internal/site/export_docx.go` for the mapping layer.

**Port summary.** The `internal/docx/` package is genuinely standalone and zero-dep — copy it wholesale. The mapping layer (`export_docx.go`) takes the project's content type and emits the docx package's abstract `Document`. Adapt the mapping to your content type. Add an `export-docx` subcommand to the CLI alongside `build`.

**Caveat.** As of the source-of-record date, `internal/docx/` does not yet support image embedding. If your project needs images in docx, that's an extension (~150 lines: image part in zip, rels, drawing XML, optional SVG fallback via `asvg:svgBlip`).

### Pattern C — Dynamic-data adapter

**When useful.** A page on the site needs to reflect live external data (a Jira board, GitHub Issues, Linear, a CSV, an API). The pattern: define a small adapter interface, write a concrete adapter for the data source, build a view model, snapshot it for delta detection, render. Offline fixtures let CI run without credentials.

**Source.** `internal/jira/`, `internal/app/`, `internal/report/` in `risk-management-updates`.

**Port summary.**

1. Define a `Report` view model in your project (issues, metrics, dates).
2. Write a fetcher for your data source (HTTP client + auth + JQL/equivalent).
3. Add an analyze step that turns raw data into the `Report`.
4. Snapshot to `data/last_snapshot.json` (gitignored) and compute delta lines for executive summary.
5. Status page renderer takes `*Report` (or nil for "no live data") and a markdown notes blob.
6. CLI: `--with-jira` (or your source) and `--offline-fixture FILE` flags.

The pattern is the value, not the Jira-specific code. Lift the structure, write the adapter for whatever you're integrating with.

### Pattern D — Decision-tree (Mermaid) blocks

**When useful.** Project authors decision flowcharts as part of its content. Mermaid is text-based, version-controllable, and renders client-side.

**Source.** `internal/site/content.go` `DocMermaid` field on `DocBlock`, plus the `UsesMermaid` thread in `render_qc_documents.go`.

**Port summary.**

1. Add `DocMermaid{Caption, Source, Alt}` and a `mermaid` Kind to your DocBlock.
2. In your page renderer, build a `UsesMermaid bool` by walking the doc's blocks for any `Kind == "mermaid"`.
3. Conditional script loader in `headFragment`:

   ```html
   {{if .UsesMermaid}}<script type="module">
     import mermaid from "https://cdn.jsdelivr.net/npm/mermaid@10/dist/mermaid.esm.min.mjs";
     mermaid.initialize({ startOnLoad: true, theme: "base", securityLevel: "loose" });
   </script>{{end}}
   ```

4. Render the block as `<figure class="doc-diagram"><div class="mermaid" role="img" aria-label="ALT">SOURCE</div><figcaption>CAPTION</figcaption></figure>`.

### Pattern E — Ratification-packet cards

**When useful.** Project surfaces curated bundles of source items behind a single review ask (not unique to risk-management work — applies to any decision-batching workflow: design reviews, RFC packets, change-management bundles).

**Source.** `internal/site/render_team_review.go` and the `TeamReview` / `TeamPacket` types in `content.go`.

**Port summary.** Lift the types and renderer; the CSS is in the source styles.go under `Team-review packet cards`. Cards have a cobalt left rule, code badge, ratification-ask paragraph, rationale, optional flag callout, expandable item list with status pills, and a footer summarizing what flips on approval.

## When in doubt

- Read `render_index.go` first — it's the canonical example of every convention.
- When adding a new component, check if an existing semantic class fits before naming a new one.
- When a customization feels like it's fighting the template, it probably is. The template is opinionated on purpose; some projects want a different opinion. Fork, then customize.
- The conventions exist because they're cheap to follow and expensive to break. Follow them unless you have a specific reason not to. When you break a convention, document why in a comment.

## Source-of-record

This template was extracted from `risk-management-updates` (a Datavant Life Sciences Quality Compliance program handbook). The richer patterns documented above remain in that source repo and can be ported here on demand. The patterns predate this template; cell-documented is the slimmest viable extraction.
