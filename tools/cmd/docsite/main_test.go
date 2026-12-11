package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// good is a source tree that keeps to the contract.
var good = filepath.Join("..", "..", "docsite", "testdata", "good")

// copyGood copies the good tree to a temporary directory and applies
// changes: a path with content writes the file, and a path with an empty
// content removes it.
func copyGood(t *testing.T, changes map[string]string) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(good, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(good, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	for p, c := range changes {
		full := filepath.Join(dst, filepath.FromSlash(p))
		if c == "" {
			if err := os.Remove(full); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dst
}

func TestCheckGood(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"check", "-repo", good, "-github", "example/good", "docs"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d, want 0; stderr:\n%s", code, stderr.String())
	}
	want := "docsite check: 5 pages and 2 other files publish from docs\n"
	if stdout.String() != want {
		t.Errorf("stdout %q, want %q", stdout.String(), want)
	}
}

func TestCheckBroken(t *testing.T) {
	tests := []struct {
		name    string
		changes map[string]string
		want    string
	}{
		{
			name:    "mark on the root README.md",
			changes: map[string]string{"README.md": "---\ndocsite: true\n---\n# Good\n"},
			want:    "README.md:2: the root README.md never publishes",
		},
		{
			name:    "mark on the root AGENTS.md",
			changes: map[string]string{"AGENTS.md": "---\ndocsite: true\n---\n# Agents\n"},
			want:    "AGENTS.md:2: the root AGENTS.md never publishes",
		},
		{
			name:    "page with no title",
			changes: map[string]string{"docs/tutorial/next.md": "No heading.\n"},
			want:    "docs/tutorial/next.md:1: no title in the front matter and no leading # heading",
		},
		{
			name:    "relative link to a missing page",
			changes: map[string]string{"docs/tutorial/next.md": "# Next\n\nSee [step two](step-two.md).\n"},
			want:    "docs/tutorial/next.md:3: link step-two.md: docs/tutorial/step-two.md does not exist",
		},
		{
			name:    "relative link to a repository file that is gone",
			changes: map[string]string{"main.go": ""},
			want:    "docs/_index.md:8: link ../main.go: main.go does not exist",
		},
		{
			name: "capability page without vendors",
			changes: map[string]string{"docs/capabilities/storage.md": "---\ntype: capabilities\ntitle: Storage\ngroup: platform\n" +
				"outcome: Volumes.\nplanned: true\ncomponents: []\nprojects: []\n---\n\n" +
				"## What it does\n\nx\n\n## How Holos delivers it\n\nx\n\n## Evidence\n\nx\n"},
			want: "docs/capabilities/storage.md:1: capability page has no vendors",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := copyGood(t, tt.changes)
			var stdout, stderr bytes.Buffer
			code := run([]string{"check", "-repo", repo, "-github", "example/good", "docs"}, &stdout, &stderr)
			if code != 1 {
				t.Errorf("exit %d, want 1", code)
			}
			if !strings.Contains(stderr.String(), tt.want) {
				t.Errorf("stderr lacks %q:\n%s", tt.want, stderr.String())
			}
		})
	}
}

func TestUsage(t *testing.T) {
	tests := [][]string{
		nil,
		{"nope"},
		{"check"},
		{"check", "-nope", "docs"},
		{"crd"},
	}
	for _, args := range tests {
		var stdout, stderr bytes.Buffer
		if code := run(args, &stdout, &stderr); code != 2 {
			t.Errorf("run(%q) = %d, want 2", args, code)
		}
	}
}

func TestCRD(t *testing.T) {
	out := t.TempDir()
	var stdout, stderr bytes.Buffer
	args := []string{"crd", "-index", "-out", filepath.Join(out, "docs"), filepath.Join("..", "..", "docsite", "testdata", "crd")}
	if code := run(args, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d; stderr:\n%s", code, stderr.String())
	}
	for _, name := range []string{"_index.md", "v1alpha1/_index.md", "v1alpha1/groupgrants.md", "v1alpha1/referencegrants.md"} {
		if _, err := os.Stat(filepath.Join(out, "docs", filepath.FromSlash(name))); err != nil {
			t.Error(err)
		}
	}
	// The pages keep to the contract.
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"check", "-repo", out, "-github", "example/crds", "docs"}, &stdout, &stderr); code != 0 {
		t.Fatalf("check of the CRD pages: exit %d; stderr:\n%s", code, stderr.String())
	}
	if want := "docsite check: 4 pages and 0 other files publish from docs\n"; stdout.String() != want {
		t.Errorf("stdout %q, want %q", stdout.String(), want)
	}
}

func TestCRDRemovesStalePages(t *testing.T) {
	out := t.TempDir()
	for _, name := range []string{"stale.md", "_index.md", "keep.txt", "v0/stale.md", "v1alpha1/stale.md"} {
		f := filepath.Join(out, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte("old"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var stdout, stderr bytes.Buffer
	manifest := filepath.Join("..", "..", "docsite", "testdata", "crd", "security.holos.run_referencegrants.yaml")
	if code := run([]string{"crd", "-out", out, manifest}, &stdout, &stderr); code != 0 {
		t.Fatalf("exit %d; stderr:\n%s", code, stderr.String())
	}
	var got []string
	err := filepath.WalkDir(out, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(out, p)
		if err != nil {
			return err
		}
		if p != out {
			got = append(got, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// The empty v0 directory is gone too.
	if want := []string{"keep.txt", "v1alpha1", "v1alpha1/referencegrants.md"}; strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("out has %v, want %v", got, want)
	}
}

func TestCheckDirs(t *testing.T) {
	tests := []struct{ arg, path, site string }{
		{".", ".", "/"},
		{"./", ".", "/"},
		{"docs", "docs", "/docs/"},
		{"doc/hugo/", "doc/hugo", "/doc/hugo/"},
	}
	for _, tt := range tests {
		d := checkDirs([]string{tt.arg})[0]
		if d.Path != tt.path || d.SitePath != tt.site {
			t.Errorf("checkDirs(%q) = %+v, want {%s %s}", tt.arg, d, tt.path, tt.site)
		}
	}
}
