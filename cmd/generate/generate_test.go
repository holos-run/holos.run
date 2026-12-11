package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// isolateGit keeps the git of the person running the tests out of them,
// such as a global commit.gpgsign.
func isolateGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "Test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "Test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")
}

// fixture is a git repository that stands in for a source on GitHub.
type fixture struct {
	t   *testing.T
	dir string
}

// newFixture makes the repository owner/name below base, where the
// generator clones it from with -base file://<base>/.
func newFixture(t *testing.T, base, repo string) *fixture {
	t.Helper()
	f := &fixture{t: t, dir: filepath.Join(base, filepath.FromSlash(repo)+".git")}
	if err := os.MkdirAll(f.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	f.git("init", "--quiet", "--initial-branch=main")
	return f
}

func (f *fixture) git(args ...string) string {
	f.t.Helper()
	out, err := git(f.dir, args...)
	if err != nil {
		f.t.Fatal(err)
	}
	return out
}

// release replaces the files of the repository with files, commits them
// and tags the commit. It returns the commit.
func (f *fixture) release(tag string, files map[string]string) string {
	f.t.Helper()
	ents, err := os.ReadDir(f.dir)
	if err != nil {
		f.t.Fatal(err)
	}
	for _, e := range ents {
		if e.Name() != ".git" {
			if err := os.RemoveAll(filepath.Join(f.dir, e.Name())); err != nil {
				f.t.Fatal(err)
			}
		}
	}
	for name, content := range files {
		p := filepath.Join(f.dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			f.t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			f.t.Fatal(err)
		}
	}
	f.git("add", "--all")
	f.git("commit", "--quiet", "--allow-empty", "-m", "release "+tag)
	f.git("tag", "-a", tag, "-m", "Release "+tag)
	return f.git("rev-parse", "HEAD")
}

// writePins writes a pins file of srcs and returns its path.
func writePins(t *testing.T, srcs ...source) string {
	t.Helper()
	var b strings.Builder
	b.WriteString("package sources\n\nsources: {\n")
	for _, s := range srcs {
		fmt.Fprintf(&b, "\t%q: {\n\t\trepo: %q\n\t\ttag: %q\n\t\tcommit: %q\n\t\tdocs: [", s.Name, s.Repo, s.Tag, s.Commit)
		for _, d := range s.Docs {
			if d.Sub != "" {
				fmt.Fprintf(&b, "{path: %q, sub: %q}, ", d.Path, d.Sub)
			} else {
				fmt.Fprintf(&b, "{path: %q}, ", d.Path)
			}
		}
		b.WriteString("]\n\t}\n")
	}
	b.WriteString("}\n")
	p := filepath.Join(t.TempDir(), "sources.cue")
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// tree reads every file below dir, by slash path.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = string(raw)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func writeTree(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const capabilityPage = `---
title: Identity
type: capabilities
group: secure
outcome: People sign in once.
planned: false
components: []
projects: []
vendors: []
---

## What it does

Signs people in.

## How Holos delivers it

With Keycloak.

## Evidence

The audit log.
`

// v1 is the first release of the widgets fixture.
var v1 = map[string]string{
	"README.md":                     "# Widgets\n",
	"docs/_index.md":                "---\ndocsite: true\ntitle: Widgets\n---\n\nThe widgets docs.\n",
	"docs/guide.md":                 "# The guide\n\nRead the [setup](setup.md).\n",
	"docs/setup.md":                 "---\ntitle: Setup\ndescription: Set it up.\n---\n\nRun it.\n",
	"docs/diagram.svg":              "<svg/>\n",
	"docs/internal/_index.md":       "---\ndocsite: false\ntitle: Internal\n---\n\nNot for the site.\n",
	"docs/capabilities/identity.md": capabilityPage,
}

// others are the files another source wrote, which a run for widgets must
// leave alone.
var others = map[string]string{
	"docs/other/_index.md":    "---\ntitle: Other\nsource_repo: acme/other\n---\n",
	"capabilities/secrets.md": "---\ntitle: Secrets\nsource_repo: acme/other\n---\n",
	"capabilities/local.md":   "---\ntitle: Local\n---\n",
}

func widgets(commit, tag string) source {
	return source{Name: "widgets", Repo: "acme/widgets", Tag: tag, Commit: commit, Docs: []docs{{Path: "docs"}}}
}

func TestGenerate(t *testing.T) {
	isolateGit(t)
	base := t.TempDir()
	fx := newFixture(t, base, "acme/widgets")
	commit := fx.release("v1.0.0", v1)
	out := t.TempDir()
	writeTree(t, out, others)
	opts := options{pins: writePins(t, widgets(commit, "v1.0.0")), out: out, pages: t.TempDir(), source: "widgets", base: "file://" + base + "/"}
	var log bytes.Buffer
	if err := run(opts, &log); err != nil {
		t.Fatal(err)
	}
	if want := "generate: widgets acme/widgets v1.0.0: wrote 5 files\n"; log.String() != want {
		t.Errorf("log = %q, want %q", log.String(), want)
	}

	got := tree(t, out)
	want := map[string]string{
		"docs/widgets/_index.md":   "---\nsource_path: docs/_index.md\nsource_ref: v1.0.0\nsource_repo: acme/widgets\nsummary: The widgets docs.\ntitle: Widgets\n---\n\n\nThe widgets docs.\n",
		"docs/widgets/guide.md":    "---\nsource_path: docs/guide.md\nsource_ref: v1.0.0\nsource_repo: acme/widgets\nsummary: Read the setup.\ntitle: The guide\n---\n\nRead the [setup](/docs/widgets/setup/).\n",
		"docs/widgets/setup.md":    "---\ndescription: Set it up.\nsource_path: docs/setup.md\nsource_ref: v1.0.0\nsource_repo: acme/widgets\ntitle: Setup\n---\n\n\nRun it.\n",
		"docs/widgets/diagram.svg": "<svg/>\n",
	}
	maps.Copy(want, others)
	for name, content := range want {
		if got[name] != content {
			t.Errorf("%s =\n%s\nwant\n%s", name, got[name], content)
		}
	}
	capability := got["capabilities/identity.md"]
	for _, s := range []string{"source_repo: acme/widgets\n", "source_ref: v1.0.0\n", "source_path: docs/capabilities/identity.md\n", "type: capabilities\n", "\n## Evidence\n\nThe audit log.\n"} {
		if !strings.Contains(capability, s) {
			t.Errorf("capabilities/identity.md has no %q:\n%s", s, capability)
		}
	}
	wantNames := append(slices.Collect(maps.Keys(want)), "capabilities/identity.md")
	if names := slices.Sorted(maps.Keys(got)); !slices.Equal(names, slices.Sorted(slices.Values(wantNames))) {
		t.Errorf("files = %v, want %v", names, slices.Sorted(slices.Values(wantNames)))
	}

	// A second run writes the same bytes.
	if err := run(opts, &log); err != nil {
		t.Fatal(err)
	}
	if again := tree(t, out); !maps.Equal(again, got) {
		t.Error("a second run changed the output")
	}
}

func TestGenerateNewRelease(t *testing.T) {
	isolateGit(t)
	base := t.TempDir()
	fx := newFixture(t, base, "acme/widgets")
	c1 := fx.release("v1.0.0", v1)
	v2 := maps.Clone(v1)
	delete(v2, "docs/setup.md")
	delete(v2, "docs/capabilities/identity.md")
	v2["docs/guide.md"] = "# The guide\n\nVersion two.\n"
	c2 := fx.release("v1.1.0", v2)

	out := t.TempDir()
	writeTree(t, out, others)
	fileBase := "file://" + base + "/"
	if err := run(options{pins: writePins(t, widgets(c1, "v1.0.0")), out: out, pages: t.TempDir(), source: "widgets", base: fileBase}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if err := run(options{pins: writePins(t, widgets(c2, "v1.1.0")), out: out, pages: t.TempDir(), source: "widgets", base: fileBase}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	got := tree(t, out)
	for _, gone := range []string{"docs/widgets/setup.md", "capabilities/identity.md"} {
		if _, ok := got[gone]; ok {
			t.Errorf("%s is still there after the release dropped it", gone)
		}
	}
	if !strings.Contains(got["docs/widgets/guide.md"], "Version two.") {
		t.Errorf("guide.md is not the new release:\n%s", got["docs/widgets/guide.md"])
	}
	for name, content := range others {
		if got[name] != content {
			t.Errorf("%s changed", name)
		}
	}
}

func TestGeneratePrune(t *testing.T) {
	isolateGit(t)
	base := t.TempDir()
	fx := newFixture(t, base, "acme/widgets")
	commit := fx.release("v1.0.0", v1)
	out := t.TempDir()
	writeTree(t, out, others)
	// A run for every source removes what a source no longer pinned wrote,
	// and keeps a page that names no source.
	if err := run(options{pins: writePins(t, widgets(commit, "v1.0.0")), out: out, pages: t.TempDir(), base: "file://" + base + "/"}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	got := tree(t, out)
	for _, gone := range []string{"docs/other/_index.md", "capabilities/secrets.md"} {
		if _, ok := got[gone]; ok {
			t.Errorf("%s of a source no longer pinned is still there", gone)
		}
	}
	for _, kept := range []string{"capabilities/local.md", "capabilities/identity.md", "docs/widgets/_index.md"} {
		if _, ok := got[kept]; !ok {
			t.Errorf("%s is missing", kept)
		}
	}
}

func TestGenerateFails(t *testing.T) {
	isolateGit(t)
	base := t.TempDir()
	good := newFixture(t, base, "acme/widgets")
	goodCommit := good.release("v1.0.0", v1)
	bad := newFixture(t, base, "acme/broken")
	broken := maps.Clone(v1)
	broken["docs/guide.md"] = "# The guide\n\nRead the [missing page](missing.md).\n"
	broken["docs/capabilities/identity.md"] = strings.Replace(capabilityPage, "## Evidence", "## Proof", 1)
	badCommit := bad.release("v1.0.0", broken)
	moved := newFixture(t, base, "acme/moved")
	movedFiles := maps.Clone(v1)
	movedFiles["docs/setup.md"] = "---\ntitle: Setup\nurl: /pricing/\n---\n\nRun it.\n"
	movedCommit := moved.release("v1.0.0", movedFiles)
	other := "0123456789abcdef0123456789abcdef01234567"

	tests := []struct {
		name  string
		src   source
		out   map[string]string // more files in the content directory
		pages map[string]string // the company pages
		want  []string
	}{
		{
			name:  "capability is a company page",
			src:   widgets(goodCommit, "v1.0.0"),
			pages: map[string]string{"capabilities/identity.md": "---\ntitle: Identity\n---\n"},
			want:  []string{"capability identity is also", "a page of the site"},
		},
		{
			name: "capability of another source",
			src:  widgets(goodCommit, "v1.0.0"),
			out:  map[string]string{"capabilities/identity.md": "---\ntitle: Identity\nsource_repo: acme/other\n---\n"},
			want: []string{"capability identity is also", "acme/other publishes"},
		},
		{
			name: "capability no source wrote",
			src:  widgets(goodCommit, "v1.0.0"),
			out:  map[string]string{"capabilities/identity.md": "---\ntitle: Identity\n---\n"},
			want: []string{"capability identity is also", "no source wrote"},
		},
		{
			name: "page sets its URL",
			src:  source{Name: "moved", Repo: "acme/moved", Tag: "v1.0.0", Commit: movedCommit, Docs: []docs{{Path: "docs"}}},
			want: []string{"docs/setup.md:3: url is not allowed"},
		},
		{
			name: "commit mismatch",
			src:  widgets(other, "v1.0.0"),
			want: []string{goodCommit, other},
		},
		{
			name: "missing tag",
			src:  widgets(goodCommit, "v9.9.9"),
			want: []string{"v9.9.9"},
		},
		{
			name: "problems",
			src:  source{Name: "broken", Repo: "acme/broken", Tag: "v1.0.0", Commit: badCommit, Docs: []docs{{Path: "docs"}}},
			want: []string{"breaks the docsite contract", "docs/guide.md:3:", "missing.md", "docs/capabilities/identity.md", "Proof"},
		},
		{
			name: "missing docs directory",
			src:  source{Name: "widgets", Repo: "acme/widgets", Tag: "v1.0.0", Commit: goodCommit, Docs: []docs{{Path: "doc/hugo"}}},
			want: []string{"doc/hugo"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, pages := t.TempDir(), t.TempDir()
			writeTree(t, out, others)
			// What the source wrote before must survive a failed run.
			writeTree(t, out, map[string]string{"docs/" + tt.src.Name + "/old.md": "---\ntitle: Old\n---\n"})
			writeTree(t, out, tt.out)
			writeTree(t, pages, tt.pages)
			before := tree(t, out)
			err := run(options{pins: writePins(t, tt.src), out: out, pages: pages, base: "file://" + base + "/", source: tt.src.Name}, &bytes.Buffer{})
			if err == nil {
				t.Fatal("run succeeded, want an error")
			}
			for _, s := range tt.want {
				if !strings.Contains(err.Error(), s) {
					t.Errorf("error does not name %q:\n%v", s, err)
				}
			}
			if after := tree(t, out); !maps.Equal(after, before) {
				t.Error("a failed run changed the output")
			}
		})
	}
}

func TestLoadPins(t *testing.T) {
	const commit = "0123456789abcdef0123456789abcdef01234567"
	tests := []struct {
		name string
		pins string
		want []source
		err  string
	}{
		{
			name: "empty",
			pins: "package sources\n\nsources: {}\n",
		},
		{
			name: "two sources",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}]}
sources: holos: {repo: "holos-run/holos", tag: "v0.108.1", commit: "` + commit + `", docs: [{path: "doc/hugo"}, {path: "docs", sub: "dev"}]}
`,
			want: []source{
				{Name: "distro", Repo: "holos-run/distro", Tag: "v1.2.3", Commit: commit, Docs: []docs{{Path: "docs"}}},
				{Name: "holos", Repo: "holos-run/holos", Tag: "v0.108.1", Commit: commit, Docs: []docs{{Path: "doc/hugo"}, {Path: "docs", Sub: "dev"}}},
			},
		},
		{
			name: "prerelease",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3-rc.1", commit: "` + commit + `", docs: [{path: "docs"}]}
`,
			err: "tag",
		},
		{
			name: "short commit",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3", commit: "0123abc", docs: [{path: "docs"}]}
`,
			err: "commit",
		},
		{
			name: "no docs",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3", commit: "` + commit + `", docs: []}
`,
			err: "docs",
		},
		{
			name: "docs path leaves the repository",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "../docs"}]}
`,
			err: "path",
		},
		{
			name: "two docs directories at one path",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}, {path: "doc"}]}
`,
			err: "/docs/distro/",
		},
		{
			name: "two sources pin one repository",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}]}
sources: distro2: {repo: "holos-run/distro", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}]}
`,
			err: "both pin holos-run/distro",
		},
		{
			name: "name of a company page",
			pins: `package sources
sources: contract: {repo: "holos-run/contract", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}]}
`,
			err: "contract",
		},
		{
			name: "repo with dots",
			pins: `package sources
sources: distro: {repo: "holos-run/..", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}]}
`,
			err: "repo",
		},
		{
			name: "repo with a path",
			pins: `package sources
sources: distro: {repo: "holos-run/distro/../x", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}]}
`,
			err: "repo",
		},
		{
			name: "repo with dots inside",
			pins: `package sources
sources: distro: {repo: "holos-run/a..b", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}]}
`,
			err: "repo",
		},
		{
			name: "unknown field",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}], branch: "main"}
`,
			err: "branch",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "sources.cue")
			if err := os.WriteFile(p, []byte(tt.pins), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := loadPins(p)
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("err = %v, want one naming %q", err, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !slices.EqualFunc(got, tt.want, func(a, b source) bool {
				return a.Name == b.Name && a.Repo == b.Repo && a.Tag == b.Tag && a.Commit == b.Commit && slices.Equal(a.Docs, b.Docs)
			}) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

// The pins file of the repository loads.
func TestRepositoryPins(t *testing.T) {
	if _, err := loadPins("../../sources.cue"); err != nil {
		t.Fatal(err)
	}
}

func TestSafePath(t *testing.T) {
	tests := map[string]bool{
		"a.md":      true,
		"a/b/c.md":  true,
		"_index.md": true,
		"":          false,
		"/a.md":     false,
		"../a.md":   false,
		"a/../../b": false,
		"a/./b":     false,
		"a//b":      false,
		"a/b/":      false,
		`a\..\b`:    false,
		"..":        false,
		"a/..":      false,
	}
	for p, want := range tests {
		if got := safePath(p); got != want {
			t.Errorf("safePath(%q) = %v, want %v", p, got, want)
		}
	}
}

func TestSiteURL(t *testing.T) {
	tests := []struct {
		path string
		page bool
		want string
	}{
		{"_index.md", true, "/docs/holos/"},
		{"v1beta1/_index.md", true, "/docs/holos/v1beta1/"},
		{"v1beta1/x.md", true, "/docs/holos/v1beta1/x/"},
		{"bundle/index.md", true, "/docs/holos/bundle/"},
		{"Get Started.md", true, "/docs/holos/get-started/"},
		{"page.html", true, "/docs/holos/page/"},
		{"v1beta1/_x/command.sh", false, "/docs/holos/v1beta1/_x/command.sh"},
	}
	for _, tt := range tests {
		if got := siteURL("/docs/holos/", tt.path, tt.page); got != tt.want {
			t.Errorf("siteURL(%q) = %q, want %q", tt.path, got, tt.want)
		}
	}
}
