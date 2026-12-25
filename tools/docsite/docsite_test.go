package docsite

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	testGitHub = "example/source"
	testRef    = "v1.2.3"
	ghBlob     = "https://github.com/example/source/blob/v1.2.3/"
	ghTree     = "https://github.com/example/source/tree/v1.2.3/"
	ghRaw      = "https://raw.githubusercontent.com/example/source/v1.2.3/"
)

// writeRepo makes a repository tree from a map of path to content.
func writeRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for p, c := range files {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// build runs Build over files with one docs directory, docs, at
// /docs/source/.
func build(t *testing.T, files map[string]string) *Result {
	t.Helper()
	return buildRoot(t, writeRepo(t, files))
}

func buildRoot(t *testing.T, root string) *Result {
	t.Helper()
	res, err := Build(Source{
		Root:   root,
		GitHub: testGitHub,
		Ref:    testRef,
		Dirs:   []Dir{{Path: "docs", SitePath: "/docs/source/"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

// sources lists the Source of each file of res.
func sources(res *Result) []string {
	var out []string
	for _, f := range res.Files {
		out = append(out, f.Source)
	}
	slices.Sort(out)
	return out
}

func file(t *testing.T, res *Result, source string) File {
	t.Helper()
	for _, f := range res.Files {
		if f.Source == source {
			return f
		}
	}
	t.Fatalf("%s is not published; published: %v; problems: %v", source, sources(res), res.Problems)
	return File{}
}

func problems(res *Result) []string {
	var out []string
	for _, p := range res.Problems {
		out = append(out, p.String())
	}
	return out
}

func TestPublish(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []string // sources published
	}{
		{
			name: "no mark publishes nothing",
			files: map[string]string{
				"docs/a.md":   "# A\n",
				"docs/b.png":  "png",
				"docs/c/d.md": "# D\n",
			},
		},
		{
			name: "mark cascades to pages, files and subdirectories",
			files: map[string]string{
				"docs/_index.md":   "---\ndocsite: true\ntitle: Docs\n---\n",
				"docs/a.md":        "# A\n",
				"docs/b.png":       "png",
				"docs/c/d.md":      "# D\n",
				"docs/c/e/f.md":    "# F\n",
				"docs/c/e/g.txt":   "text",
				"docs/off.md":      "---\ndocsite: false\n---\n# Off\n",
				"docs/.hidden.md":  "# Hidden\n",
				"docs/.git/config": "x",
			},
			want: []string{"docs/_index.md", "docs/a.md", "docs/b.png", "docs/c/d.md", "docs/c/e/f.md", "docs/c/e/g.txt"},
		},
		{
			name: "a lower _index.md turns its subtree off, and a page turns itself on",
			files: map[string]string{
				"docs/_index.md":          "---\ndocsite: true\ntitle: Docs\n---\n",
				"docs/sub/_index.md":      "---\ndocsite: false\n---\n# Sub\n",
				"docs/sub/a.md":           "# A\n",
				"docs/sub/a.png":          "png",
				"docs/sub/deep/b.md":      "# B\n",
				"docs/sub/on.md":          "---\ndocsite: true\n---\n# On\n",
				"docs/sub/deep/_index.md": "---\ndocsite: true\n---\n# Deep\n",
				"docs/sub/deep/c.md":      "# C\n",
			},
			want: []string{"docs/_index.md", "docs/sub/deep/_index.md", "docs/sub/deep/b.md", "docs/sub/deep/c.md", "docs/sub/on.md"},
		},
		{
			name: "a README.md is the section page when there is no _index.md",
			files: map[string]string{
				"docs/guide/README.md": "---\ndocsite: true\n---\n# Guide\n",
				"docs/guide/step.md":   "# Step\n",
				"docs/other.md":        "# Other\n",
			},
			want: []string{"docs/guide/README.md", "docs/guide/step.md"},
		},
		{
			name: "a README.md beside an _index.md stays in the repository",
			files: map[string]string{
				"docs/_index.md":      "---\ndocsite: true\ntitle: Docs\n---\n",
				"docs/both/_index.md": "# Both\n",
				"docs/both/README.md": "---\ndocsite: true\n---\n# For GitHub\n",
			},
			want: []string{"docs/_index.md", "docs/both/_index.md"},
		},
		{
			name: "tests and examples never publish",
			files: map[string]string{
				"docs/_index.md":                    "---\ndocsite: true\ntitle: Docs\n---\n",
				"docs/tour_test.go":                 "package docs\n",
				"docs/tour.go":                      "package docs\n",
				"docs/_tour/examples/01.txt":        "exec holos\n",
				"docs/_tour/script-01/command.sh":   "holos\n",
				"docs/_tour/script-01/examples.txt": "kept: a file, not a directory\n",
			},
			want: []string{"docs/_index.md", "docs/_tour/script-01/command.sh", "docs/_tour/script-01/examples.txt", "docs/tour.go"},
		},
		{
			name: "an .html file is a page when it starts with front matter",
			files: map[string]string{
				"docs/_index.md":  "---\ndocsite: true\ntitle: Docs\n---\n",
				"docs/page.html":  "---\ntitle: Page\n---\n<p>Hi</p>\n",
				"docs/plain.html": "<p>Not a page</p>\n",
			},
			want: []string{"docs/_index.md", "docs/page.html", "docs/plain.html"},
		},
		{
			name: "the root README.md and AGENTS.md never publish",
			files: map[string]string{
				"README.md":      "# Source\n",
				"AGENTS.md":      "# Agents\n",
				"docs/_index.md": "---\ndocsite: true\ntitle: Docs\n---\n",
			},
			want: []string{"docs/_index.md"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := build(t, tt.files)
			if len(res.Problems) > 0 {
				t.Fatalf("problems: %v", problems(res))
			}
			if got := sources(res); !slices.Equal(got, tt.want) {
				t.Errorf("published %v, want %v", got, tt.want)
			}
		})
	}
}

func TestPaths(t *testing.T) {
	res := build(t, map[string]string{
		"docs/README.md":           "---\ndocsite: true\n---\n# Docs\n",
		"docs/Guide/README.md":     "# Guide\n",
		"docs/Guide/First Step.md": "# First step\n",
		"docs/bundle/index.md":     "# Bundle\n",
		"docs/bundle/pic.png":      "png",
		"docs/page.html":           "---\ntitle: Page\n---\n",
	})
	tests := []struct {
		source, path, url string
		page              bool
	}{
		{"docs/README.md", "_index.md", "/docs/source/", true},
		{"docs/Guide/README.md", "Guide/_index.md", "/docs/source/guide/", true},
		{"docs/Guide/First Step.md", "Guide/First Step.md", "/docs/source/guide/first-step/", true},
		{"docs/bundle/index.md", "bundle/index.md", "/docs/source/bundle/", true},
		{"docs/bundle/pic.png", "bundle/pic.png", "/docs/source/bundle/pic.png", false},
		{"docs/page.html", "page.html", "/docs/source/page/", true},
	}
	for _, tt := range tests {
		f := file(t, res, tt.source)
		if f.Path != tt.path || f.URL != tt.url || f.Page != tt.page || f.Dir != "docs" {
			t.Errorf("%s: got path %q, URL %q, page %v, dir %q; want %q, %q, %v, docs", tt.source, f.Path, f.URL, f.Page, f.Dir, tt.path, tt.url, tt.page)
		}
	}
}

func TestRootDocsDir(t *testing.T) {
	root := writeRepo(t, map[string]string{
		"README.md": "---\ndocsite: false\n---\n# Source\n",
		"AGENTS.md": "# Agents\n",
		"_index.md": "---\ndocsite: true\ntitle: Source\n---\n",
		"guide.md":  "# Guide\n",
	})
	res, err := Build(Source{Root: root, GitHub: testGitHub, Ref: testRef, Dirs: []Dir{{Path: ".", SitePath: "/docs/source/"}}})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"_index.md", "guide.md"}
	if got := sources(res); !slices.Equal(got, want) || len(res.Problems) > 0 {
		t.Errorf("published %v, problems %v; want %v and none", got, problems(res), want)
	}
}

func TestSymlinkSkipped(t *testing.T) {
	root := writeRepo(t, map[string]string{
		"docs/_index.md": "---\ndocsite: true\ntitle: Docs\n---\n",
		"docs/real.md":   "# Real\n",
		"elsewhere/x.md": "# X\n",
	})
	if err := os.Symlink("real.md", filepath.Join(root, "docs", "link.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../elsewhere", filepath.Join(root, "docs", "linkdir")); err != nil {
		t.Fatal(err)
	}
	res := buildRoot(t, root)
	want := []string{"docs/_index.md", "docs/real.md"}
	if got := sources(res); !slices.Equal(got, want) {
		t.Errorf("published %v, want %v", got, want)
	}
}

func TestProblems(t *testing.T) {
	marked := "---\ndocsite: true\ntitle: Docs\n---\n"
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name: "mark on the root README.md",
			files: map[string]string{
				"README.md":      "---\ntitle: Source\ndocsite: true\n---\n# Source\n",
				"docs/_index.md": marked,
			},
			want: []string{"README.md:3: the root README.md never publishes; remove docsite: true"},
		},
		{
			name: "mark on the root AGENTS.md",
			files: map[string]string{
				"AGENTS.md":      "---\ndocsite: true\n---\n# Agents\n",
				"docs/_index.md": marked,
			},
			want: []string{"AGENTS.md:2: the root AGENTS.md never publishes; remove docsite: true"},
		},
		{
			name: "no title and no heading",
			files: map[string]string{
				"docs/_index.md": marked,
				"docs/a.md":      "---\nweight: 1\n---\nJust text.\n",
			},
			want: []string{"docs/a.md:4: no title in the front matter and no leading # heading"},
		},
		{
			name: "an .html page with no title",
			files: map[string]string{
				"docs/_index.md": marked,
				"docs/a.html":    "---\nweight: 1\n---\n<h1>A</h1>\n",
			},
			want: []string{"docs/a.html:4: no title in the front matter and no leading # heading"},
		},
		{
			name: "broken relative link",
			files: map[string]string{
				"docs/_index.md": marked + "\nSee [b](b.md) and\n[c](../c.go#L1).\n",
			},
			want: []string{
				"docs/_index.md:6: link b.md: docs/b.md does not exist",
				"docs/_index.md:7: link ../c.go#L1: c.go does not exist",
			},
		},
		{
			name: "link out of the repository",
			files: map[string]string{
				"docs/_index.md": marked + "[up](../../x.md)\n",
			},
			want: []string{"docs/_index.md:5: link ../../x.md leaves the repository"},
		},
		{
			name: "docsite is not a bool",
			files: map[string]string{
				"docs/_index.md": "---\ntitle: Docs\ndocsite: \"true\"\n---\n",
			},
			want: []string{"docs/_index.md:3: docsite must be true or false, not true"},
		},
		{
			name: "bad front matter",
			files: map[string]string{
				"docs/_index.md": marked,
				"docs/bad.md":    "---\ntitle: [unclosed\n---\n# Bad\n",
			},
			want: []string{"docs/bad.md:1: front matter: yaml: line 1: did not find expected ',' or ']'"},
		},
		{
			name: "two pages at one URL",
			files: map[string]string{
				"docs/_index.md": marked,
				"docs/a.md":      "# A\n",
				"docs/a.html":    "---\ntitle: A\n---\n",
			},
			want: []string{"docs/a.md: publishes at /docs/source/a/, as docs/a.html does"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := build(t, tt.files)
			if got := problems(res); !slices.Equal(got, tt.want) {
				t.Errorf("problems:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}
}

func TestFrontMatter(t *testing.T) {
	res := build(t, map[string]string{
		"docs/_index.md": "---\ndocsite: true\ntitle: Docs\ndescription: Given.\n---\n\n# Kept heading\n\nText.\n",
		"docs/a.md":      "<!-- a comment -->\n# The `a` page\n\nFirst paragraph with a [link](b.md)\nover two lines.\n\nSecond.\n",
		"docs/b.md":      "---\ntitle: B\nsummary: Mine.\n---\n\n# B heading\n",
	})
	tests := []struct {
		source  string
		want    map[string]any
		none    []string
		body    string // the body after the front matter
		notBody string
	}{
		{"docs/_index.md", map[string]any{"title": "Docs", "description": "Given."}, []string{"summary", "docsite"}, "# Kept heading", ""},
		{"docs/a.md", map[string]any{"title": "The a page", "summary": "First paragraph with a link over two lines."}, nil, "First paragraph", "# The"},
		{"docs/b.md", map[string]any{"title": "B", "summary": "Mine."}, nil, "# B heading", ""},
	}
	for _, tt := range tests {
		f := file(t, res, tt.source)
		for k, v := range tt.want {
			if f.FrontMatter[k] != v {
				t.Errorf("%s: %s = %#v, want %#v", tt.source, k, f.FrontMatter[k], v)
			}
		}
		for _, k := range tt.none {
			if _, ok := f.FrontMatter[k]; ok {
				t.Errorf("%s: unexpected %s", tt.source, k)
			}
		}
		pg, err := parsePage(f.Content)
		if err != nil {
			t.Fatalf("%s: written page does not parse: %v", tt.source, err)
		}
		if !strings.Contains(pg.body, tt.body) {
			t.Errorf("%s: body lacks %q:\n%s", tt.source, tt.body, pg.body)
		}
		if tt.notBody != "" && strings.Contains(pg.body, tt.notBody) {
			t.Errorf("%s: body has %q:\n%s", tt.source, tt.notBody, pg.body)
		}
	}
}

func TestLinks(t *testing.T) {
	root := writeRepo(t, map[string]string{
		"main.go":            "package main\n",
		"pkg/x.go":           "package pkg\n",
		"other/_index.md":    "---\ndocsite: true\n---\n# Other\n",
		"other/page.md":      "# Other page\n",
		"docs/_index.md":     "---\ndocsite: true\ntitle: Docs\n---\n",
		"docs/guide.md":      "# Guide\n",
		"docs/sub/README.md": "# Sub\n",
		"docs/pic.png":       "png",
		"docs/off.md":        "---\ndocsite: false\n---\n# Off\n",
		"docs/cap.md": "---\ntype: foundation\ntitle: Cap\ngroup: g\noutcome: o\nplanned: true\ncomponents: []\nprojects: []\nvendors: []\n---\n" +
			"## What it does\n\nx\n\n## How Holos delivers it\n\nx\n\n## Evidence\n\nx\n",
		"docs/links.md": "# Links\n\n" +
			"[guide](guide.md#top) [sub](sub/) [sub readme](sub/README.md) [self](links.md)\n" +
			"[cap](cap.md) [other](../other/page.md) [other section](../other/)\n" +
			"![pic](pic.png) [pic file](pic.png)\n" +
			"[main](../main.go#L1) [pkg](../pkg) [root](..) [off](off.md) ![raw](../main.go)\n" +
			"[ext](https://holos.run/docs/) [frag](#links) [site](/docs/) [mail](mailto:a@example.com)\n" +
			"[titled](guide.md \"The guide\") [angle](<guide.md>)\n" +
			"[ref]: ../main.go\n" +
			"Code span: `[x](guide.md)` and ``[y](guide.md)``.\n" +
			"Shortcode: [rel]({{< relref \"guide.md\" >}}) {{% tab header=\"[t](guide.md)\" %}}\n" +
			"\n```md\n[fenced](guide.md)\n```\n\n~~~\n[tilde](guide.md)\n~~~\n\n" +
			"    [indented](guide.md)\n\n" +
			"- item\n\n    [continued](guide.md)\n",
	})
	res, err := Build(Source{Root: root, GitHub: testGitHub, Ref: testRef, Dirs: []Dir{
		{Path: "docs", SitePath: "/docs/source/"},
		{Path: "other", SitePath: "/docs/other/"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Problems) > 0 {
		t.Fatalf("problems: %v", problems(res))
	}
	body := string(file(t, res, "docs/links.md").Content)
	for _, want := range []string{
		"[guide](/docs/source/guide/#top)",
		"[sub](/docs/source/sub/)",
		"[sub readme](/docs/source/sub/)",
		"[self](/docs/source/links/)",
		"[cap](/foundation/cap/)",
		"[other](/docs/other/page/)",
		"[other section](/docs/other/)",
		"![pic](/docs/source/pic.png)",
		"[pic file](/docs/source/pic.png)",
		"[main](" + ghBlob + "main.go#L1)",
		"[pkg](" + ghTree + "pkg)",
		"[root](https://github.com/example/source/tree/v1.2.3)",
		"[off](" + ghBlob + "docs/off.md)",
		"![raw](" + ghRaw + "main.go)",
		"[ext](https://holos.run/docs/)",
		"[frag](#links)",
		"[site](/docs/)",
		"[mail](mailto:a@example.com)",
		`[titled](/docs/source/guide/ "The guide")`,
		"[angle](</docs/source/guide/>)",
		"[ref]: " + ghBlob + "main.go",
		"`[x](guide.md)`",
		"``[y](guide.md)``",
		`[rel]({{< relref "guide.md" >}})`,
		`{{% tab header="[t](guide.md)" %}}`,
		"[fenced](guide.md)",
		"[tilde](guide.md)",
		"    [indented](guide.md)",
		"[continued](/docs/source/guide/)",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("want %q in:\n%s", want, body)
		}
	}
}

func TestFoundation(t *testing.T) {
	good := map[string]string{
		"type":       "foundation",
		"title":      "Identity",
		"group":      "secure",
		"outcome":    "People sign in once.",
		"planned":    "false",
		"components": "[keycloak]",
		"projects":   "\n  - name: Keycloak\n    url: https://www.keycloak.org/\n    note: A note.",
		"vendors":    "\n  - name: Red Hat\n    offer: RHBK\n    project: Keycloak\n    url: https://example.com/",
	}
	sections := "## What it does\n\nx\n\n## How Holos delivers it\n\nx\n\n## Evidence\n\nx\n"
	page := func(fm map[string]string, body string) string {
		var b strings.Builder
		b.WriteString("---\n")
		for _, k := range sortedKeys(fm) {
			b.WriteString(k + ": " + fm[k] + "\n")
		}
		b.WriteString("---\n\n" + body)
		return b.String()
	}
	without := func(key string) map[string]string {
		m := map[string]string{}
		for k, v := range good {
			if k != key {
				m[k] = v
			}
		}
		return m
	}
	with := func(key, value string) map[string]string {
		m := without(key)
		m[key] = value
		return m
	}
	tests := []struct {
		name string
		page string
		want []string
	}{
		{"good", page(good, sections), nil},
		{"empty lists", page(with("vendors", "[]"), sections), nil},
		{"no title", page(without("title"), sections), []string{"docs/cap.md:1: foundation page has no title", "docs/cap.md:17: no title in the front matter and no leading # heading"}},
		{"no group", page(without("group"), sections), []string{"docs/cap.md:1: foundation page has no group"}},
		{"empty outcome", page(with("outcome", `""`), sections), []string{"docs/cap.md:4: foundation outcome must be a non-empty string"}},
		{"section line in a fence", page(good, "## What it does\n\n```\n## Not a section\n```\n\n## How Holos delivers it\n\nx\n\n## Evidence\n\nx\n"), []string{`docs/cap.md:22: foundation page has a line that starts with "## " in a code fence, which the site would read as a section; indent it`}},
		{"no outcome", page(without("outcome"), sections), []string{"docs/cap.md:1: foundation page has no outcome"}},
		{"no planned", page(without("planned"), sections), []string{"docs/cap.md:1: foundation page has no planned"}},
		{"planned not bool", page(with("planned", "maybe"), sections), []string{"docs/cap.md:5: foundation planned must be true or false"}},
		{"no components", page(without("components"), sections), []string{"docs/cap.md:1: foundation page has no components"}},
		{"no projects", page(without("projects"), sections), []string{"docs/cap.md:1: foundation page has no projects"}},
		{"no vendors", page(without("vendors"), sections), []string{"docs/cap.md:1: foundation page has no vendors"}},
		{"project without url", page(with("projects", "\n  - name: Keycloak"), sections), []string{"docs/cap.md:6: foundation projects[0] has no url"}},
		{"vendor unknown key", page(with("vendors", "\n  - name: A\n    offer: B\n    project: C\n    url: D\n    price: E"), sections), []string{"docs/cap.md:12: foundation vendors[0] has an unknown key price"}},
		{"missing section", page(good, "## What it does\n\nx\n\n## Evidence\n\nx\n"), []string{`docs/cap.md:1: foundation page has no section "## How Holos delivers it"`}},
		{"unknown section", page(good, sections+"\n## Pricing\n\nx\n"), []string{`docs/cap.md:31: foundation page has an unknown section "Pricing"; the sections are What it does, How Holos delivers it, Evidence`}},
		{"text before the sections", page(good, "Intro.\n\n"+sections), []string{"docs/cap.md:19: foundation page has text before its first section"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := build(t, map[string]string{
				"docs/_index.md": "---\ndocsite: true\ntitle: Docs\n---\n",
				"docs/cap.md":    tt.page,
			})
			if got := problems(res); !slices.Equal(got, tt.want) {
				t.Errorf("problems:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
			if tt.want == nil {
				f := file(t, res, "docs/cap.md")
				if !f.Foundation || f.URL != "/foundation/cap/" {
					t.Errorf("foundation %v at %s, want true at /foundation/cap/", f.Foundation, f.URL)
				}
				if f.FrontMatter["summary"] != f.FrontMatter["outcome"] {
					t.Errorf("summary %q, want the outcome %q", f.FrontMatter["summary"], f.FrontMatter["outcome"])
				}
			}
		})
	}
}

// TestOldFoundationType checks that a page of a release with the older type is
// a foundation page, and reaches the site with the new type.
func TestOldFoundationType(t *testing.T) {
	res := build(t, map[string]string{
		"docs/_index.md": "---\ndocsite: true\ntitle: Docs\n---\n",
		"docs/cap.md": "---\ntype: capabilities\ntitle: Cap\ngroup: g\noutcome: o\nplanned: true\ncomponents: []\nprojects: []\nvendors: []\n---\n" +
			"## What it does\n\nx\n\n## How Holos delivers it\n\nx\n\n## Evidence\n\nx\n",
	})
	if got := problems(res); len(got) > 0 {
		t.Fatalf("problems:\n%s", strings.Join(got, "\n"))
	}
	f := file(t, res, "docs/cap.md")
	if !f.Foundation || f.URL != "/foundation/cap/" || f.FrontMatter["type"] != "foundation" {
		t.Errorf("foundation %v of type %v at %s, want true of type foundation at /foundation/cap/", f.Foundation, f.FrontMatter["type"], f.URL)
	}
}

func TestSplitCodeSpans(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"plain", []string{"plain"}},
		{"a `b` c", []string{"a ", "`b`", " c"}},
		{"a ``b ` c`` d", []string{"a ", "``b ` c``", " d"}},
		{"unclosed ` tick", []string{"unclosed ` tick"}},
	}
	for _, tt := range tests {
		if got := splitCodeSpans(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("splitCodeSpans(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestSplitProtected(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"plain", []string{"plain"}},
		{"a {{< x >}} b", []string{"a ", "{{< x >}}", " b"}},
		{"{{% t %}}`c`d", []string{"", "{{% t %}}", "", "`c`", "d"}},
		{"a `b` {{< c >}}", []string{"a ", "`b`", " ", "{{< c >}}", ""}},
	}
	for _, tt := range tests {
		if got := splitProtected(tt.in); !slices.Equal(got, tt.want) {
			t.Errorf("splitProtected(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestGoodFixture(t *testing.T) {
	res, err := Build(Source{Root: "testdata/good", GitHub: testGitHub, Ref: testRef,
		Dirs: []Dir{{Path: "docs", SitePath: "/docs/good/"}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Problems) > 0 {
		t.Fatalf("problems: %v", problems(res))
	}
	want := []string{
		"docs/_index.md",
		"docs/diagram.svg",
		"docs/foundation/identity.md",
		"docs/page.html",
		"docs/tutorial/README.md",
		"docs/tutorial/_setup/script-01/command.sh",
		"docs/tutorial/setup.md",
	}
	if got := sources(res); !slices.Equal(got, want) {
		t.Errorf("published %v, want %v", got, want)
	}
}

func TestURLKeys(t *testing.T) {
	tests := []struct {
		name string
		fm   string
		want []string
	}{
		{"none", "title: A", nil},
		{"url", "title: A\nurl: /elsewhere/", []string{"docs/a.md:3: url is not allowed: the site decides where a page publishes"}},
		{"slug", "title: A\nslug: b", []string{"docs/a.md:3: slug is not allowed: the site decides where a page publishes"}},
		{"aliases", "title: A\naliases: [/old/]", []string{"docs/a.md:3: aliases is not allowed: the site decides where a page publishes"}},
		{"permalink", "title: A\npermalink: /x/", []string{"docs/a.md:3: permalink is not allowed: the site decides where a page publishes"}},
		{"cascade map", "title: A\ncascade:\n  url: /x/", []string{"docs/a.md:3: cascade sets url, which is not allowed: the site decides where a page publishes"}},
		{"cascade list", "title: A\ncascade:\n  - slug: x\n  - weight: 1", []string{"docs/a.md:3: cascade sets slug, which is not allowed: the site decides where a page publishes"}},
		{"cascade weight", "title: A\ncascade:\n  weight: 1", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := build(t, map[string]string{
				"docs/_index.md": "---\ndocsite: true\ntitle: Docs\n---\n",
				"docs/a.md":      "---\n" + tt.fm + "\n---\n\nText.\n",
			})
			if got := problems(res); !slices.Equal(got, tt.want) {
				t.Errorf("problems:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(tt.want, "\n"))
			}
		})
	}
}
