package site

import (
	"html/template"
	"io"
)

// RenderIndex writes index.html — the sample home page. It exercises
// every general-purpose component in styles.go (hero, sections, callout,
// table, counts strip, status pills, see-also) so a new project can see
// the kit at a glance and copy patterns into its own pages.
//
// Replace this file's content liberally when adapting for your project.
// Keep the structural pattern (Chrome + Funcs + template.Parse + Execute)
// — that pattern is how every page in the site is written.
func RenderIndex(w io.Writer) error {
	m := struct {
		Chrome Chrome
	}{
		Chrome: NewChrome(PageIndex, "Home", "For: anyone evaluating this template"),
	}
	t, err := template.New("index").Funcs(chromeFuncs()).Parse(
		headFragment + navFragment + indexBody + footerFragment,
	)
	if err != nil {
		return err
	}
	return t.Execute(w, m)
}

const indexBody = `
  <header class="hero">
    <div class="page-eyebrow">Sample home</div>
    <h1>A small, opinionated <span class="accent">handbook starter</span> in Go.</h1>
    <p class="audience-pill">{{.Chrome.Audience}}</p>
    <p class="hero-lead">cell-documented is a starter template for static handbook-style sites: a single Go binary that renders typed data into branded HTML. Zero JavaScript by default. One CSS file you can re-skin in 30 seconds. Designed to be forked and customized — the source is the documentation.</p>
  </header>

  <section class="section">
    <p class="section-eyebrow">What this page is</p>
    <h2>This sample page demonstrates every component in the kit.</h2>
    <p class="section-lead">Below are the general-purpose building blocks: callouts, tables, status pills, counts strips, and see-also navigation. Copy any pattern into your own pages, or remove what you don't need.</p>
  </section>

  <section class="section">
    <h2>At a glance</h2>
    <div class="counts-strip">
      <div class="count count-good"><div class="count-num">1</div><div class="count-label">CSS file</div></div>
      <div class="count count-info"><div class="count-num">0</div><div class="count-label">JS deps</div></div>
      <div class="count count-warn"><div class="count-num">~12</div><div class="count-label">Components</div></div>
      <div class="count count-neutral"><div class="count-num">3</div><div class="count-label">Source files</div></div>
    </div>
  </section>

  <section class="section">
    <h2>Status pill examples</h2>
    <p class="section-lead">Semantic states. Add new states by appending to <code>.pill-*</code> in styles.go.</p>
    <p>
      <span class="pill pill-good">Good / decided / done</span>
      <span class="pill pill-info">Info / draft</span>
      <span class="pill pill-warn">Warn / needs review</span>
      <span class="pill pill-bad">Bad / blocked</span>
      <span class="pill pill-neutral">Neutral / deferred</span>
    </p>
  </section>

  <section class="section">
    <h2>Callouts</h2>
    <div class="callout">
      <div class="callout-eyebrow">Default callout</div>
      <p>Used for tips, design rationale, and "if-you-only-read-one-thing" highlights.</p>
    </div>
    <div class="callout callout-warn">
      <div class="callout-eyebrow">Warning callout</div>
      <p>Used for caveats, edge cases, and known issues.</p>
    </div>
    <div class="callout callout-bad">
      <div class="callout-eyebrow">Bad / failure callout</div>
      <p>Used for errors, missing prerequisites, and blockers.</p>
    </div>
  </section>

  <section class="section">
    <h2>Tables</h2>
    <p class="section-lead">Single <code>.table</code> class. Wrap in <code>.table-wrap</code> for horizontal overflow on narrow viewports.</p>
    <div class="table-wrap">
      <table class="table">
        <thead>
          <tr><th>File</th><th>Role</th><th>When to edit</th></tr>
        </thead>
        <tbody>
          <tr><td>chrome.go</td><td>Page enum, nav, link resolver</td><td>When you add or rename a page.</td></tr>
          <tr><td>styles.go</td><td>Single CSS const for the whole site</td><td>When you re-skin (theme block at top), or add components (project-specific section at bottom).</td></tr>
          <tr><td>render_*.go</td><td>One per page; renders the body</td><td>When you author new content.</td></tr>
          <tr><td>build.go</td><td>Page registry + entry point</td><td>When you add a new page.</td></tr>
        </tbody>
      </table>
    </div>
  </section>

  <nav class="see-also" aria-label="See also">
    <h2 class="section-eyebrow">Where to next</h2>
    <ul>
      <li><a href="https://github.com/klp/cell-documented/blob/main/AGENTS.md">Adapt this template for a new project &rarr; AGENTS.md</a></li>
      <li><a href="https://github.com/klp/cell-documented/blob/main/docs/customizing.md">Deeper customization guide &rarr; docs/customizing.md</a></li>
      <li><a href="https://github.com/klp/cell-documented/blob/main/README.md">Quick start &rarr; README.md</a></li>
    </ul>
  </nav>
`
