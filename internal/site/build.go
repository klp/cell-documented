package site

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// BuildConfig drives Build(). OutDir is the directory pages and assets
// land in (e.g. "site/" — gitignored, deployed by GitHub Pages).
type BuildConfig struct {
	OutDir  string
	Verbose bool
}

// Build regenerates every page in the site to OutDir. To add a new page:
//   1. Add a Page constant + nav/file entry in chrome.go.
//   2. Write a render_<slug>.go with a Render<Name>(w io.Writer) error function.
//   3. Append it to the pages slice below.
func Build(cfg BuildConfig, logw io.Writer) error {
	if logw == nil {
		logw = io.Discard
	}
	logf := func(f string, a ...any) {
		if cfg.Verbose {
			fmt.Fprintf(logw, f+"\n", a...)
		}
	}

	if err := os.MkdirAll(cfg.OutDir, 0o755); err != nil {
		return fmt.Errorf("site: mkdir %s: %w", cfg.OutDir, err)
	}

	// Stylesheet — one file, every page links to it.
	if err := writeFile(filepath.Join(cfg.OutDir, "styles.css"), []byte(CSS)); err != nil {
		return fmt.Errorf("site: write css: %w", err)
	}
	logf("wrote %s", filepath.Join(cfg.OutDir, "styles.css"))

	// Page registry. Each entry is (output filename, render function).
	// Order doesn't matter for output but reads top-down for clarity.
	pages := []struct {
		file   string
		render func(io.Writer) error
	}{
		{"index.html", func(w io.Writer) error { return RenderIndex(w) }},
		// Add more pages here.
	}

	for _, p := range pages {
		path := filepath.Join(cfg.OutDir, p.file)
		if err := renderToFile(path, p.render); err != nil {
			return fmt.Errorf("site: render %s: %w", p.file, err)
		}
		logf("wrote %s", path)
	}

	return nil
}

func writeFile(path string, b []byte) error {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(path, b, 0o644)
}

func renderToFile(path string, render func(io.Writer) error) error {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return render(f)
}
