// Package pins reads sources.cue, the pins file: the release each source
// repository of the site is pinned to. sources_schema.cue is its schema.
// cmd/generate and cmd/bump both read the pins file through this package.
package pins

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/errors"

	holosrun "github.com/holos-run/holos.run"
)

// Source is one pinned source repository, as sources_schema.cue defines it.
type Source struct {
	Name   string `json:"name"`
	Repo   string `json:"repo"`
	Tag    string `json:"tag"`
	Commit string `json:"commit"`
	Docs   []Docs `json:"docs"`
}

// Docs is one docs directory of a source.
type Docs struct {
	Path string `json:"path"`
	Sub  string `json:"sub"`
}

// SitePath is where the docs directory d of s lands on the site.
func (s Source) SitePath(d Docs) string {
	if d.Sub == "" {
		return "/docs/" + s.Name + "/"
	}
	return "/docs/" + s.Name + "/" + d.Sub + "/"
}

// Load reads the pins file at path, checks it against the schema, and
// returns its sources sorted by name.
func Load(path string) ([]Source, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(path, raw)
}

// Parse checks the pins file raw, read from path, against the schema, and
// returns its sources sorted by name. path names the file in errors.
func Parse(path string, raw []byte) ([]Source, error) {
	ctx := cuecontext.New()
	schema := ctx.CompileBytes(holosrun.Schema, cue.Filename("sources_schema.cue"))
	if err := schema.Err(); err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	pins := ctx.CompileBytes(raw, cue.Filename(path))
	if err := pins.Err(); err != nil {
		return nil, fmt.Errorf("%s: %s", path, errors.Details(err, nil))
	}
	v := schema.Unify(pins)
	if err := v.Validate(cue.Concrete(true)); err != nil {
		return nil, fmt.Errorf("%s: %s", path, errors.Details(err, nil))
	}
	iter, err := v.LookupPath(cue.ParsePath("sources")).Fields()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	var srcs []Source
	for iter.Next() {
		var s Source
		if err := iter.Value().Decode(&s); err != nil {
			return nil, fmt.Errorf("%s: sources.%s: %w", path, iter.Selector(), err)
		}
		srcs = append(srcs, s)
	}
	repos := map[string]string{}
	for _, s := range srcs {
		if prev, ok := repos[s.Repo]; ok {
			return nil, fmt.Errorf("%s: sources %s and %s both pin %s", path, prev, s.Name, s.Repo)
		}
		repos[s.Repo] = s.Name
	}
	for _, s := range srcs {
		seen := map[string]bool{}
		for _, d := range s.Docs {
			if seen[d.Sub] {
				return nil, fmt.Errorf("%s: sources.%s: two docs directories land at %s; give each its own sub", path, s.Name, s.SitePath(d))
			}
			seen[d.Sub] = true
		}
	}
	slices.SortFunc(srcs, func(a, b Source) int { return strings.Compare(a.Name, b.Name) })
	return srcs, nil
}
