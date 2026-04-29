---
name: cell-documented
description: Scaffold a new static handbook-style site in Go from the cell-documented template. Use when the user wants to start a new documentation, handbook, RFC index, or knowledge-base site that should look polished by default. Walks the agent through cloning the template, renaming the module, setting brand and theme, and defining pages. Skip this skill when the user has an existing project with its own conventions.
license: Apache-2.0
---

# cell-documented — scaffold skill

This skill helps an agent stand up a new site from the `cell-documented` template. The template lives at `https://github.com/klp/cell-documented` and is documented in detail in its own `AGENTS.md`. Read that file before starting; it's the source of truth.

## When to use

Trigger this skill when the user asks for any of:

- "Start a new handbook site"
- "Create a documentation site like the one in `<other project>`"
- "Set up a static site for our team's <runbook / RFCs / playbook / SOPs>"
- "I want a small static site with that cobalt-and-iridescent look"

Do **not** use this skill when the user is editing an existing site or just wants help with a specific page — at that point read the project's own `AGENTS.md` and follow its conventions.

## Inputs you need from the user

Ask these up front, in one batch, before any tool calls. Do not start scaffolding before you have answers:

1. **Project name** (will become repo and module slug, kebab-case).
2. **Repo location** — personal account or org? Public or private?
3. **Brand color** — a hex (will become `--accent`). If the user doesn't have one, propose three options (cobalt `#3B5AF0`, forest `#137752`, terracotta `#B8543E`) and let them pick.
4. **Initial pages** — list of (slug, label) pairs. Default minimum: just `index`.
5. **Iridescent stripe** — keep, disable, or customize?
6. **CLI binary name** — defaults to project slug; override allowed.

## Procedure

Once inputs are collected:

### 1. Clone the template

```bash
git clone https://github.com/klp/cell-documented <project-name>
cd <project-name>
rm -rf .git
git init
```

### 2. Rename the module

Edit `go.mod`:

```
module github.com/<owner>/<project-name>
```

Update the import in `cmd/celldoc/main.go` to match. Then `go build ./...` to verify.

### 3. Rename the CLI binary

If the user wanted a different binary name:

```bash
git mv cmd/celldoc cmd/<binary-name>
# Update .github/workflows/pages.yml: change "go run ./cmd/celldoc build" to "go run ./cmd/<binary-name> build"
# Update README.md references
```

### 4. Set the brand wordmark

`internal/site/chrome.go`:

```go
const Brand = "<project-name>"
```

Keep it short — appears in 14px uppercase. 2–4 words is the comfortable range.

### 5. Set the theme color

`internal/site/styles.go`, in the `:root { ... }` block, change:

```css
--accent:      <user-chosen-hex>;
--accent-soft: <8% tint>;
--accent-ink:  <25% darker>;
```

If the user disabled the iridescent stripe, also set `--stripe: none;`.

### 6. Define pages

For each (slug, label) the user gave:

- Add `Page<Name> Page = "<slug>"` constant in `chrome.go`.
- Add `{Page<Name>, "<Label>"}` to `navItems`.
- Add `Page<Name>: "<slug>.html"` to `pageFile`.
- Create `internal/site/render_<slug>.go`, modeled on `render_index.go`. Replace the body with a placeholder hero + section.
- Append the page to `build.go`'s `pages` slice.

If only `index` was requested, `render_index.go` already exists — replace its body with a bespoke landing page for the user's project.

### 7. Strip the sample content from index

The shipped `render_index.go` is a kit-demo (status pills, callouts, tables). Replace it with content that introduces the user's project. Keep the structural pattern; replace the body's `const indexBody`.

### 8. Commit and push

```bash
git add -A
git commit -m "Initial commit: scaffolded from cell-documented"
gh repo create <owner>/<project-name> --<public|private> --source=. --push
```

(Or instruct the user to do this manually if no `gh` CLI is available.)

### 9. Enable GitHub Pages

In the repo settings: Settings → Pages → Source = "GitHub Actions". The workflow at `.github/workflows/pages.yml` will build and deploy on every push to main.

### 10. Verify

```bash
go run ./cmd/<binary-name> build --verbose
open site/index.html
```

Confirm:
- Site renders without errors.
- Brand wordmark shows in nav and footer.
- Accent color applied (eyebrow, accent word in H1, link color, brand mark).
- All declared pages are reachable from the nav.
- Active page is highlighted in nav.

## Patterns to add later (don't add now)

The template ships minimal. Don't add these unless the user explicitly asks; doing so up-front bloats the project. Each of these is documented at the end of the template's `AGENTS.md`:

- **Pattern A** — Typed-block document model (when the project has many handbook documents).
- **Pattern B** — OOXML docx export (when the project needs Word output).
- **Pattern C** — Dynamic-data adapter (when a page reflects live API data).
- **Pattern D** — Decision-tree (Mermaid) blocks (when the project authors flowcharts).
- **Pattern E** — Ratification-packet cards (when the project batches decisions for review).

If the user asks for one of these, read the source patterns from the template's source-of-record project (referred to in `AGENTS.md` as `risk-management-updates`) and port the relevant code with the user's new naming/types. The source repo is private; if you don't have access, ask the user to point you at it or provide the relevant files.

## Common pitfalls

- **Don't fork the chrome per page.** Extend it. The template's design assumes one `headFragment` and one `navFragment` for root-level pages, plus subdirectory variants if needed.
- **Don't rename semantic CSS classes to color names.** `pill-good` not `pill-mint`. The semantic name survives a re-skin; a color name doesn't.
- **Don't introduce a JS framework.** The template's whole point is zero-JS-by-default. If the user truly needs interactivity beyond Mermaid-style conditional loaders, push back hard before adding React/Vue/etc. — odds are static HTML solves the problem.
- **Don't put generated files in git.** `site/` is gitignored by default. CI rebuilds on push. Local previews regenerate on `go run`.

## What this skill does not do

- It doesn't write the user's actual documentation content. After scaffolding, the user populates the pages themselves (or asks the agent to draft specific pages, which is normal page-editing work, not skill-invocation work).
- It doesn't migrate from another framework. Migrating from Hugo / Docusaurus / VuePress / etc. is a separate workflow.
- It doesn't add Pattern A–E. Those are deliberate later-phase moves.
