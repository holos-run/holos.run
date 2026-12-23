// Package docsite finds the pages a source repository publishes on
// holos.run, and transforms them for the site.
//
// docs/contract.md at the root of holos.run is the contract this package
// implements. In short: a page publishes when its front matter says
// docsite: true, or when the section page of its directory, or of a
// directory above it, says so. A marked directory publishes its whole page
// bundle. Build reads a source, applies the contract, and returns the files
// to write and the problems it found.
//
// The docsite check command and the site generator both call Build, so the
// check and the site cannot disagree. The check writes nothing.
package docsite

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

// Source is a source repository at one ref.
type Source struct {
	// Root is the repository root on disk, such as a clone at a tag.
	Root string
	// GitHub is the repository on GitHub, as owner/name.
	GitHub string
	// Ref is the tag or branch the GitHub links name.
	Ref string
	// Dirs are the docs directories of the source.
	Dirs []Dir
}

// Dir is one docs directory of a source.
type Dir struct {
	// Path is the directory, a slash separated path from the repository
	// root, such as "docs" or "doc/hugo".
	Path string
	// SitePath is the URL path where the directory lands on the site, such
	// as "/docs/distro/". It starts and ends with a slash.
	SitePath string
}

// File is one file to write to the site.
type File struct {
	// Dir is the docs directory the file comes from, as in Dir.Path.
	Dir string
	// Path is where the file goes, a slash separated path relative to the
	// docs directory. A README.md that is a section page goes to _index.md.
	Path string
	// Source is the file in the repository, a slash separated path from the
	// repository root.
	Source string
	// URL is the URL path of the page or file on the site.
	URL string
	// Page reports whether the file is a page. A page has front matter.
	Page bool
	// Capability reports whether the page is a page of the foundation, of
	// type capabilities, which the site publishes at /foundation/<name>/.
	// The type and this package keep the name the pages had before.
	Capability bool
	// FrontMatter is the front matter of a page after the transform. It is
	// nil for a file that is not a page.
	FrontMatter map[string]any
	// Content is the file to write. For a page it is the front matter and
	// the body after the transform.
	Content []byte
}

// Problem is one way a source breaks the contract.
type Problem struct {
	// Path is the file, a slash separated path from the repository root.
	Path string
	// Line is the line in the file, from 1, or 0 when no line applies.
	Line    int
	Message string
}

func (p Problem) String() string {
	if p.Line > 0 {
		return fmt.Sprintf("%s:%d: %s", p.Path, p.Line, p.Message)
	}
	return fmt.Sprintf("%s: %s", p.Path, p.Message)
}

// Result is what Build found.
type Result struct {
	// Files are the files to write, sorted by Dir, then Path.
	Files []File
	// Problems are sorted by Path, then Line. The site must not publish a
	// source with a problem.
	Problems []Problem
}

// Pages returns the number of pages in r.Files.
func (r *Result) Pages() int {
	n := 0
	for _, f := range r.Files {
		if f.Page {
			n++
		}
	}
	return n
}

// Build finds the files src publishes and transforms them. It returns an
// error only when it cannot read the source. A source that breaks the
// contract gives problems in the result.
func Build(src Source) (*Result, error) {
	if src.GitHub == "" {
		return nil, errors.New("docsite: Source.GitHub is empty")
	}
	if src.Ref == "" {
		return nil, errors.New("docsite: Source.Ref is empty")
	}
	b := &builder{
		src:      src,
		pages:    map[string]*entry{},
		sections: map[string]*entry{},
		files:    map[string]*entry{},
		urls:     map[string]string{},
	}
	b.checkRootFiles()
	for _, d := range src.Dirs {
		if err := b.collectDir(d); err != nil {
			return nil, err
		}
	}
	res := &Result{}
	for _, e := range b.entries {
		f, ok := b.transform(e)
		if ok {
			res.Files = append(res.Files, f)
		}
	}
	slices.SortFunc(res.Files, func(a, b File) int {
		if c := strings.Compare(a.Dir, b.Dir); c != 0 {
			return c
		}
		return strings.Compare(a.Path, b.Path)
	})
	res.Problems = b.problems
	slices.SortStableFunc(res.Problems, func(a, b Problem) int {
		if c := strings.Compare(a.Path, b.Path); c != 0 {
			return c
		}
		return a.Line - b.Line
	})
	return res, nil
}

// entry is one file of a docs directory that publishes.
type entry struct {
	dir     Dir
	rel     string // path relative to the docs directory
	repo    string // path from the repository root
	dest    string // File.Path
	url     string
	page    *page // nil for a file that is not a page
	section bool  // the section page of its directory
}

type builder struct {
	src      Source
	entries  []*entry
	pages    map[string]*entry // published pages by repository path
	sections map[string]*entry // published section pages by directory path
	files    map[string]*entry // published other files by repository path
	urls     map[string]string // URL to the repository path that claims it
	problems []Problem
}

func (b *builder) problem(p string, line int, format string, args ...any) {
	b.problems = append(b.problems, Problem{Path: p, Line: line, Message: fmt.Sprintf(format, args...)})
}

// rootFiles never publish, and a mark on one is an error.
var rootFiles = []string{"README.md", "AGENTS.md"}

func (b *builder) checkRootFiles() {
	for _, name := range rootFiles {
		fi, err := os.Lstat(filepath.Join(b.src.Root, name))
		if err != nil || !fi.Mode().IsRegular() {
			continue
		}
		pg, err := readPage(filepath.Join(b.src.Root, name))
		if err != nil {
			continue // it never publishes, so its front matter is not ours to check
		}
		if v, ok := pg.mark(); ok && v {
			b.problem(name, pg.keyLine("docsite"), "the root %s never publishes; remove docsite: true", name)
		}
	}
}

func (b *builder) collectDir(d Dir) error {
	clean := path.Clean(d.Path)
	if clean == ".." || strings.HasPrefix(clean, "../") || path.IsAbs(clean) {
		return fmt.Errorf("docs directory %q is outside the repository", d.Path)
	}
	full := filepath.Join(b.src.Root, filepath.FromSlash(clean))
	fi, err := os.Lstat(full)
	if err != nil {
		return fmt.Errorf("docs directory: %w", err)
	}
	if !fi.IsDir() {
		return fmt.Errorf("docs directory %s is not a directory", clean)
	}
	d.Path = clean
	if !strings.HasPrefix(d.SitePath, "/") {
		d.SitePath = "/" + d.SitePath
	}
	if !strings.HasSuffix(d.SitePath, "/") {
		d.SitePath += "/"
	}
	return b.walk(d, "", false, "")
}

// walk collects the files of the directory rel, relative to the docs
// directory d. marked is the mark the directory inherits from above. leaf
// is the directory of the leaf bundle the directory is in, or "".
func (b *builder) walk(d Dir, rel string, marked bool, leaf string) error {
	dirRepo := path.Join(d.Path, rel)
	full := filepath.Join(b.src.Root, filepath.FromSlash(dirRepo))
	ents, err := os.ReadDir(full)
	if err != nil {
		return err
	}
	names := map[string]fs.DirEntry{}
	for _, e := range ents {
		names[e.Name()] = e
	}
	regular := func(name string) bool {
		e, ok := names[name]
		return ok && e.Type().IsRegular()
	}
	if dirRepo == "." {
		// The root README.md and AGENTS.md never publish, even when the
		// docs directory is the repository root.
		for _, name := range rootFiles {
			delete(names, name)
		}
	}

	// The section page sets the mark of the directory and of every
	// directory below it.
	sectionName := ""
	switch {
	case regular("_index.md"):
		sectionName = "_index.md"
	case regular("README.md"):
		sectionName = "README.md"
	}
	// A directory with an index.md is a leaf bundle. Hugo publishes the
	// index.md alone as a page; the other pages in it are resources.
	if leaf == "" && regular("index.md") {
		leaf = dirRepo
	}
	var section *page
	if sectionName != "" {
		p := path.Join(dirRepo, sectionName)
		pg, err := readPage(filepath.Join(full, sectionName))
		if err != nil {
			b.problem(p, 1, "%v", err)
		} else {
			section = pg
			if v, ok := b.pageMark(p, pg); ok {
				marked = v
			}
		}
	}

	for _, e := range ents {
		name := e.Name()
		relName := path.Join(rel, name)
		repoName := path.Join(dirRepo, name)
		if _, ok := names[name]; !ok {
			continue
		}
		switch {
		case strings.HasPrefix(name, "."):
			continue
		case e.Type()&fs.ModeSymlink != 0:
			continue // symlinks never publish
		case e.IsDir():
			if name == "examples" {
				continue
			}
			if err := b.walk(d, relName, marked, leaf); err != nil {
				return err
			}
			continue
		case !e.Type().IsRegular():
			continue
		case strings.HasSuffix(name, "_test.go"):
			continue
		case name == "README.md" && sectionName == "_index.md":
			continue // a repository file beside the section page
		}

		if name == sectionName {
			if section != nil && marked {
				b.addPage(&entry{dir: d, rel: relName, repo: repoName, dest: path.Join(rel, "_index.md"), page: section, section: true}, leaf)
			}
			continue
		}
		ext := path.Ext(name)
		if ext == ".md" || ext == ".html" {
			pg, err := readPage(filepath.Join(full, name))
			if err != nil {
				b.problem(repoName, 1, "%v", err)
				continue
			}
			if ext == ".md" || pg.hasFrontMatter {
				pub := marked
				if v, ok := b.pageMark(repoName, pg); ok {
					pub = v
				}
				if pub {
					b.addPage(&entry{dir: d, rel: relName, repo: repoName, dest: relName, page: pg}, leaf)
				}
				continue
			}
		}
		if marked {
			b.add(&entry{dir: d, rel: relName, repo: repoName, dest: relName})
		}
	}
	return nil
}

// pageMark reads the docsite field of a page, and reports a value that is
// not a bool.
func (b *builder) pageMark(p string, pg *page) (value, ok bool) {
	if _, set := pg.fm["docsite"]; !set {
		return false, false
	}
	v, ok := pg.mark()
	if !ok {
		b.problem(p, pg.keyLine("docsite"), "docsite must be true or false, not %v", pg.fm["docsite"])
	}
	return v, ok
}

// addPage adds a page, unless it is in a leaf bundle and is not the
// bundle's index.md.
func (b *builder) addPage(e *entry, leaf string) {
	if leaf != "" && e.repo != path.Join(leaf, "index.md") {
		b.problem(e.repo, 0, "is in the leaf bundle %s, which has an index.md, so Hugo does not publish it as a page; move it out, or rename index.md to _index.md", leaf)
		return
	}
	b.add(e)
}

func (b *builder) add(e *entry) {
	e.url = b.siteURL(e)
	if prev, ok := b.urls[e.url]; ok {
		b.problem(e.repo, 0, "publishes at %s, as %s does", e.url, prev)
		return
	}
	b.urls[e.url] = e.repo
	b.entries = append(b.entries, e)
	switch {
	case e.section:
		b.sections[path.Dir(e.repo)] = e
		b.pages[e.repo] = e
	case e.page != nil:
		b.pages[e.repo] = e
		if path.Base(e.repo) == "index.md" {
			b.sections[path.Dir(e.repo)] = e // a link to the leaf bundle
		}
	default:
		b.files[e.repo] = e
	}
}

// siteURL is the URL path Hugo gives the entry. Hugo writes page paths in
// lower case, with spaces as hyphens.
func (b *builder) siteURL(e *entry) string {
	if e.page == nil {
		return e.dir.SitePath + e.rel
	}
	if e.page.isCapability() {
		name := strings.TrimSuffix(path.Base(e.rel), path.Ext(e.rel))
		if name == "_index" || name == "index" || name == "README" {
			name = path.Base(path.Dir(path.Join(e.dir.Path, e.rel)))
		}
		return "/foundation/" + urlize(name) + "/"
	}
	var p string
	base := path.Base(e.rel)
	switch {
	case e.section, base == "index.md", base == "index.html":
		p = path.Dir(e.rel)
	default:
		p = strings.TrimSuffix(e.rel, path.Ext(e.rel))
	}
	if p == "." {
		return e.dir.SitePath
	}
	return e.dir.SitePath + urlize(p) + "/"
}

// urlize mirrors how Hugo makes a URL path from a content path: lower
// case, each space a hyphen, and only letters, digits, marks, the
// characters ./\_#+~-@ and %XX escapes kept.
func urlize(p string) string {
	src := []rune(strings.ToLower(p))
	var b strings.Builder
	for i, r := range src {
		switch {
		case unicode.IsSpace(r):
			b.WriteRune('-')
		case strings.ContainsRune("./\\_#+~-@", r),
			unicode.IsLetter(r), unicode.IsDigit(r), unicode.IsMark(r),
			r == '%' && i+2 < len(src) && isHex(src[i+1]) && isHex(src[i+2]):
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isHex(r rune) bool {
	return '0' <= r && r <= '9' || 'a' <= r && r <= 'f' || 'A' <= r && r <= 'F'
}
