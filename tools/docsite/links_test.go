package docsite

import (
	"slices"
	"strings"
	"testing"
)

func TestLinkSyntax(t *testing.T) {
	res := build(t, map[string]string{
		"a b.txt":          "x",
		"docs/_index.md":   "---\ndocsite: true\ntitle: Docs\n---\n",
		"docs/guide.md":    "# Guide\n",
		"docs/a b.md":      "# A b\n",
		"docs/page_(1).md": "# Page 1\n",
		"docs/sub/page.md": "# Sub page\n",
		"docs/syntax.md": "# Syntax\n\n" +
			"[^1]: A footnote, not missing.md.\n" +
			"[ref]: <sub/page.md>\n" +
			"[spaced](<a b.md>)\n" +
			"[single](guide.md 'Single') [paren](guide.md (Paren))\n" +
			"[balanced](page_(1).md) (after [x](guide.md))\n" +
			"[encoded](../a%20b.txt) [space](<../a b.txt>)\n",
	})
	if len(res.Problems) > 0 {
		t.Fatalf("problems: %v", problems(res))
	}
	body := string(file(t, res, "docs/syntax.md").Content)
	for _, want := range []string{
		"[^1]: A footnote, not missing.md.",
		"[ref]: </docs/source/sub/page/>",
		"[spaced](</docs/source/a-b/>)",
		"[single](/docs/source/guide/ 'Single')",
		"[paren](/docs/source/guide/ (Paren))",
		"[balanced](/docs/source/page_1/) (after [x](/docs/source/guide/))",
		"[encoded](" + ghBlob + "a%20b.txt)",
		"[space](<" + ghBlob + "a%20b.txt>)",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("want %q in:\n%s", want, body)
		}
	}
}

func TestParseLinkTail(t *testing.T) {
	tests := []struct {
		in   string
		dest string
		ok   bool
	}{
		{"](a.md)", "a.md", true},
		{"]( a.md )", "a.md", true},
		{"](<a b.md>)", "a b.md", true},
		{"](a_(1).md)", "a_(1).md", true},
		{`](a.md "T")`, "a.md", true},
		{"](a.md 'T')", "a.md", true},
		{"](a.md (T))", "a.md", true},
		{"]()", "", true},
		{"](a.md", "", false},
		{"](a b.md)", "", false},
		{"](a_(1.md)", "", false},
		{"](<a.md)", "", false},
	}
	for _, tt := range tests {
		l, ok := parseLinkTail(tt.in, 0)
		if ok != tt.ok || ok && tt.in[l.destStart:l.destEnd] != tt.dest {
			t.Errorf("parseLinkTail(%q) = %+v, %v; want %q, %v", tt.in, l, ok, tt.dest, tt.ok)
		}
	}
}

func TestRawHTML(t *testing.T) {
	res := build(t, map[string]string{
		"docs/_index.md": "---\ndocsite: true\ntitle: Docs\n---\n",
		"docs/pic.png":   "png",
		"docs/md.md": "# Md\n\n" +
			"<img src=\"pic.png\" alt=\"x\">\n" +
			"<a href='/docs/'>site</a> <a href=\"#top\">top</a> <a href=https://holos.run/>abs</a>\n" +
			"`<a href=\"code.md\">` is code.\n\n" +
			"```html\n<a href=\"fenced.md\">\n```\n",
		"docs/page.html": "---\ntitle: Page\n---\n<p><a href=\"other.html\">x</a></p>\n<a href=\"/ok/\">ok</a>\n",
	})
	want := []string{
		"docs/md.md:3: relative URL pic.png in raw HTML; write a full URL or a site path",
		"docs/page.html:4: relative URL other.html in raw HTML; write a full URL or a site path",
	}
	if got := problems(res); !slices.Equal(got, want) {
		t.Errorf("problems:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestRefShortcodes(t *testing.T) {
	res := build(t, map[string]string{
		"docs/_index.md":     "---\ndocsite: true\ntitle: Docs\n---\n",
		"docs/guide.md":      "# Guide\n",
		"docs/sub/_index.md": "# Sub\n",
		"docs/sub/page.md":   "# Page\n",
		"docs/off.md":        "---\ndocsite: false\n---\n# Off\n",
		"docs/sub/refs.md": "# Refs\n\n" +
			"[a]({{< relref \"../guide.md#top\" >}}) [b]({{< ref \"page.md\" >}}) [c]({{% relref \"../sub\" %}})\n" +
			"[d]({{< relref \"/docs/elsewhere.md\" >}}) [e]({{< relref \"#here\" >}})\n" +
			"[f]({{< relref \"missing.md\" >}})\n" +
			"[g]({{% ref \"../off.md\" %}})\n",
	})
	want := []string{
		`docs/sub/refs.md:5: {{< relref "missing.md" >}}: docs/sub/missing.md is not a published page`,
		`docs/sub/refs.md:6: {{% ref "../off.md" %}}: docs/off.md is not a published page`,
	}
	if got := problems(res); !slices.Equal(got, want) {
		t.Errorf("problems:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestURLize(t *testing.T) {
	// Each case is what Hugo v0.163.3 made of a content file name.
	tests := []struct{ in, want string }{
		{"a (1)", "a-1"},
		{"Foo Bar", "foo-bar"},
		{"x@y", "x@y"},
		{"c,d!e", "cde"},
		{"f+g~h#i", "f+g~h#i"},
		{"j&k=l", "jkl"},
		{"m'n", "mn"},
		{"o  -  p", "o-----p"},
		{"Ünï", "ünï"},
		{"Sub Dir/Q R", "sub-dir/q-r"},
		{"q%20r", "q%20r"},
		{"s_t.u", "s_t.u"},
	}
	for _, tt := range tests {
		if got := urlize(tt.in); got != tt.want {
			t.Errorf("urlize(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestLeafBundle(t *testing.T) {
	res := build(t, map[string]string{
		"docs/_index.md":        "---\ndocsite: true\ntitle: Docs\n---\n\n[leaf](leaf/) [index](leaf/index.md) [pic](leaf/pic.png)\n",
		"docs/leaf/index.md":    "# Leaf\n",
		"docs/leaf/pic.png":     "png",
		"docs/leaf/other.md":    "# Other\n",
		"docs/leaf/sub/deep.md": "# Deep\n",
	})
	want := []string{
		"docs/leaf/other.md: is in the leaf bundle docs/leaf, which has an index.md, so Hugo does not publish it as a page; move it out, or rename index.md to _index.md",
		"docs/leaf/sub/deep.md: is in the leaf bundle docs/leaf, which has an index.md, so Hugo does not publish it as a page; move it out, or rename index.md to _index.md",
	}
	if got := problems(res); !slices.Equal(got, want) {
		t.Errorf("problems:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	body := string(file(t, res, "docs/_index.md").Content)
	if want := "[leaf](/docs/source/leaf/) [index](/docs/source/leaf/) [pic](/docs/source/leaf/pic.png)"; !strings.Contains(body, want) {
		t.Errorf("want %q in:\n%s", want, body)
	}
}

func TestTitleFromLinkedHeading(t *testing.T) {
	res := build(t, map[string]string{
		"docs/_index.md": "---\ndocsite: true\ntitle: Docs\n---\n",
		"docs/a.md":      "# The [`holos`](https://github.com/holos-run/holos) tool\n\nText.\n",
	})
	if got := file(t, res, "docs/a.md").FrontMatter["title"]; got != "The holos tool" {
		t.Errorf("title %q, want %q", got, "The holos tool")
	}
}

func TestCapabilityFences(t *testing.T) {
	res := build(t, map[string]string{
		"docs/_index.md": "---\ndocsite: true\ntitle: Docs\n---\n",
		"docs/cap.md": "---\ntype: capabilities\ntitle: Cap\ngroup: g\noutcome: o\nplanned: true\ncomponents: []\nprojects: []\nvendors: []\n---\n" +
			"## What it does\n\n````markdown\n```\n## Not a section\n```\n## Still not one\n````\n\n" +
			"## How Holos delivers it\n\n~~~\n## Nor this\n~~~\n\n## Evidence\n\nx\n",
	})
	// The fences hide the lines from the section check, so none is an
	// unknown section, but the site splits on them, so each is a problem.
	const msg = `capability page has a line that starts with "## " in a code fence, which the site would read as a section; indent it`
	want := []string{"docs/cap.md:15: " + msg, "docs/cap.md:17: " + msg, "docs/cap.md:23: " + msg}
	if got := problems(res); !slices.Equal(got, want) {
		t.Errorf("problems:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
