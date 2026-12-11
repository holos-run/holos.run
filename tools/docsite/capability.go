package docsite

import (
	"slices"
	"strings"
)

// capabilitySections are the sections of a capability page, which
// site/layouts/_partials/capabilities/prose.html splits and the capability
// layout places on the page.
var capabilitySections = []string{"What it does", "How Holos delivers it", "Evidence"}

// capabilityItems names the keys of each item of a list of maps in the
// front matter of a capability page, and whether each is required.
var capabilityItems = map[string]map[string]bool{
	"projects": {"name": true, "url": true, "note": false},
	"vendors":  {"name": true, "offer": true, "project": true, "url": true},
}

// checkCapability checks the front matter and the sections of a capability
// page, which site/layouts/capabilities/page.html renders.
func (b *builder) checkCapability(file string, pg *page) {
	fm := pg.fm
	for _, key := range []string{"title", "group", "outcome"} {
		v, ok := fm[key]
		s, isString := v.(string)
		switch {
		case !ok:
			b.problem(file, 1, "capability page has no %s", key)
		case !isString || strings.TrimSpace(s) == "":
			b.problem(file, pg.keyLine(key), "capability %s must be a non-empty string", key)
		}
	}
	if v, ok := fm["planned"]; !ok {
		b.problem(file, 1, "capability page has no planned")
	} else if _, isBool := v.(bool); !isBool {
		b.problem(file, pg.keyLine("planned"), "capability planned must be true or false")
	}
	if v, ok := fm["components"]; !ok {
		b.problem(file, 1, "capability page has no components")
	} else if !stringList(v) {
		b.problem(file, pg.keyLine("components"), "capability components must be a list of strings")
	}
	for _, key := range []string{"projects", "vendors"} {
		v, ok := fm[key]
		if !ok {
			b.problem(file, 1, "capability page has no %s", key)
			continue
		}
		if v == nil {
			continue
		}
		list, isList := v.([]any)
		if !isList {
			b.problem(file, pg.keyLine(key), "capability %s must be a list", key)
			continue
		}
		fields := capabilityItems[key]
		for i, item := range list {
			m, isMap := item.(map[string]any)
			if !isMap {
				b.problem(file, pg.keyLine(key), "capability %s[%d] must be a map", key, i)
				continue
			}
			for _, k := range sortedKeys(fields) {
				s, isString := m[k].(string)
				_, present := m[k]
				switch {
				case fields[k] && (!isString || s == ""):
					b.problem(file, pg.keyLine(key), "capability %s[%d] has no %s", key, i, k)
				case present && !isString:
					b.problem(file, pg.keyLine(key), "capability %s[%d].%s must be a string", key, i, k)
				}
			}
			for _, k := range sortedKeys(m) {
				if _, known := fields[k]; !known {
					b.problem(file, pg.keyLine(key), "capability %s[%d] has an unknown key %s", key, i, k)
				}
			}
		}
	}
	b.checkSections(file, pg)
}

// checkSections checks that the body has exactly the three sections of a
// capability page, with no text before the first. The site splits the body
// on every line that starts with "## ", so such a line in a code fence is a
// problem too.
func (b *builder) checkSections(file string, pg *page) {
	seen := map[string]bool{}
	inSection := false
	var fenceChar byte
	var fenceLen int
	for i, line := range strings.Split(pg.body, "\n") {
		t := strings.TrimSpace(line)
		lead := strings.TrimLeft(line, " ")
		switch {
		case indentWidth(line) >= 4:
		case fenceChar != 0:
			if strings.HasPrefix(line, "## ") {
				b.problem(file, pg.bodyLine+i, "capability page has a line that starts with \"## \" in a code fence, which the site would read as a section; indent it")
			}
			if n := runOf(lead, fenceChar); n >= fenceLen && strings.TrimSpace(lead[n:]) == "" {
				fenceChar = 0
			}
			continue
		case runOf(lead, '`') >= 3 && !strings.Contains(lead[runOf(lead, '`'):], "`"):
			fenceChar, fenceLen = '`', runOf(lead, '`')
		case runOf(lead, '~') >= 3:
			fenceChar, fenceLen = '~', runOf(lead, '~')
		}
		if heading, ok := strings.CutPrefix(line, "## "); ok && fenceChar == 0 {
			heading = strings.TrimSpace(heading)
			switch {
			case !slices.Contains(capabilitySections, heading):
				b.problem(file, pg.bodyLine+i, "capability page has an unknown section %q; the sections are %s", heading, strings.Join(capabilitySections, ", "))
			case seen[heading]:
				b.problem(file, pg.bodyLine+i, "capability page has the section %q twice", heading)
			}
			seen[heading] = true
			inSection = true
			continue
		}
		if !inSection && t != "" {
			b.problem(file, pg.bodyLine+i, "capability page has text before its first section")
			inSection = true // report it once
		}
	}
	for _, s := range capabilitySections {
		if !seen[s] {
			b.problem(file, 1, "capability page has no section %q", "## "+s)
		}
	}
}

func stringList(v any) bool {
	if v == nil {
		return true
	}
	list, ok := v.([]any)
	if !ok {
		return false
	}
	for _, item := range list {
		if _, ok := item.(string); !ok {
			return false
		}
	}
	return true
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
