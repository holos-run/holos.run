package docsite

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// CRDPage is a reference page of one version of a CustomResourceDefinition.
type CRDPage struct {
	// Name is the path of the page, the version and the plural, such as
	// "v1alpha1/backends.md".
	Name string
	// Kind is the kind of the custom resource.
	Kind string
	// Group is the API group of the custom resource.
	Group string
	// Version is the API version the page describes, such as "v1alpha1".
	Version string
	Content []byte
}

// crd holds the parts of a CustomResourceDefinition the reference shows.
type crd struct {
	APIVersion string `yaml:"apiVersion"`
	Kind       string `yaml:"kind"`
	Spec       struct {
		Group string `yaml:"group"`
		Names struct {
			Kind       string   `yaml:"kind"`
			ListKind   string   `yaml:"listKind"`
			Plural     string   `yaml:"plural"`
			Singular   string   `yaml:"singular"`
			ShortNames []string `yaml:"shortNames"`
			Categories []string `yaml:"categories"`
		} `yaml:"names"`
		Scope    string `yaml:"scope"`
		Versions []struct {
			Name       string `yaml:"name"`
			Served     bool   `yaml:"served"`
			Storage    bool   `yaml:"storage"`
			Deprecated bool   `yaml:"deprecated"`
			Schema     struct {
				OpenAPIV3Schema *schema `yaml:"openAPIV3Schema"`
			} `yaml:"schema"`
		} `yaml:"versions"`
	} `yaml:"spec"`
}

// schema is the part of an OpenAPI v3 schema the reference shows.
type schema struct {
	Type                 string             `yaml:"type"`
	Format               string             `yaml:"format"`
	Description          string             `yaml:"description"`
	Properties           map[string]*schema `yaml:"properties"`
	Required             []string           `yaml:"required"`
	Items                *schema            `yaml:"items"`
	AdditionalProperties *schemaOrBool      `yaml:"additionalProperties"`
	Enum                 []any              `yaml:"enum"`
	Default              any                `yaml:"default"`
	IntOrString          bool               `yaml:"x-kubernetes-int-or-string"`
	PreserveUnknown      bool               `yaml:"x-kubernetes-preserve-unknown-fields"`
}

// schemaOrBool is additionalProperties, a schema or a bool.
type schemaOrBool struct {
	Schema *schema
}

func (s *schemaOrBool) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind == yaml.ScalarNode {
		return nil // true or false: no schema to show
	}
	s.Schema = &schema{}
	return n.Decode(s.Schema)
}

// CRDPages reads YAML documents and returns a reference page for each
// served version of each CustomResourceDefinition among them, in the order
// they appear. It skips
// documents of other kinds.
func CRDPages(r io.Reader) ([]CRDPage, error) {
	dec := yaml.NewDecoder(r)
	var pages []CRDPage
	for n := 1; ; n++ {
		var c crd
		err := dec.Decode(&c)
		if errors.Is(err, io.EOF) {
			return pages, nil
		}
		if err != nil {
			return nil, fmt.Errorf("document %d: %w", n, err)
		}
		if c.Kind != "CustomResourceDefinition" || !strings.HasPrefix(c.APIVersion, "apiextensions.k8s.io/") {
			continue
		}
		ps, err := crdPages(&c)
		if err != nil {
			return nil, fmt.Errorf("document %d: %w", n, err)
		}
		pages = append(pages, ps...)
	}
}

// crdPages returns a page for each served version of c that has a schema.
func crdPages(c *crd) ([]CRDPage, error) {
	names := c.Spec.Names
	if names.Kind == "" {
		return nil, errors.New("CustomResourceDefinition has no spec.names.kind")
	}
	name := strings.ToLower(names.Plural)
	if name == "" {
		name = strings.ToLower(names.Kind)
	}
	if !safeName(name) {
		return nil, fmt.Errorf("CustomResourceDefinition %s: the name %q cannot be a file name", names.Kind, name)
	}

	var versions []string
	for _, v := range c.Spec.Versions {
		var notes []string
		if v.Served {
			notes = append(notes, "served")
		}
		if v.Storage {
			notes = append(notes, "storage")
		}
		if v.Deprecated {
			notes = append(notes, "deprecated")
		}
		s := code(v.Name)
		if len(notes) > 0 {
			s += " (" + strings.Join(notes, ", ") + ")"
		}
		versions = append(versions, s)
	}

	var pages []CRDPage
	for _, v := range c.Spec.Versions {
		root := v.Schema.OpenAPIV3Schema
		if !v.Served || root == nil {
			continue
		}
		if !safeName(v.Name) {
			return nil, fmt.Errorf("CustomResourceDefinition %s: the version %q cannot be a directory name", names.Kind, v.Name)
		}
		desc := firstSentence(root.Description)
		if desc == "" {
			desc = fmt.Sprintf("Reference of the %s custom resource.", names.Kind)
		}

		var body strings.Builder
		if root.Description != "" {
			body.WriteString(escape(root.Description) + "\n\n")
		}
		body.WriteString("| | |\n| --- | --- |\n")
		row := func(k, v string) {
			if v != "" {
				fmt.Fprintf(&body, "| %s | %s |\n", k, v)
			}
		}
		row("API version", code(c.Spec.Group+"/"+v.Name))
		row("Kind", code(names.Kind))
		row("List kind", code(names.ListKind))
		row("Plural", code(names.Plural))
		row("Singular", code(names.Singular))
		row("Short names", codeList(names.ShortNames))
		row("Categories", codeList(names.Categories))
		row("Scope", c.Spec.Scope)
		row("Versions", strings.Join(versions, ", "))

		// Each field, spec and status among them, is a top-level heading,
		// so each is in the table of contents and has an anchor.
		var rows []fieldRow
		for _, top := range sortedKeys(root.Properties) {
			if top == "apiVersion" || top == "kind" || top == "metadata" {
				continue
			}
			addField(top, root.Properties[top], slices.Contains(root.Required, top), &rows)
		}
		for _, r := range rows {
			body.WriteString("\n")
			writeField(&body, r)
		}

		fm := map[string]any{
			"docsite":     true,
			"title":       names.Kind,
			"description": desc,
		}
		content, err := render(fm, body.String())
		if err != nil {
			return nil, err
		}
		pages = append(pages, CRDPage{
			Name:    v.Name + "/" + name + ".md",
			Kind:    names.Kind,
			Group:   c.Spec.Group,
			Version: v.Name,
			Content: content,
		})
	}
	return pages, nil
}

// safeName reports whether s can be one file or directory name.
func safeName(s string) bool {
	return s != "" && !strings.ContainsAny(s, `/\`) && !strings.Contains(s, "..")
}

// CRDIndexes returns the section pages that list the reference pages, by
// path: _index.md lists the versions, and <version>/_index.md lists the
// kinds of one version.
func CRDIndexes(pages []CRDPage) map[string][]byte {
	sorted := slices.Clone(pages)
	slices.SortFunc(sorted, func(a, b CRDPage) int {
		if c := strings.Compare(a.Version, b.Version); c != 0 {
			return c
		}
		if c := strings.Compare(a.Group, b.Group); c != 0 {
			return c
		}
		return strings.Compare(a.Kind, b.Kind)
	})
	byVersion := map[string][]CRDPage{}
	var versions []string
	for _, p := range sorted {
		if _, ok := byVersion[p.Version]; !ok {
			versions = append(versions, p.Version)
		}
		byVersion[p.Version] = append(byVersion[p.Version], p)
	}

	out := map[string][]byte{}
	var top strings.Builder
	top.WriteString("| Version | Kinds |\n| --- | --- |\n")
	for _, v := range versions {
		var kinds []string
		for _, p := range byVersion[v] {
			kinds = append(kinds, fmt.Sprintf("[%s](%s)", p.Kind, p.Name))
		}
		fmt.Fprintf(&top, "| [%s](%s/_index.md) | %s |\n", v, v, strings.Join(kinds, ", "))

		var body strings.Builder
		body.WriteString("| Kind | Group |\n| --- | --- |\n")
		for _, p := range byVersion[v] {
			fmt.Fprintf(&body, "| [%s](%s) | %s |\n", p.Kind, path.Base(p.Name), code(p.Group))
		}
		out[v+"/_index.md"] = section(v, fmt.Sprintf("The custom resources of API version %s.", v), body.String())
	}
	out["_index.md"] = section("Custom resources",
		"The reference of each custom resource, by API version, made from its CustomResourceDefinition.", top.String())
	return out
}

func section(title, description, body string) []byte {
	fm := map[string]any{
		"docsite":     true,
		"title":       title,
		"description": description,
	}
	content, _ := render(fm, body) // a map of strings always encodes
	return content
}

type fieldRow struct {
	path     string
	typ      string
	required bool
	desc     string
}

// flatten adds a row for each property of s, and for the properties below
// it, with dotted paths. An array item is [] and a map value is *.
func flatten(prefix string, s *schema, rows *[]fieldRow) {
	for _, name := range sortedKeys(s.Properties) {
		addField(prefix+"."+name, s.Properties[name], slices.Contains(s.Required, name), rows)
	}
}

func addField(p string, s *schema, required bool, rows *[]fieldRow) {
	*rows = append(*rows, fieldRow{path: p, typ: typeOf(s), required: required, desc: describe(s)})
	switch {
	case len(s.Properties) > 0:
		flatten(p, s, rows)
	case s.Items != nil && len(s.Items.Properties) > 0:
		flatten(p+"[]", s.Items, rows)
	case s.AdditionalProperties != nil && s.AdditionalProperties.Schema != nil && len(s.AdditionalProperties.Schema.Properties) > 0:
		flatten(p+".*", s.AdditionalProperties.Schema, rows)
	}
}

func typeOf(s *schema) string {
	if s == nil {
		return "any"
	}
	switch {
	case s.IntOrString:
		return "int or string"
	case s.Type == "array":
		return "[]" + typeOf(s.Items)
	case s.Type == "object" && s.AdditionalProperties != nil && s.AdditionalProperties.Schema != nil:
		return "map[string]" + typeOf(s.AdditionalProperties.Schema)
	case s.Type == "":
		return "any"
	case s.Format != "":
		return s.Type + " (" + s.Format + ")"
	}
	return s.Type
}

// describe is the description of a field, with its allowed values and its
// default.
func describe(s *schema) string {
	d := s.Description
	if len(s.Enum) > 0 {
		var vals []string
		for _, v := range s.Enum {
			vals = append(vals, code(literal(v)))
		}
		d = strings.TrimSpace(d + " One of: " + strings.Join(vals, ", ") + ".")
	}
	if s.Default != nil {
		d = strings.TrimSpace(d + " Default: " + code(literal(s.Default)) + ".")
	}
	return d
}

func literal(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

func code(s string) string {
	if s == "" {
		return ""
	}
	return "`" + s + "`"
}

func codeList(list []string) string {
	var out []string
	for _, s := range list {
		out = append(out, code(s))
	}
	return strings.Join(out, ", ")
}

// escape keeps text in angle brackets, such as <namespace>/<name>, from
// being read as HTML. Code spans are left as they are.
func escape(s string) string {
	var b strings.Builder
	for i, part := range splitCodeSpans(s) {
		if i%2 == 0 {
			part = strings.NewReplacer("<", "&lt;", ">", "&gt;").Replace(part)
		}
		b.WriteString(part)
	}
	return b.String()
}

// writeField writes one field as a top-level heading, so each field has an
// anchor a link can point to and an entry in the table of contents,
// followed by a line for each of its type, required and description.
func writeField(w *strings.Builder, r fieldRow) {
	req := "no"
	if r.required {
		req = "yes"
	}
	fmt.Fprintf(w, "## %s\n\n", code(r.path))
	fmt.Fprintf(w, "**Type:** %s\\\n", code(r.typ))
	fmt.Fprintf(w, "**Required:** %s", req)
	if d := oneLine(r.desc); d != "" {
		fmt.Fprintf(w, "\\\n**Description:** %s", d)
	}
	w.WriteString("\n")
}

// oneLine makes a description fit on one line of a list item.
func oneLine(s string) string {
	return whitespace.ReplaceAllString(strings.TrimSpace(escape(s)), " ")
}

// firstSentence is the first sentence of a description, on one line.
func firstSentence(s string) string {
	s = whitespace.ReplaceAllString(strings.TrimSpace(s), " ")
	if i := strings.Index(s, ". "); i >= 0 {
		return s[:i+1]
	}
	return s
}
