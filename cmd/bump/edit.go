package main

import (
	"bytes"
	"fmt"

	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/format"
	"cuelang.org/go/cue/parser"

	"github.com/holos-run/holos.run/internal/pins"
)

// setPin returns the pins file raw, read from path, with the tag and commit
// of the source name set to tag and commit. It changes those two values and
// nothing else, formats the file as cue fmt does, and checks the result
// against the schema.
func setPin(path string, raw []byte, name, tag, commit string) ([]byte, error) {
	f, err := parser.ParseFile(path, raw, parser.ParseComments)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	want := map[string]string{"tag": tag, "commit": commit}
	set := map[string]int{}
	for _, decl := range f.Decls {
		sources, ok := field(decl, "sources")
		if !ok {
			continue
		}
		for _, elt := range structElts(sources.Value) {
			src, ok := field(elt, name)
			if !ok {
				continue
			}
			for _, e := range structElts(src.Value) {
				for key, value := range want {
					if fld, ok := field(e, key); ok {
						fld.Value = ast.NewString(value)
						set[key]++
					}
				}
			}
		}
	}
	for key := range want {
		if set[key] != 1 {
			return nil, fmt.Errorf("%s: found %d %s fields of sources.%q, want 1", path, set[key], key, name)
		}
	}
	out, err := format.Node(f)
	if err != nil {
		return nil, fmt.Errorf("%s: format: %w", path, err)
	}
	if !bytes.HasSuffix(out, []byte("\n")) {
		out = append(out, '\n')
	}
	srcs, err := pins.Parse(path, out)
	if err != nil {
		return nil, fmt.Errorf("rewritten %w", err)
	}
	for _, s := range srcs {
		if s.Name == name && s.Tag == tag && s.Commit == commit {
			return out, nil
		}
	}
	return nil, fmt.Errorf("%s: rewritten file does not pin %s at %s %s", path, name, tag, commit)
}

// field reports whether n is a field with the label name, an identifier or
// a quoted string, and returns it.
func field(n ast.Node, name string) (*ast.Field, bool) {
	f, ok := n.(*ast.Field)
	if !ok {
		return nil, false
	}
	label, _, err := ast.LabelName(f.Label)
	if err != nil || label != name {
		return nil, false
	}
	return f, true
}

// structElts returns the declarations of a struct literal, and nothing for
// any other expression.
func structElts(e ast.Expr) []ast.Decl {
	if s, ok := e.(*ast.StructLit); ok {
		return s.Elts
	}
	return nil
}
