package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/holos-run/holos.run/internal/pins"
	"github.com/holos-run/holos.run/tools/docsite"
)

// output is one file to write, at a slash separated path relative to the
// content directory.
type output struct {
	rel     string
	content []byte
}

// generate writes the files source s publishes into out, the content
// directory, and returns how many it wrote.
func generate(s pins.Source, base, out, pages string) (int, error) {
	tmp, err := os.MkdirTemp("", "generate-"+s.Name+"-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(tmp)
	root := filepath.Join(tmp, "repo")
	if err := clone(base+s.Repo+".git", s.Tag, s.Commit, root); err != nil {
		return 0, err
	}

	src := docsite.Source{Root: root, GitHub: s.Repo, Ref: s.Tag}
	for _, d := range s.Docs {
		src.Dirs = append(src.Dirs, docsite.Dir{Path: d.Path, SitePath: s.SitePath(d)})
	}
	res, err := docsite.Build(src)
	if err != nil {
		return 0, err
	}
	if len(res.Problems) > 0 {
		lines := make([]string, len(res.Problems))
		for i, p := range res.Problems {
			lines[i] = "\t" + p.String()
		}
		return 0, fmt.Errorf("%s %s breaks the docsite contract:\n%s", s.Repo, s.Tag, strings.Join(lines, "\n"))
	}
	outs, err := plan(s, res.Files, out, pages)
	if err != nil {
		return 0, err
	}

	// plan checked everything, so a failed run never gets here: nothing is
	// removed or written until the whole source checks out.
	if err := removeSource(out, s.Name, s.Repo); err != nil {
		return 0, err
	}
	for _, o := range outs {
		dest := filepath.Join(out, filepath.FromSlash(o.rel))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return 0, err
		}
		if err := os.WriteFile(dest, o.content, 0o644); err != nil {
			return 0, err
		}
	}
	return len(outs), nil
}

// plan places each file of s in the content directory out, and adds the
// source front matter to each page. It fails when a capability page of s
// would take the place of a page in pages, the company pages, or of a
// capability page in out that s did not write.
func plan(s pins.Source, files []docsite.File, out, pages string) ([]output, error) {
	subs := map[string]string{}
	for _, d := range s.Docs {
		subs[d.Path] = d.Sub
	}
	seen := map[string]string{}
	var outs []output
	for _, f := range files {
		if !safePath(f.Path) {
			return nil, fmt.Errorf("%s: unsafe path %q", f.Source, f.Path)
		}
		sub, ok := subs[f.Dir]
		if !ok {
			return nil, fmt.Errorf("%s: docs directory %q is not pinned", f.Source, f.Dir)
		}
		var rel string
		if f.Capability {
			name := strings.TrimSuffix(strings.TrimPrefix(f.URL, "/capabilities/"), "/")
			if !safePath(name) || strings.Contains(name, "/") {
				return nil, fmt.Errorf("%s: capability URL %s is not /capabilities/<name>/", f.Source, f.URL)
			}
			rel = "capabilities/" + name + path.Ext(f.Path)
			if err := capabilityFree(name, s.Repo, out, pages); err != nil {
				return nil, fmt.Errorf("%s: %w", f.Source, err)
			}
		} else {
			sitePath := s.SitePath(pins.Docs{Path: f.Dir, Sub: sub})
			if want := siteURL(sitePath, f.Path, f.Page); want != f.URL {
				return nil, fmt.Errorf("%s: written to %s, Hugo serves it at %s, but docsite says %s", f.Source, f.Path, want, f.URL)
			}
			rel = path.Join("docs", s.Name, sub, f.Path)
		}
		if prev, ok := seen[rel]; ok {
			return nil, fmt.Errorf("%s and %s both write %s", prev, f.Source, rel)
		}
		seen[rel] = f.Source
		content := f.Content
		if f.Page {
			var err error
			content, err = withSource(f, s)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", f.Source, err)
			}
		}
		outs = append(outs, output{rel: rel, content: content})
	}
	return outs, nil
}

// capabilityFree reports an error when the capability page name of repo
// would collide with a company page in pages, which Hugo's mounts would
// silently prefer, or with a page in out that another source, or no
// source, wrote.
func capabilityFree(name, repo, out, pages string) error {
	for _, ext := range []string{".md", ".html", ""} {
		p := filepath.Join(pages, "capabilities", name+ext)
		if _, err := os.Stat(p); err == nil {
			return fmt.Errorf("capability %s is also %s, a page of the site", name, p)
		}
		if ext == "" {
			continue
		}
		p = filepath.Join(out, "capabilities", name+ext)
		if _, err := os.Stat(p); err != nil {
			continue
		}
		owner, err := sourceRepo(p)
		if err != nil {
			return fmt.Errorf("capability %s is also %s, which no source wrote", name, p)
		}
		if owner != repo {
			return fmt.Errorf("capability %s is also %s, which %s publishes", name, p, owner)
		}
	}
	return nil
}

// safePath reports whether p is a clean relative slash path that stays
// below its directory.
func safePath(p string) bool {
	if p == "" || path.IsAbs(p) || path.Clean(p) != p || strings.Contains(p, `\`) {
		return false
	}
	for seg := range strings.SplitSeq(p, "/") {
		if seg == ".." || seg == "." {
			return false
		}
	}
	return true
}

// siteURL is the URL path Hugo gives the file p of a docs directory that
// lands at sitePath. Hugo writes page paths in lower case, with spaces as
// hyphens.
func siteURL(sitePath, p string, page bool) string {
	if !page {
		return sitePath + p
	}
	base := path.Base(p)
	switch base {
	case "_index.md", "index.md", "index.html":
		p = path.Dir(p)
	default:
		p = strings.TrimSuffix(p, path.Ext(p))
	}
	if p == "." {
		return sitePath
	}
	return sitePath + strings.ReplaceAll(strings.ToLower(p), " ", "-") + "/"
}

// withSource returns the page f with source_repo, source_ref and
// source_path added to its front matter.
func withSource(f docsite.File, s pins.Source) ([]byte, error) {
	_, rest, err := splitFrontMatter(f.Content)
	if err != nil {
		return nil, err
	}
	fm := make(map[string]any, len(f.FrontMatter)+3)
	for k, v := range f.FrontMatter {
		fm[k] = v
	}
	fm["source_repo"] = s.Repo
	fm["source_ref"] = s.Tag
	fm["source_path"] = f.Source
	var buf bytes.Buffer
	buf.WriteString("---\n")
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(fm); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	buf.WriteString("---\n")
	buf.Write(rest)
	return buf.Bytes(), nil
}

// splitFrontMatter splits a page into its YAML front matter and what
// follows the closing --- line.
func splitFrontMatter(content []byte) (fm, rest []byte, err error) {
	after, ok := bytes.CutPrefix(content, []byte("---\n"))
	if !ok {
		return nil, nil, errors.New("page has no front matter")
	}
	if bytes.HasPrefix(after, []byte("---\n")) {
		return nil, after[4:], nil
	}
	i := bytes.Index(after, []byte("\n---\n"))
	if i < 0 {
		return nil, nil, errors.New("page front matter does not end")
	}
	return after[:i+1], after[i+5:], nil
}

// sourceRepo reads source_repo from the front matter of the page at p.
// It returns an error when the page has none.
func sourceRepo(p string) (string, error) {
	raw, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	fm, _, err := splitFrontMatter(raw)
	if err != nil {
		return "", fmt.Errorf("%s: %w", p, err)
	}
	var m struct {
		SourceRepo string `yaml:"source_repo"`
	}
	if err := yaml.Unmarshal(fm, &m); err != nil {
		return "", fmt.Errorf("%s: front matter: %w", p, err)
	}
	if m.SourceRepo == "" {
		return "", fmt.Errorf("%s has no source_repo", p)
	}
	return m.SourceRepo, nil
}

// removeSource removes what the source name, of repository repo, wrote to
// out: its docs directory, and the capability pages whose source_repo is
// repo.
func removeSource(out, name, repo string) error {
	if err := os.RemoveAll(filepath.Join(out, "docs", name)); err != nil {
		return err
	}
	return removeCapabilities(out, func(owner string) bool { return owner == repo })
}

// prune removes what a source no longer pinned wrote to out.
func prune(out string, srcs []pins.Source) error {
	names := map[string]bool{}
	repos := map[string]bool{}
	for _, s := range srcs {
		names[s.Name] = true
		repos[s.Repo] = true
	}
	ents, err := os.ReadDir(filepath.Join(out, "docs"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	for _, e := range ents {
		if !names[e.Name()] {
			if err := os.RemoveAll(filepath.Join(out, "docs", e.Name())); err != nil {
				return err
			}
		}
	}
	return removeCapabilities(out, func(owner string) bool { return !repos[owner] })
}

// removeCapabilities removes each capability page in out whose
// source_repo matches. A page without one is not generated, and stays.
func removeCapabilities(out string, match func(owner string) bool) error {
	dir := filepath.Join(out, "capabilities")
	ents, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range ents {
		if !e.Type().IsRegular() {
			continue
		}
		p := filepath.Join(dir, e.Name())
		owner, err := sourceRepo(p)
		if err != nil || !match(owner) {
			continue
		}
		if err := os.Remove(p); err != nil {
			return err
		}
	}
	return nil
}
