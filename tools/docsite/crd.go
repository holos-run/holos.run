package docsite

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// CRDPage is a reference page made from a CustomResourceDefinition.
type CRDPage struct {
	// Name is the file name of the page, such as "backends.md".
	Name string
	// Kind is the kind of the custom resource.
	Kind string
	// Group is the API group of the custom resource.
	Group   string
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
// CustomResourceDefinition among them, in the order they appear. It skips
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
		p, err := crdPage(&c)
		if err != nil {
			return nil, fmt.Errorf("document %d: %w", n, err)
		}
		pages = append(pages, p)
	}
}

func crdPage(c *crd) (CRDPage, error) {
	names := c.Spec.Names
	if names.Kind == "" {
		return CRDPage{}, errors.New("CustomResourceDefinition has no spec.names.kind")
	}
	name := strings.ToLower(names.Plural)
	if name == "" {
		name = strings.ToLower(names.Kind)
	}
	if strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") {
		return CRDPage{}, fmt.Errorf("CustomResourceDefinition %s: the name %q cannot be a file name", names.Kind, name)
	}
	p := CRDPage{Name: name + ".md", Kind: names.Kind, Group: c.Spec.Group}

	// The storage version, or the last served one, describes the resource.
	var root *schema
	for _, v := range c.Spec.Versions {
		if v.Served && v.Schema.OpenAPIV3Schema != nil && (root == nil || v.Storage) {
			root = v.Schema.OpenAPIV3Schema
		}
	}
	desc := ""
	if root != nil {
		desc = firstSentence(root.Description)
	}
	if desc == "" {
		desc = fmt.Sprintf("Reference of the %s custom resource.", names.Kind)
	}

	var body strings.Builder
	if root != nil && root.Description != "" {
		body.WriteString(escape(root.Description) + "\n\n")
	}
	body.WriteString("| | |\n| --- | --- |\n")
	row := func(k, v string) {
		if v != "" {
			fmt.Fprintf(&body, "| %s | %s |\n", k, v)
		}
	}
	row("Group", code(c.Spec.Group))
	row("Kind", code(names.Kind))
	row("List kind", code(names.ListKind))
	row("Plural", code(names.Plural))
	row("Singular", code(names.Singular))
	row("Short names", codeList(names.ShortNames))
	row("Categories", codeList(names.Categories))
	row("Scope", c.Spec.Scope)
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
	row("Versions", strings.Join(versions, ", "))

	for _, v := range c.Spec.Versions {
		if !v.Served || v.Schema.OpenAPIV3Schema == nil {
			continue
		}
		s := v.Schema.OpenAPIV3Schema
		fmt.Fprintf(&body, "\n## %s\n", v.Name)
		for _, top := range sortedKeys(s.Properties) {
			if top == "apiVersion" || top == "kind" || top == "metadata" {
				continue
			}
			prop := s.Properties[top]
			fmt.Fprintf(&body, "\n### %s\n\n", top)
			if prop.Description != "" {
				body.WriteString(escape(prop.Description) + "\n\n")
			}
			var rows []fieldRow
			if len(prop.Properties) > 0 {
				flatten(top, prop, &rows)
			} else {
				addField(top, prop, slices.Contains(s.Required, top), &rows)
			}
			if len(rows) == 0 {
				fmt.Fprintf(&body, "%s has no fields.\n", code(top))
				continue
			}
			for i, r := range rows {
				if i > 0 {
					body.WriteString("\n")
				}
				writeField(&body, r)
			}
		}
	}

	fm := map[string]any{
		"docsite":     true,
		"title":       names.Kind,
		"description": desc,
	}
	content, err := render(fm, body.String())
	if err != nil {
		return CRDPage{}, err
	}
	p.Content = content
	return p, nil
}

// CRDIndex returns a section page that lists the reference pages.
func CRDIndex(pages []CRDPage) []byte {
	sorted := slices.Clone(pages)
	slices.SortFunc(sorted, func(a, b CRDPage) int {
		if c := strings.Compare(a.Group, b.Group); c != 0 {
			return c
		}
		return strings.Compare(a.Kind, b.Kind)
	})
	var body strings.Builder
	body.WriteString("| Kind | Group |\n| --- | --- |\n")
	for _, p := range sorted {
		fmt.Fprintf(&body, "| [%s](%s) | %s |\n", p.Kind, p.Name, code(p.Group))
	}
	fm := map[string]any{
		"docsite":     true,
		"title":       "Custom resources",
		"description": "The reference of each custom resource, made from its CustomResourceDefinition.",
	}
	content, _ := render(fm, body.String()) // a map of strings always encodes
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

// writeField writes one field as a list item with a line for each of its
// name, type, required and description. The caller puts a blank line
// between items, which spaces them apart. A list keeps a long field path on
// one line, where a narrow table column breaks it at each character.
func writeField(w *strings.Builder, r fieldRow) {
	req := "no"
	if r.required {
		req = "yes"
	}
	fmt.Fprintf(w, "- **Field:** %s\\\n", code(r.path))
	fmt.Fprintf(w, "  **Type:** %s\\\n", code(r.typ))
	fmt.Fprintf(w, "  **Required:** %s", req)
	if d := oneLine(r.desc); d != "" {
		fmt.Fprintf(w, "\\\n  **Description:** %s", d)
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
