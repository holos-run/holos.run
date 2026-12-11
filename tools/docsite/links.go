package docsite

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	// refDefRE matches a link reference definition: [label]: target. A
	// footnote definition, [^label]: text, is not one.
	refDefRE   = regexp.MustCompile(`^(\s{0,3}\[[^\]^][^\]]*\]:[ \t]*)(<[^>]*>|\S+)(.*)$`)
	schemeRE   = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9+.-]*:`)
	listItemRE = regexp.MustCompile(`^\s{0,3}(?:[-*+]|\d{1,9}[.)])(?:\s|$)`)
	// shortcodeRE matches a Hugo shortcode on one line: {{< x >}} or
	// {{% x %}}.
	shortcodeRE = regexp.MustCompile(`\{\{[<%].*?[>%]\}\}`)
	// refShortcodeRE matches the ref and relref shortcodes, and their
	// target.
	refShortcodeRE = regexp.MustCompile(`^\{\{[<%]\s*(?:rel)?ref\s+"([^"]*)"`)
	// htmlURLRE matches an href or src attribute of an HTML tag.
	htmlURLRE = regexp.MustCompile(`(?i)<[a-z][^>]*?\s(?:href|src)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s"'>]+))`)
)

// rewriter rewrites the relative links of one page.
type rewriter struct {
	b    *builder
	file string // the page, from the repository root
	line int    // the line being rewritten
}

// rewrite rewrites the relative link targets in body, a page whose source is
// in the repository directory dir. first is the line of the file where the
// body starts. Fenced code, indented code, code spans and Hugo shortcodes
// are left as they are.
func (rw *rewriter) rewrite(body, dir string, first int) string {
	lines := strings.SplitAfter(body, "\n")
	var fenceChar byte
	var fenceLen int
	prevBlank := true // the start of the body counts as a blank line
	inList := false   // since a list item, with no unindented text after it
	inIndented := false
	for i, line := range lines {
		rw.line = first + i
		text := strings.TrimRight(line, "\r\n")
		blank := strings.TrimSpace(text) == ""
		indent := indentWidth(text)
		t := strings.TrimLeft(text, " ")
		if fenceChar != 0 {
			if indent < 4 {
				if n := runOf(t, fenceChar); n >= fenceLen && strings.TrimSpace(t[n:]) == "" {
					fenceChar = 0
				}
			}
			prevBlank = false
			continue
		}
		if indent < 4 {
			if n := runOf(t, '`'); n >= 3 && !strings.Contains(t[n:], "`") {
				fenceChar, fenceLen = '`', n
				prevBlank, inIndented = false, false
				continue
			}
			if n := runOf(t, '~'); n >= 3 {
				fenceChar, fenceLen = '~', n
				prevBlank, inIndented = false, false
				continue
			}
		}
		// An indented code block: lines indented four spaces or a tab after
		// a blank line, outside a list, where indentation continues an item.
		switch {
		case blank:
			prevBlank = true
			continue
		case indent >= 4 && !inList && (prevBlank || inIndented):
			inIndented = true
			prevBlank = false
			continue
		}
		inIndented = false
		prevBlank = false
		if listItemRE.MatchString(text) {
			inList = true
		} else if indent == 0 {
			inList = false
		}
		if m := refDefRE.FindStringSubmatch(text); m != nil {
			t := m[2]
			if strings.HasPrefix(t, "<") {
				t = "<" + rw.target(strings.Trim(t, "<>"), dir, false) + ">"
			} else {
				t = rw.target(t, dir, false)
			}
			lines[i] = m[1] + t + m[3] + line[len(text):]
			continue
		}
		lines[i] = rw.rewriteLine(line, dir)
	}
	return strings.Join(lines, "")
}

// indentWidth is the width of a line's leading whitespace, a tab counting
// as four.
func indentWidth(s string) int {
	w := 0
	for _, c := range s {
		switch c {
		case ' ':
			w++
		case '\t':
			w += 4 - w%4
		default:
			return w
		}
	}
	return w
}

// runOf is the length of the run of c at the start of s.
func runOf(s string, c byte) int {
	n := 0
	for n < len(s) && s[n] == c {
		n++
	}
	return n
}

// rewriteLine rewrites inline links outside code spans and shortcodes. It
// checks the targets of ref and relref shortcodes, and reports relative
// URLs in raw HTML.
func (rw *rewriter) rewriteLine(line, dir string) string {
	var b strings.Builder
	for i, part := range splitProtected(line) {
		if i%2 == 1 {
			if strings.HasPrefix(part, "{{") {
				rw.checkRef(part, dir)
			}
			b.WriteString(part)
			continue
		}
		rw.checkHTML(part)
		pos := 0
		for {
			k := strings.Index(part[pos:], "](")
			if k < 0 {
				break
			}
			k += pos
			l, ok := parseLinkTail(part, k)
			if !ok {
				b.WriteString(part[pos : k+2])
				pos = k + 2
				continue
			}
			target := part[l.destStart:l.destEnd]
			nt := rw.target(target, dir, isImage(part, k))
			b.WriteString(part[pos:l.destStart])
			b.WriteString(nt)
			b.WriteString(part[l.destEnd:l.end])
			pos = l.end
		}
		b.WriteString(part[pos:])
	}
	return b.String()
}

// linkTail is the parsed "](destination title)" of an inline link.
type linkTail struct {
	destStart, destEnd int // the destination, without angle brackets
	bracketed          bool
	end                int // just after the closing parenthesis
}

// parseLinkTail parses the inline link whose "](" starts at i in s, as
// CommonMark does: a destination in angle brackets, or one with balanced
// parentheses, then an optional title in double quotes, single quotes or
// parentheses.
func parseLinkTail(s string, i int) (linkTail, bool) {
	var l linkTail
	j := skipSpace(s, i+2)
	if j < len(s) && s[j] == '<' {
		k := j + 1
		for k < len(s) && s[k] != '>' && s[k] != '<' {
			if s[k] == '\\' {
				k++
			}
			k++
		}
		if k >= len(s) || s[k] != '>' {
			return l, false
		}
		l.destStart, l.destEnd, l.bracketed = j+1, k, true
		j = k + 1
	} else {
		depth := 0
		k := j
	dest:
		for k < len(s) {
			switch c := s[k]; {
			case c == '\\':
				k++
			case c == '(':
				depth++
			case c == ')':
				if depth == 0 {
					break dest
				}
				depth--
			case c == ' ' || c == '\t' || c < 0x20:
				break dest
			}
			k++
		}
		if k > len(s) || depth != 0 {
			return l, false
		}
		l.destStart, l.destEnd = j, k
		j = k
	}
	if t := skipSpace(s, j); t > j && t < len(s) && (s[t] == '"' || s[t] == '\'' || s[t] == '(') {
		closer := s[t]
		if closer == '(' {
			closer = ')'
		}
		k := t + 1
		for k < len(s) && s[k] != closer {
			if s[k] == '\\' {
				k++
			}
			k++
		}
		if k >= len(s) {
			return l, false
		}
		j = k + 1
	}
	j = skipSpace(s, j)
	if j >= len(s) || s[j] != ')' {
		return l, false
	}
	l.end = j + 1
	return l, true
}

func skipSpace(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	return i
}

// checkRef reports a ref or relref shortcode whose relative target is not
// a published page. An absolute target, from the content root, is left to
// Hugo.
func (rw *rewriter) checkRef(sc, dir string) {
	m := refShortcodeRE.FindStringSubmatch(sc)
	if m == nil {
		return
	}
	t, _, _ := strings.Cut(m[1], "#")
	if t == "" || strings.HasPrefix(t, "/") || schemeRE.MatchString(t) {
		return
	}
	clean := path.Clean(path.Join(dir, t))
	if _, ok := rw.b.pages[clean]; ok {
		return
	}
	if _, ok := rw.b.sections[clean]; ok {
		return
	}
	rw.b.problem(rw.file, rw.line, "%s: %s is not a published page", strings.TrimSpace(sc), clean)
}

// checkHTML reports a relative href or src in raw HTML, which the site
// does not rewrite.
func (rw *rewriter) checkHTML(s string) {
	for _, m := range htmlURLRE.FindAllStringSubmatch(s, -1) {
		u := m[1] + m[2] + m[3]
		if u == "" || strings.HasPrefix(u, "/") || strings.HasPrefix(u, "#") ||
			strings.HasPrefix(u, "{{") || schemeRE.MatchString(u) {
			continue
		}
		rw.b.problem(rw.file, rw.line, "relative URL %s in raw HTML; write a full URL or a site path", u)
	}
}

// isImage reports whether the link whose "](" starts at close in s is an
// image, ![alt](target): it finds the matching "[" and looks for a "!"
// before it.
func isImage(s string, close int) bool {
	depth := 0
	for i := close - 1; i >= 0; i-- {
		switch s[i] {
		case ']':
			depth++
		case '[':
			if depth == 0 {
				return i > 0 && s[i-1] == '!'
			}
			depth--
		}
	}
	return false
}

// splitProtected splits a line into alternating text and protected parts,
// text first. Code spans and Hugo shortcodes are protected.
func splitProtected(line string) []string {
	var parts []string
	for i, s := range splitCodeSpans(line) {
		if i%2 == 1 {
			parts = append(parts, s)
			continue
		}
		last := 0
		for _, idx := range shortcodeRE.FindAllStringIndex(s, -1) {
			parts = appendText(parts, s[last:idx[0]])
			parts = append(parts, s[idx[0]:idx[1]])
			last = idx[1]
		}
		parts = appendText(parts, s[last:])
	}
	return parts
}

// appendText appends a text part, so that text and protected parts
// alternate with text at even indexes.
func appendText(parts []string, s string) []string {
	if len(parts)%2 == 1 {
		parts[len(parts)-1] += s
		return parts
	}
	return append(parts, s)
}

// splitCodeSpans splits a line into alternating text and code spans, text
// first. A backtick run with no closing run of the same length is text.
func splitCodeSpans(line string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(line); {
		if line[i] != '`' {
			i++
			continue
		}
		n := 0
		for i+n < len(line) && line[i+n] == '`' {
			n++
		}
		delim := line[i : i+n]
		end := -1
		for j := i + n; j < len(line); {
			k := strings.Index(line[j:], delim)
			if k < 0 {
				break
			}
			k += j
			if (k+n >= len(line) || line[k+n] != '`') && (k == 0 || line[k-1] != '`') {
				end = k
				break
			}
			j = k + 1
			for j < len(line) && line[j] == '`' {
				j++
			}
		}
		if end < 0 {
			i += n
			continue
		}
		parts = append(parts, line[start:i], line[i:end+n])
		start = end + n
		i = start
	}
	return append(parts, line[start:])
}

// target rewrites one link target and reports a link to a file that does
// not exist. Absolute URLs, fragments, site paths and shortcodes are kept.
func (rw *rewriter) target(t, dir string, image bool) string {
	if t == "" || strings.HasPrefix(t, "#") || strings.HasPrefix(t, "/") ||
		strings.HasPrefix(t, "{{") || schemeRE.MatchString(t) {
		return t
	}
	p, frag := t, ""
	if i := strings.IndexAny(t, "#?"); i >= 0 {
		p, frag = t[:i], t[i:]
	}
	if p == "" {
		return t
	}
	if u, err := url.PathUnescape(p); err == nil {
		p = u
	}
	clean := path.Clean(path.Join(dir, p))
	b := rw.b
	if clean == ".." || strings.HasPrefix(clean, "../") {
		b.problem(rw.file, rw.line, "link %s leaves the repository", t)
		return t
	}
	if e, ok := b.pages[clean]; ok {
		return e.url + frag
	}
	if e, ok := b.sections[clean]; ok {
		return e.url + frag
	}
	if e, ok := b.files[clean]; ok {
		return e.url + frag
	}
	fi, err := os.Lstat(filepath.Join(b.src.Root, filepath.FromSlash(clean)))
	if err != nil {
		b.problem(rw.file, rw.line, "link %s: %s does not exist", t, clean)
		return t
	}
	gh := "https://github.com/" + b.src.GitHub
	// The path was decoded to find the file. Encode it again for the URL.
	enc := (&url.URL{Path: clean}).EscapedPath()
	switch {
	case clean == ".":
		return fmt.Sprintf("%s/tree/%s%s", gh, b.src.Ref, frag)
	case fi.IsDir():
		return fmt.Sprintf("%s/tree/%s/%s%s", gh, b.src.Ref, enc, frag)
	case image:
		// A blob URL serves an HTML page, so an image takes the raw file.
		return fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s%s", b.src.GitHub, b.src.Ref, enc, frag)
	}
	return fmt.Sprintf("%s/blob/%s/%s%s", gh, b.src.Ref, enc, frag)
}
