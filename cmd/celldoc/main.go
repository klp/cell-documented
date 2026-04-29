// Command celldoc renders the cell-documented site into a directory.
//
// Usage:
//
//	celldoc build [--out-dir DIR] [--verbose]
//
// With no flags, output lands in ./site/. The site/ directory is
// gitignored by default — GitHub Actions rebuilds and deploys on push.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/klp/cell-documented/internal/site"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "build":
		if err := runBuild(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "celldoc: error:", err)
			os.Exit(1)
		}
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "celldoc: unknown subcommand %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func runBuild(args []string) error {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	outDir := fs.String("out-dir", "site", "directory to write the rendered site into")
	verbose := fs.Bool("verbose", false, "log each file as it's written")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return site.Build(site.BuildConfig{
		OutDir:  *outDir,
		Verbose: *verbose,
	}, os.Stderr)
}

func usage() {
	fmt.Fprint(os.Stderr, `celldoc — static handbook builder

Subcommands:
  build      Render the site to a directory (default: ./site/)

Flags for build:
  --out-dir  Output directory (default "site")
  --verbose  Log each file as it's written
`)
}
