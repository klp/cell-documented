// Package site builds a static handbook from in-process Go data.
//
// The architecture is small and intentional:
//
//   - Page is an enum of every top-level page in the site. Adding a page
//     is a one-line change to navItems and pageFile, plus a renderer.
//   - Link() resolves a Page (+ optional anchor) to a relative href. Use
//     it everywhere — never hand-craft hrefs in templates or content.
//   - Chrome is the small struct passed into the shared head/nav/footer
//     fragments. Each page builds its own Chrome with the right Current.
//   - styles.go is a single CSS const that drives every page; theme
//     variables at the top let you re-skin in 30 seconds without touching
//     component CSS.
//
// To customize for a new project:
//   1. Edit Brand below to your project name (one string).
//   2. Edit navItems / pageFile / Page constants for your pages.
//   3. Edit the theme variables at the top of styles.go for your color
//      palette (just --accent and --accent-ink in most cases).
//   4. Add render_<page>.go files for each page; wire them in build.go.
package site

import (
	"fmt"
	"html/template"
	"strings"
	"time"
)

// Brand is the wordmark shown in the site nav (top-left) and footer
// (bottom-left). One source of truth; change it here and every page
// updates. Keep it short — it appears in 14px uppercase nav typography.
const Brand = "cell-documented"

// Page identifies a top-level page in the site. Used by the nav to mark
// the current item, and by Link() to resolve cross-page references safely.
//
// Adding a page: append a constant here, an entry to navItems, and an
// entry to pageFile. Then write a render_<slug>.go and wire it into
// build.go's pages slice.
type Page string

const (
	PageIndex Page = "index"
	// PageDocs Page = "docs"   // example: uncomment to add a Docs page
)

// navItem is one entry in the persistent top nav. Order matters: it's
// the visual order shown to readers.
type navItem struct {
	Page  Page
	Label string
}

var navItems = []navItem{
	{PageIndex, "Home"},
	// {PageDocs, "Docs"},
}

// pageFile maps a Page to its on-disk filename, relative to the site
// output directory. Centralizing this means renaming a file is a one-line
// change and Link() callers can't drift.
var pageFile = map[Page]string{
	PageIndex: "index.html",
	// PageDocs: "docs.html",
}

// Link resolves a page+anchor reference to a relative href. Anchor may be
// empty. Panics on unknown page so a typo fails loudly at build time
// rather than producing a silently-broken link.
func Link(p Page, anchor string) string {
	f, ok := pageFile[p]
	if !ok {
		panic(fmt.Sprintf("site.Link: unknown page %q", p))
	}
	if anchor == "" {
		return f
	}
	return f + "#" + anchor
}

// Chrome is the data passed into the shared header/footer fragments.
// Each page builds its own Chrome with the appropriate Current value.
type Chrome struct {
	SiteTitle   string
	PageTitle   string // appears in <title>; the H1 is page-owned
	Current     Page
	Audience    string // optional pill under the H1, e.g. "For: engineers"
	GeneratedAt string
}

// NewChrome assembles default chrome for a page. PageTitle drives the
// browser tab text; SiteTitle is the brand wordmark.
func NewChrome(current Page, pageTitle, audience string) Chrome {
	return Chrome{
		SiteTitle:   Brand,
		PageTitle:   pageTitle,
		Current:     current,
		Audience:    audience,
		GeneratedAt: time.Now().UTC().Format("2006-01-02 15:04 UTC"),
	}
}

// chromeFuncs are the template helpers every page renderer composes
// into its own template.FuncMap. Centralized so behavior stays uniform.
func chromeFuncs() template.FuncMap {
	return template.FuncMap{
		"link": func(p, anchor string) string { return Link(Page(p), anchor) },
		"navItems": func() []navItem { return navItems },
		"join":     func(sep string, items []string) string { return strings.Join(items, sep) },
	}
}

// headFragment is the shared <head> block. Pages compose this with their
// own body via the page-level template.
const headFragment = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>{{.Chrome.PageTitle}} — {{.Chrome.SiteTitle}}</title>
<link rel="stylesheet" href="styles.css">
</head>
<body>
<div class="wrap">
`

// navFragment is the persistent top nav, rendered on every page. The
// "current" item gets aria-current and a CSS hook so readers always know
// where they are. The brand mark (◆) is a single character — easy to
// swap; see chrome.go's Brand constant for the wordmark itself.
const navFragment = `
  <nav class="site-nav" aria-label="Site sections">
    <a class="site-nav-brand" href="{{link "index" ""}}">
      <span class="brand-mark">◆</span>
      <span class="brand-word">{{.Chrome.SiteTitle}}</span>
    </a>
    <ul class="site-nav-list">
      {{$cur := .Chrome.Current}}
      {{range navItems}}
        <li>
          <a href="{{link (printf "%s" .Page) ""}}"
             {{if eq .Page $cur}}aria-current="page" class="is-current"{{end}}>
            {{.Label}}
          </a>
        </li>
      {{end}}
    </ul>
  </nav>
`

// footerFragment closes the page. Per-page "see also" navigation is
// rendered by the page itself, immediately above this fragment.
const footerFragment = `
  <footer class="site-footer">
    <div class="footer-brand">{{.Chrome.SiteTitle}}</div>
    <div class="footer-meta">Generated {{.Chrome.GeneratedAt}}</div>
  </footer>
</div>
</body>
</html>
`
