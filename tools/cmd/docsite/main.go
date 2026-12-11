// Command docsite keeps a source repository to the holos.run docsite
// contract, docs/contract.md at the root of holos.run.
//
// Usage:
//
//	docsite check [-repo dir] [-github owner/name] [-ref ref] <docs dir>...
//	docsite crd -out dir [-index] <manifest or directory>...
//
// check finds the pages a source publishes, as the site generator does,
// and prints each problem as path:line: message. It writes nothing and
// needs no network. It exits 1 when it finds a problem.
//
// crd writes a reference page for each served version of each
// CustomResourceDefinition in the manifests, at <version>/<plural>.md, for a
// source to run in its go generate. -index also writes _index.md, which
// lists the versions, and <version>/_index.md, which lists the kinds of one
// version. A directory stands for
// the .yaml and .yml files in it. The out directory belongs to the tool: crd
// removes each .md file below it that it did not write in this run, so a
// deleted CRD or version loses its page.
//
// A source adds the command to its go.mod with:
//
//	go get -tool github.com/holos-run/holos.run/tools/cmd/docsite@tools/v0.1.0
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/holos-run/holos.run/tools/docsite"
)

const usage = `usage:
  docsite check [-repo dir] [-github owner/name] [-ref ref] <docs dir>...
  docsite crd -out dir [-index] <manifest or directory>...

crd writes a page for each served version of each CRD at
<version>/<plural>.md. The crd out directory belongs to the tool: crd removes
each .md file below it that it did not write in this run.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run runs the command with args and returns the exit code: 0 on success,
// 1 on a problem or an error, 2 on a usage error.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "check":
		return check(args[1:], stdout, stderr)
	case "crd":
		return crd(args[1:], stdout, stderr)
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	}
	fmt.Fprintf(stderr, "docsite: unknown command %q\n%s", args[0], usage)
	return 2
}

func check(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("docsite check", flag.ContinueOnError)
	fs.SetOutput(stderr)
	repo := fs.String("repo", ".", "repository root")
	github := fs.String("github", "", "GitHub repository as owner/name, for links to files the site does not publish (default: from the origin remote)")
	ref := fs.String("ref", "main", "tag or branch the GitHub links name")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() == 0 {
		fmt.Fprint(stderr, "docsite check: name at least one docs directory\n", usage)
		return 2
	}
	gh := *github
	if gh == "" {
		gh = originRepo(*repo)
	}
	src := docsite.Source{Root: *repo, GitHub: gh, Ref: *ref}
	src.Dirs = checkDirs(fs.Args())
	res, err := docsite.Build(src)
	if err != nil {
		fmt.Fprintf(stderr, "docsite check: %v\n", err)
		return 1
	}
	for _, p := range res.Problems {
		fmt.Fprintln(stderr, p)
	}
	if n := len(res.Problems); n > 0 {
		fmt.Fprintf(stderr, "docsite check: %d problem(s)\n", n)
		return 1
	}
	pages := res.Pages()
	fmt.Fprintf(stdout, "docsite check: %d pages and %d other files publish from %s\n",
		pages, len(res.Files)-pages, strings.Join(fs.Args(), ", "))
	return 0
}

// checkDirs gives each docs directory a site path made from its own path,
// which check uses for the links it rewrites but never prints.
func checkDirs(args []string) []docsite.Dir {
	var dirs []docsite.Dir
	for _, d := range args {
		d = filepath.ToSlash(filepath.Clean(d))
		site := "/"
		if d != "." {
			site = "/" + strings.Trim(d, "/") + "/"
		}
		dirs = append(dirs, docsite.Dir{Path: d, SitePath: site})
	}
	return dirs
}

var remoteRE = regexp.MustCompile(`github\.com[:/]([^/]+/[^/]+?)(?:\.git)?/?$`)

// originRepo returns the owner/name of the origin remote of the repository
// in dir, or "OWNER/REPO" when there is none. check needs it only to write
// links it never prints.
func originRepo(dir string) string {
	out, err := exec.Command("git", "-C", dir, "remote", "get-url", "origin").Output()
	if err == nil {
		if m := remoteRE.FindStringSubmatch(strings.TrimSpace(string(out))); m != nil {
			return m[1]
		}
	}
	return "OWNER/REPO"
}

func crd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("docsite crd", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", "", "directory to write the pages to; crd removes the other .md files in it (required)")
	index := fs.Bool("index", false, "also write an _index.md that lists the versions, and a <version>/_index.md that lists its kinds")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *out == "" {
		fmt.Fprint(stderr, "docsite crd: -out is required\n", usage)
		return 2
	}
	if fs.NArg() == 0 {
		fmt.Fprint(stderr, "docsite crd: name at least one manifest\n", usage)
		return 2
	}
	if err := writeCRDs(*out, *index, fs.Args()); err != nil {
		fmt.Fprintf(stderr, "docsite crd: %v\n", err)
		return 1
	}
	return 0
}

// manifestFiles expands each directory in args to the .yaml and .yml files
// in it, sorted. go generate runs no shell, so it cannot expand a glob.
func manifestFiles(args []string) ([]string, error) {
	var files []string
	for _, a := range args {
		fi, err := os.Stat(a)
		if err != nil {
			return nil, err
		}
		if !fi.IsDir() {
			files = append(files, a)
			continue
		}
		ents, err := os.ReadDir(a)
		if err != nil {
			return nil, err
		}
		for _, e := range ents {
			if ext := filepath.Ext(e.Name()); !e.IsDir() && (ext == ".yaml" || ext == ".yml") {
				files = append(files, filepath.Join(a, e.Name()))
			}
		}
	}
	return files, nil
}

func writeCRDs(out string, index bool, args []string) error {
	manifests, err := manifestFiles(args)
	if err != nil {
		return err
	}
	var all []docsite.CRDPage
	from := map[string]string{}
	for _, m := range manifests {
		f, err := os.Open(m)
		if err != nil {
			return err
		}
		pages, err := docsite.CRDPages(f)
		f.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", m, err)
		}
		for _, p := range pages {
			if prev, ok := from[p.Name]; ok {
				return fmt.Errorf("%s: %s is also made from %s", m, p.Name, prev)
			}
			from[p.Name] = m
		}
		all = append(all, pages...)
	}
	if len(all) == 0 {
		return errors.New("no CustomResourceDefinition in the manifests")
	}
	files := map[string][]byte{}
	for _, p := range all {
		files[p.Name] = p.Content
	}
	if index {
		maps.Copy(files, docsite.CRDIndexes(all))
	}
	for name, content := range files {
		f := filepath.Join(out, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(f, content, 0o644); err != nil {
			return err
		}
	}
	return prune(out, files)
}

// prune removes each .md file below out that is not in keep, such as the
// page of a CRD or a version that is gone, and then each directory it
// leaves empty. The out directory belongs to the tool.
func prune(out string, keep map[string][]byte) error {
	var dirs []string
	err := filepath.WalkDir(out, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(out, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != out {
				dirs = append(dirs, p)
			}
			return nil
		}
		if d.Type().IsRegular() && filepath.Ext(p) == ".md" && keep[filepath.ToSlash(rel)] == nil {
			return os.Remove(p)
		}
		return nil
	})
	if err != nil {
		return err
	}
	// The deepest directories come last in walk order.
	for _, d := range slices.Backward(dirs) {
		if ents, err := os.ReadDir(d); err == nil && len(ents) == 0 {
			if err := os.Remove(d); err != nil {
				return err
			}
		}
	}
	return nil
}
