# cell-documented

A small, opinionated starter template for static handbook-style sites in Go. One binary renders typed in-process data into branded HTML. Zero JavaScript by default. One CSS file you can re-skin in 30 seconds. Designed to be forked and customized — the source is the documentation.

## Quick start

```sh
git clone https://github.com/klp/cell-documented my-handbook
cd my-handbook
go run ./cmd/celldoc build --verbose
open site/index.html
```

The sample home page exercises every component in the kit (hero, sections, callouts, tables, status pills, counts strip, see-also). Read it once, then start replacing.

## What's in here

```
cmd/celldoc/main.go              CLI: build [--out-dir DIR] [--verbose]
internal/site/
  chrome.go                      Page enum, nav, link resolver, head/footer fragments
  styles.go                      Single CSS const. Theme block at top, components below.
  build.go                       Page registry + entry point.
  render_index.go                Sample home page that demonstrates every component.
.github/workflows/pages.yml      GitHub Pages deploy on push to main.
docs/customizing.md              Deeper walkthrough — when you want to go past the README.
AGENTS.md                        Direction for any coding agent (pi, Claude Code, Cursor, Codex).
skills/cell-documented/SKILL.md  pi skill: scaffold a new site from this template.
```

## Re-skin in 30 seconds

Open `internal/site/styles.go`. The top block is:

```css
:root {
  --accent:      #3B5AF0;   /* swap this for your brand color */
  --accent-soft: #E8ECFE;
  --accent-ink:  #1E3AC0;
  ...
}
```

Change `--accent` and the matching `-soft` / `-ink` derivations, rebuild, done. The whole site recolors. The hero accent word, the nav active-state, the page eyebrows, the link color, the callouts, the brand mark — all driven from the same three variables.

To disable the iridescent left-edge stripe, set `--stripe: none;` in the same block.

## Add a page

1. **chrome.go** — append a `Page` constant + a `navItems` entry + a `pageFile` entry.
2. **render_yourpage.go** — copy `render_index.go`'s shape: build a model with `NewChrome`, parse a template that composes `headFragment + navFragment + yourBody + footerFragment`, execute.
3. **build.go** — append to the `pages` slice.

Three files, one new constant, one render function. That's the whole pattern.

## Add a status pill / callout variant / counts color

`styles.go` keeps semantic states grouped and minimal. Append a `.pill-yourstate` / `.callout-yourvariant` rule using the existing semantic colors (`--mint`, `--amber`, `--rose`) or define a new one in `:root`.

## What this template gives you

- **Branding system** built on CSS custom properties — change one variable, the whole site recolors.
- **Page architecture** with a central `Link()` resolver — typos fail at build time, not silently in production.
- **Zero-JS by default** — the sample page works with JavaScript disabled. Add Mermaid or other client-side libraries on a per-page basis when you need them (see `docs/customizing.md`).
- **Print-friendly out of the box** — a print stylesheet strips chrome and keeps content readable.
- **GitHub Pages deploy** wired to push-to-main.

## What this template doesn't give you

This is the **minimal** form factor. The following patterns exist in the parent project (`risk-management-updates`) and can be lifted into a fork when needed:

- **Typed-block document model** (`DocBlock`, `DocBody`, `DocSection`) for handbook-style documents authored as Go data — see `AGENTS.md` § Patterns.
- **OOXML docx export** — zero-dep Word-2007+ output mirroring the same content model.
- **Dynamic data adapter** (live API → page) — the Jira-style live-status pattern.
- **Decision tree (Mermaid) blocks** with conditional script loading.
- **Ratification packet pattern** — collapsible cobalt-rule cards with status-aware coverage labels.

`AGENTS.md` describes each pattern in enough detail that an agent can port it from the source repo when a project actually needs it. That's the "agent-extensible" part of the template.

## Use with pi

If you use pi (the coding-agent harness this template was originally authored from), there's a skill at `skills/cell-documented/SKILL.md` that walks an agent through scaffolding a new project from this template. Install:

```sh
mkdir -p ~/.pi/agent/skills
ln -s "$(pwd)/skills/cell-documented" ~/.pi/agent/skills/cell-documented
```

Then in any project: `/skill:cell-documented` and the agent loads the scaffolding workflow.

## License

Apache 2.0 — see `LICENSE`.
