package site

// CSS is the single stylesheet for every page. Its top block is the
// "theme" — design tokens you can override without touching component
// CSS. To re-skin, change `:root { ... }` only.
//
// The components below the theme are deliberately minimal and general-
// purpose: nav, hero, sections, callouts, tables, status pills, counts
// strip, see-also, footer. Add domain-specific component CSS at the
// bottom of the file (under "Project-specific components") so the
// upstream theme stays readable.
const CSS = `
/* ====================================================================
 * THEME — design tokens. Change these to re-skin the site.
 * ==================================================================== */

:root {
  /* Surfaces */
  --bg:        #ffffff;
  --bg-soft:   #F4F5F7;
  --bg-tint:   #FAFBFC;
  --card:      #ffffff;

  /* Ink (foreground text) */
  --ink:       #0E1116;  /* primary body */
  --ink-2:     #3A3F4B;  /* secondary body */
  --ink-3:     #6B7280;  /* muted / labels */

  /* Rules and shadow */
  --rule:      #E5E7EB;
  --shadow:    0 1px 2px rgba(14, 17, 22, 0.04), 0 4px 16px rgba(14, 17, 22, 0.04);

  /* Accent — the one color that defines your brand. The default is a
     cool cobalt; swap for any hex. accent-ink is for text-on-light;
     accent-soft is for tinted backgrounds (badges, pills, callouts). */
  --accent:      #3B5AF0;
  --accent-soft: #E8ECFE;
  --accent-ink:  #1E3AC0;

  /* Semantic colors — used by status pills and callout variants. */
  --mint:       #1F9A6B;  --mint-soft:  #E1F4EC;  /* good / done / decided */
  --amber:      #B5651D;  --amber-soft: #FCEFD9;  /* warn / review / drafting */
  --rose:       #B23A48;  --rose-soft:  #FBE3E5;  /* bad / blocked / failure */

  /* Geometry */
  --radius:    10px;
  --radius-sm: 6px;
  --max:       1120px;
  --gap:       24px;

  /* Iridescent stripe — set to "none" to disable. The stripe is a fixed
     4px gradient on the left edge of the page; see .wrap::before. */
  --stripe: linear-gradient(180deg, #3B5AF0 0%, #7C5CFA 35%, #C45CF7 70%, #F0B45C 100%);
}

/* ====================================================================
 * BASE — html, body, links, page wrap
 * ==================================================================== */

* { box-sizing: border-box; }

html, body {
  margin: 0;
  padding: 0;
  background: var(--bg);
  color: var(--ink);
  font: 16px/1.55 ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
  -webkit-font-smoothing: antialiased;
}

a { color: var(--accent-ink); text-decoration: none; }
a:hover { text-decoration: underline; }

.wrap {
  max-width: var(--max);
  margin: 0 auto;
  padding: 0 24px 80px;
  position: relative;
}

/* Iridescent left-edge stripe — applied at .wrap so every page gets it. */
.wrap::before {
  content: "";
  position: fixed;
  top: 0; bottom: 0; left: 0;
  width: 4px;
  background: var(--stripe);
  opacity: 0.85;
  pointer-events: none;
}

/* ====================================================================
 * SITE NAV
 * ==================================================================== */

.site-nav {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  padding: 20px 0 16px;
  border-bottom: 1px solid var(--rule);
  margin-bottom: 32px;
}

.site-nav-brand {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  font-weight: 600;
  letter-spacing: 0.01em;
  color: var(--ink);
}
.site-nav-brand:hover { text-decoration: none; }
.brand-mark { color: var(--accent); font-size: 14px; }
.brand-word { font-size: 14px; text-transform: uppercase; letter-spacing: 0.08em; }

.site-nav-list {
  display: flex;
  gap: 4px;
  list-style: none;
  margin: 0;
  padding: 0;
  flex-wrap: wrap;
}
.site-nav-list a {
  display: inline-block;
  padding: 6px 12px;
  border-radius: var(--radius-sm);
  font-size: 14px;
  color: var(--ink-2);
}
.site-nav-list a:hover { background: var(--bg-soft); text-decoration: none; }
.site-nav-list a.is-current {
  background: var(--accent-soft);
  color: var(--accent-ink);
  font-weight: 600;
}

/* ====================================================================
 * HERO — page title block. .hero h1 .accent gets the brand color.
 * ==================================================================== */

.hero { padding: 24px 0 32px; }
.hero h1 {
  margin: 0 0 16px;
  font-size: 44px;
  line-height: 1.1;
  letter-spacing: -0.015em;
  font-weight: 700;
}
.hero h1 .accent { color: var(--accent); }
.hero-lead {
  margin: 0;
  font-size: 19px;
  line-height: 1.5;
  color: var(--ink-2);
  max-width: 70ch;
}

.page-eyebrow {
  font-size: 12px;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  color: var(--accent);
  font-weight: 700;
  margin-bottom: 12px;
}
.audience-pill {
  display: inline-block;
  margin: 0 0 16px;
  padding: 4px 12px;
  background: var(--bg-soft);
  color: var(--ink-3);
  border-radius: 999px;
  font-size: 12px;
  letter-spacing: 0.04em;
}

/* ====================================================================
 * SECTIONS — top-level content blocks separated by horizontal rules.
 * ==================================================================== */

.section {
  padding: 28px 0;
  border-top: 1px solid var(--rule);
}
.section:first-of-type { border-top: 0; }
.section h2 {
  margin: 0 0 8px;
  font-size: 22px;
  letter-spacing: -0.005em;
  font-weight: 700;
}
.section-eyebrow {
  font-size: 12px !important;
  text-transform: uppercase;
  letter-spacing: 0.12em;
  color: var(--ink-3);
  font-weight: 600 !important;
  margin: 0 0 16px !important;
}
.section-lead {
  margin: 0 0 24px;
  color: var(--ink-2);
  max-width: 70ch;
}

.prose p {
  margin: 0 0 14px;
  max-width: 72ch;
  color: var(--ink-2);
}
.prose p:last-child { margin-bottom: 0; }

.muted { color: var(--ink-3); }

/* ====================================================================
 * TABLES — single .table class. Wrap in .table-wrap for horizontal
 * overflow on narrow viewports.
 * ==================================================================== */

.table-wrap {
  overflow-x: auto;
  border: 1px solid var(--rule);
  border-radius: var(--radius);
}
.table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}
.table th {
  text-align: left;
  background: var(--bg-soft);
  font-weight: 600;
  padding: 10px 14px;
  border-bottom: 1px solid var(--rule);
  font-size: 12px;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--ink-3);
}
.table td {
  padding: 12px 14px;
  border-bottom: 1px solid var(--rule);
  vertical-align: top;
}
.table tr:last-child td { border-bottom: 0; }

/* ====================================================================
 * CALLOUTS — inline highlighted blocks. Default uses --accent; add
 * .callout-warn for amber, .callout-bad for rose.
 * ==================================================================== */

.callout {
  border-left: 3px solid var(--accent);
  background: var(--accent-soft);
  padding: 16px 20px;
  border-radius: var(--radius);
  margin: 20px 0 0;
}
.callout-eyebrow {
  font-size: 11px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: var(--accent-ink);
  font-weight: 700;
  margin-bottom: 6px;
}
.callout p { margin: 0 0 8px; color: var(--ink); }
.callout p:last-child { margin-bottom: 0; }
.callout-warn { background: var(--amber-soft); border-color: var(--amber); }
.callout-warn .callout-eyebrow { color: var(--amber); }
.callout-bad  { background: var(--rose-soft);  border-color: var(--rose);  }
.callout-bad  .callout-eyebrow { color: var(--rose); }

/* ====================================================================
 * STATUS PILLS — small semantic badges. Class = pill pill-<state>.
 * Add new states by appending here; the theme colors do the work.
 * ==================================================================== */

.pill {
  display: inline-block;
  padding: 2px 10px;
  border-radius: 999px;
  font-size: 12px;
  font-weight: 600;
  letter-spacing: 0.02em;
  white-space: nowrap;
}
.pill-good    { background: var(--mint-soft);   color: var(--mint); }
.pill-info    { background: var(--accent-soft); color: var(--accent-ink); }
.pill-warn    { background: var(--amber-soft);  color: var(--amber); }
.pill-bad     { background: var(--rose-soft);   color: var(--rose); }
.pill-neutral { background: var(--bg-soft);     color: var(--ink-3); }

/* ====================================================================
 * COUNTS STRIP — at-a-glance metric cards. Use one .count per metric,
 * with a semantic modifier class (.count-good / .count-warn / etc.) to
 * color the number.
 * ==================================================================== */

.counts-strip {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(140px, 1fr));
  gap: 12px;
}
.count {
  background: var(--bg-soft);
  border-radius: var(--radius);
  padding: 18px 20px;
  text-align: center;
}
.count-num {
  font-size: 32px;
  font-weight: 700;
  line-height: 1;
  color: var(--ink);
  margin-bottom: 6px;
  font-variant-numeric: tabular-nums;
}
.count-label {
  font-size: 12px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--ink-3);
}
.count-good .count-num    { color: var(--mint); }
.count-info .count-num    { color: var(--accent-ink); }
.count-warn .count-num    { color: var(--amber); }
.count-bad  .count-num    { color: var(--rose); }

/* ====================================================================
 * SECTION JUMP NAV — pill-style anchor list shown at the top of long
 * pages so readers can skim the table of contents.
 * ==================================================================== */

.section-jump {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin: 0 0 16px;
  padding: 12px 0;
  border-bottom: 1px solid var(--rule);
}
.section-jump a {
  display: inline-block;
  padding: 4px 12px;
  background: var(--bg-soft);
  color: var(--ink-2);
  border-radius: 999px;
  font-size: 13px;
}
.section-jump a:hover { background: var(--accent-soft); color: var(--accent-ink); text-decoration: none; }

/* ====================================================================
 * SEE-ALSO — per-page footer-of-page link list. Renders in a grid so
 * 3-4 follow-ups read as a row, not a column.
 * ==================================================================== */

.see-also {
  margin-top: 48px;
  padding: 20px 0 0;
  border-top: 1px solid var(--rule);
}
.see-also ul {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(260px, 1fr));
  gap: 8px 24px;
}
.see-also a {
  display: inline-block;
  padding: 6px 0;
  font-size: 14px;
  color: var(--ink-2);
}
.see-also a:hover { color: var(--accent-ink); }

/* ====================================================================
 * SITE FOOTER
 * ==================================================================== */

.site-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24px 0 0;
  margin-top: 32px;
  border-top: 1px solid var(--rule);
  font-size: 12px;
  color: var(--ink-3);
  letter-spacing: 0.04em;
}
.footer-brand { text-transform: lowercase; font-weight: 600; }

/* ====================================================================
 * PRINT — strip nav/footer chrome, keep content readable.
 * ==================================================================== */

@media print {
  .site-nav, .see-also, .site-footer, .wrap::before { display: none !important; }
  .wrap { max-width: none; padding: 0; }
  .section { break-inside: avoid; }
}

/* ====================================================================
 * Project-specific components — add yours below this line.
 * ==================================================================== */
`
