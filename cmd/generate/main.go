// Command generate writes the docs of each source repository the site
// publishes into site/content, from the release that sources.cue pins.
//
// For each source it clones the repository at the pinned tag, checks that
// the tag names the pinned commit, applies the docsite contract with
// package docsite, and writes the result: the pages under
// docs/<name>/ and the foundation pages, of type
// capabilities, under foundation/. It first
// removes what the source wrote before, so the output holds exactly what
// the release publishes. A problem in any source fails the run before it
// writes anything for that source.
//
// go generate ./... at the repository root runs it with the defaults.
//
// Usage:
//
//	go run ./cmd/generate [-pins sources.cue] [-out site/content] [-pages site/pages] [-source name] [-base https://github.com/]
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/holos-run/holos.run/internal/pins"
)

func main() {
	var opts options
	flag.StringVar(&opts.pins, "pins", "sources.cue", "the pins file")
	flag.StringVar(&opts.out, "out", "site/content", "the content directory of the site")
	flag.StringVar(&opts.pages, "pages", "site/pages", "the pages of the company, which a foundation page of a source must not collide with")
	flag.StringVar(&opts.source, "source", "", "generate this source alone, by name; all sources when empty")
	flag.StringVar(&opts.base, "base", "https://github.com/", "the URL a repository's owner/name is appended to, to clone it")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "generate: unexpected arguments: %v\n", flag.Args())
		os.Exit(2)
	}
	if err := run(opts, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "generate: %v\n", err)
		os.Exit(1)
	}
}

type options struct {
	pins   string
	out    string
	pages  string
	source string
	base   string
}

// run generates the sources opts names, and logs a line a source to w.
func run(opts options, w io.Writer) error {
	srcs, err := pins.Load(opts.pins)
	if err != nil {
		return err
	}
	if opts.source != "" {
		var one []pins.Source
		for _, s := range srcs {
			if s.Name == opts.source {
				one = append(one, s)
			}
		}
		if len(one) == 0 {
			return fmt.Errorf("%s pins no source named %q", opts.pins, opts.source)
		}
		srcs = one
	} else {
		if err := prune(opts.out, srcs); err != nil {
			return err
		}
	}
	for _, s := range srcs {
		n, err := generate(s, opts.base, opts.out, opts.pages)
		if err != nil {
			return fmt.Errorf("%s: %w", s.Name, err)
		}
		fmt.Fprintf(w, "generate: %s %s %s: wrote %d files\n", s.Name, s.Repo, s.Tag, n)
	}
	return nil
}
