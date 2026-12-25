package docsite

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

var (
	frontMatterRE = regexp.MustCompile(`\A---\r?\n((?s:.*?)\r?\n)?---\r?\n`)
	// leadingH1RE matches the first heading, after any blank lines and HTML
	// comments.
	leadingH1RE = regexp.MustCompile(`\A(?s:\s*(?:<!--.*?-->\s*)*)# +([^\n]+)\n*`)
	mdLinkRE    = regexp.MustCompile(`!?\[([^\]]*)\]\([^)]*\)`)
	whitespace  = regexp.MustCompile(`\s+`)
	orderedRE   = regexp.MustCompile(`^\d+\. `)
)

// page is a page read from the repository.
type page struct {
	fm             map[string]any
	keyLines       map[string]int // line of each top-level key in the file
	hasFrontMatter bool
	body           string
	bodyLine       int // line of the file where the body starts
}

// readPage reads a page and splits its YAML front matter from its body.
func readPage(p string) (*page, error) {
	raw, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	return parsePage(raw)
}

func parsePage(raw []byte) (*page, error) {
	text := string(raw)
	pg := &page{fm: map[string]any{}, keyLines: map[string]int{}, body: text, bodyLine: 1}
	if strings.HasPrefix(text, "+++") {
		return nil, fmt.Errorf("TOML front matter is not supported; use YAML between --- lines")
	}
	m := frontMatterRE.FindStringSubmatch(text)
	if m == nil {
		return pg, nil
	}
	pg.hasFrontMatter = true
	if strings.TrimSpace(m[1]) != "" {
		var node yaml.Node
		if err := yaml.Unmarshal([]byte(m[1]), &node); err != nil {
			return nil, fmt.Errorf("front matter: %w", err)
		}
		if err := node.Decode(&pg.fm); err != nil {
			return nil, fmt.Errorf("front matter: %w", err)
		}
		if pg.fm == nil {
			pg.fm = map[string]any{}
		}
		if len(node.Content) == 1 && node.Content[0].Kind == yaml.MappingNode {
			c := node.Content[0].Content
			for i := 0; i+1 < len(c); i += 2 {
				pg.keyLines[c[i].Value] = c[i].Line + 1 // after the opening ---
			}
		}
	}
	pg.body = text[len(m[0]):]
	pg.bodyLine = 1 + strings.Count(m[0], "\n")
	return pg, nil
}

// mark returns the docsite field, and whether it is a bool.
func (pg *page) mark() (value, ok bool) {
	v, ok := pg.fm["docsite"].(bool)
	return v, ok
}

// keyLine is the line of a front matter key, or 1 when the key is absent.
func (pg *page) keyLine(key string) int {
	if l, ok := pg.keyLines[key]; ok {
		return l
	}
	return 1
}

// oldFoundationType is the type of a foundation page in a release made before
// the type was named foundation. The page reaches the site with the new type.
// It goes once sources.cue pins no such release.
const oldFoundationType = "capabilities"

func (pg *page) isFoundation() bool {
	t, _ := pg.fm["type"].(string)
	return t == "foundation" || t == oldFoundationType
}

// transform applies the contract to one entry. It reports false when the
// entry has a problem that keeps it from the site.
func (b *builder) transform(e *entry) (File, bool) {
	f := File{Dir: e.dir.Path, Path: e.dest, Source: e.repo, URL: e.url}
	if e.page == nil {
		raw, err := os.ReadFile(filepath.Join(b.src.Root, filepath.FromSlash(e.repo)))
		if err != nil {
			b.problem(e.repo, 0, "%v", err)
			return f, false
		}
		f.Content = raw
		return f, true
	}
	pg := e.page
	f.Page = true
	f.Foundation = pg.isFoundation()
	fm := make(map[string]any, len(pg.fm)+2)
	for k, v := range pg.fm {
		if k != "docsite" {
			fm[k] = v
		}
	}
	nproblems := len(b.problems)
	b.checkURLKeys(e.repo, pg)
	body := pg.body
	markdown := path.Ext(e.repo) == ".md"
	rw := rewriter{b: b, file: e.repo}
	if markdown {
		body = rw.rewrite(body, path.Dir(e.repo), pg.bodyLine)
	} else {
		// The site does not rewrite the links of an .html page.
		for i, line := range strings.Split(body, "\n") {
			rw.line = pg.bodyLine + i
			rw.checkHTML(line)
		}
	}
	if t, _ := fm["title"].(string); strings.TrimSpace(t) == "" {
		m := leadingH1RE.FindStringSubmatch(body)
		if !markdown || m == nil {
			b.problem(e.repo, pg.bodyLine, "no title in the front matter and no leading # heading")
		} else {
			// The title is plain text: keep the text of a link, and drop
			// code span marks.
			title := mdLinkRE.ReplaceAllString(m[1], "$1")
			fm["title"] = strings.TrimSpace(strings.ReplaceAll(title, "`", ""))
			body = body[len(m[0]):]
		}
	}
	if markdown {
		_, desc := fm["description"]
		_, sum := fm["summary"]
		outcome, _ := fm["outcome"].(string)
		switch {
		case desc || sum:
		case f.Foundation && strings.TrimSpace(outcome) != "":
			// A foundation page's summary is its outcome.
			fm["summary"] = outcome
		default:
			if s := inferSummary(body); s != "" {
				fm["summary"] = s
			}
		}
	}
	if f.Foundation {
		fm["type"] = "foundation"
		b.checkFoundation(e.repo, pg)
	}
	if len(b.problems) > nproblems {
		return f, false
	}
	content, err := render(fm, body)
	if err != nil {
		b.problem(e.repo, 1, "%v", err)
		return f, false
	}
	f.FrontMatter = fm
	f.Content = content
	return f, true
}

// render writes front matter and a body as one page.
func render(fm map[string]any, body string) ([]byte, error) {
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
	buf.WriteString("---\n\n")
	buf.WriteString(body)
	return buf.Bytes(), nil
}

// inferSummary returns the first paragraph of prose, as plain text.
func inferSummary(body string) string {
	var para []string
	inCode, inComment := false, false
	for line := range strings.SplitSeq(body, "\n") {
		t := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~"):
			inCode = !inCode
			continue
		case inCode:
			continue
		case inComment:
			inComment = !strings.Contains(t, "-->")
			continue
		case strings.HasPrefix(t, "<!--"):
			inComment = !strings.Contains(t, "-->")
			continue
		}
		if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "|") ||
			strings.HasPrefix(t, ">") || strings.HasPrefix(t, "<") ||
			strings.HasPrefix(t, "{{") ||
			strings.HasPrefix(t, "- ") || strings.HasPrefix(t, "* ") ||
			strings.HasPrefix(t, ": ") || orderedRE.MatchString(t) {
			if len(para) > 0 {
				break
			}
			continue
		}
		para = append(para, t)
	}
	s := strings.Join(para, " ")
	s = mdLinkRE.ReplaceAllString(s, "$1")
	s = strings.NewReplacer("`", "", "**", "", "__", "").Replace(s)
	return whitespace.ReplaceAllString(strings.TrimSpace(s), " ")
}

// urlKeys are the front matter keys that move a page, or add a URL for it,
// outside the path the site gives it.
var urlKeys = []string{"aliases", "permalink", "slug", "url"}

// checkURLKeys reports a front matter key that would let a page leave the
// path the site gives it, at the top level or in a cascade.
func (b *builder) checkURLKeys(file string, pg *page) {
	for _, k := range urlKeys {
		if _, ok := pg.fm[k]; ok {
			b.problem(file, pg.keyLine(k), "%s is not allowed: the site decides where a page publishes", k)
		}
	}
	var cascades []any
	switch c := pg.fm["cascade"].(type) {
	case map[string]any:
		cascades = []any{c}
	case []any:
		cascades = c
	}
	for _, c := range cascades {
		m, ok := c.(map[string]any)
		if !ok {
			continue
		}
		for _, k := range urlKeys {
			if _, ok := m[k]; ok {
				b.problem(file, pg.keyLine("cascade"), "cascade sets %s, which is not allowed: the site decides where a page publishes", k)
			}
		}
	}
}
