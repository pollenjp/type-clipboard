// Command make-usage-svgs generates or checks docs/images/usage-*.svg.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/pollenjp/type-clipboard/internal/usagesvg"
)

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("make-usage-svgs", flag.ContinueOnError)
	fs.SetOutput(stderr)
	outDir := fs.String("out", filepath.Join("docs", "images"), "output directory for usage-*.svg")
	check := fs.Bool("check", false, "verify existing SVG files match generated output without writing")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "unexpected positional arguments: %v\n", fs.Args())
		return 2
	}

	results, err := usagesvg.Generate(*outDir, *check)
	if err != nil {
		fmt.Fprintf(stderr, "%v\n", err)
		return 1
	}

	for _, r := range results {
		fmt.Fprintf(stdout, "%s: %d bytes\n", filepath.ToSlash(r.Path), r.Size)
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
