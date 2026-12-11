package docsite

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "write the golden files in testdata/crd")

func TestCRDPages(t *testing.T) {
	tests := []struct {
		manifest string
		golden   []string
	}{
		{"authenticator.holos.run_groupgrants.yaml", []string{"groupgrants.md"}},
		{"security.holos.run_referencegrants.yaml", []string{"referencegrants.md"}},
	}
	for _, tt := range tests {
		t.Run(tt.manifest, func(t *testing.T) {
			f, err := os.Open(filepath.Join("testdata", "crd", tt.manifest))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			pages, err := CRDPages(f)
			if err != nil {
				t.Fatal(err)
			}
			if len(pages) != len(tt.golden) {
				t.Fatalf("got %d pages, want %d", len(pages), len(tt.golden))
			}
			for i, p := range pages {
				if p.Name != tt.golden[i] {
					t.Errorf("page %d is %s, want %s", i, p.Name, tt.golden[i])
				}
				golden := filepath.Join("testdata", "crd", tt.golden[i]+".golden")
				if *update {
					if err := os.WriteFile(golden, p.Content, 0o644); err != nil {
						t.Fatal(err)
					}
					continue
				}
				want, err := os.ReadFile(golden)
				if err != nil {
					t.Fatalf("%v (run go test -update)", err)
				}
				if string(p.Content) != string(want) {
					t.Errorf("%s differs from %s (run go test -update and read the diff):\n%s", p.Name, golden, p.Content)
				}
			}
		})
	}
}

func TestCRDPagesMultiDocument(t *testing.T) {
	in := `apiVersion: v1
kind: ConfigMap
metadata:
  name: skipped
---
apiVersion: apiextensions.k8s.io/v1
kind: CustomResourceDefinition
spec:
  group: example.com
  names:
    kind: Widget
  scope: Cluster
  versions:
  - name: v1
    served: true
    storage: true
    schema:
      openAPIV3Schema:
        type: object
        properties:
          spec:
            type: object
            required: [size]
            properties:
              size:
                type: integer
                default: 3
              mode:
                type: string
                enum: [fast, slow]
              labels:
                type: object
                additionalProperties:
                  type: string
              port:
                x-kubernetes-int-or-string: true
              parts:
                type: array
                items:
                  type: object
                  properties:
                    name:
                      type: string
                      description: The <name> of a | part.
  - name: v0
    served: false
    storage: false
`
	pages, err := CRDPages(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 1 || pages[0].Name != "widget.md" {
		t.Fatalf("got %+v, want one page, widget.md", pages)
	}
	body := string(pages[0].Content)
	for _, want := range []string{
		"description: Reference of the Widget custom resource.\n",
		"docsite: true\n",
		"title: Widget\n",
		"| Scope | Cluster |",
		"| Versions | `v1` (served, storage), `v0` |",
		"- **Field:** `spec.size`\\\n  **Type:** `integer`\\\n  **Required:** yes\\\n  **Description:** Default: `3`.\n",
		"- **Field:** `spec.mode`\\\n  **Type:** `string`\\\n  **Required:** no\\\n  **Description:** One of: `fast`, `slow`.\n",
		"- **Field:** `spec.labels`\\\n  **Type:** `map[string]string`\\\n  **Required:** no\n",
		"- **Field:** `spec.port`\\\n  **Type:** `int or string`\\\n  **Required:** no\n",
		"- **Field:** `spec.parts`\\\n  **Type:** `[]object`\\\n  **Required:** no\n",
		"- **Field:** `spec.parts[].name`\\\n  **Type:** `string`\\\n  **Required:** no\\\n  **Description:** The &lt;name&gt; of a | part.\n",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("want %q in:\n%s", want, body)
		}
	}
	if strings.Contains(body, "## v0") {
		t.Errorf("a version that is not served has a section:\n%s", body)
	}
}

func TestCRDIndex(t *testing.T) {
	got := string(CRDIndex([]CRDPage{
		{Name: "b.md", Kind: "B", Group: "z.example.com"},
		{Name: "a.md", Kind: "A", Group: "a.example.com"},
	}))
	want := "| [A](a.md) | `a.example.com` |\n| [B](b.md) | `z.example.com` |\n"
	if !strings.Contains(got, want) || !strings.Contains(got, "title: Custom resources") {
		t.Errorf("index:\n%s\nwant rows:\n%s", got, want)
	}
}

func TestCRDPagesBadName(t *testing.T) {
	for _, plural := range []string{"../x", "a/b", `a\b`} {
		in := "apiVersion: apiextensions.k8s.io/v1\nkind: CustomResourceDefinition\nspec:\n  names:\n    kind: X\n    plural: '" + plural + "'\n"
		if _, err := CRDPages(strings.NewReader(in)); err == nil || !strings.Contains(err.Error(), "cannot be a file name") {
			t.Errorf("plural %q: got %v, want an error", plural, err)
		}
	}
}
