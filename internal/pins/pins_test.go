package pins

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	const commit = "0123456789abcdef0123456789abcdef01234567"
	tests := []struct {
		name string
		pins string
		want []Source
		err  string
	}{
		{
			name: "empty",
			pins: "package sources\n\nsources: {}\n",
		},
		{
			name: "two sources",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}]}
sources: holos: {repo: "holos-run/holos", tag: "v0.108.1", commit: "` + commit + `", docs: [{path: "doc/hugo"}, {path: "docs", sub: "dev"}]}
`,
			want: []Source{
				{Name: "distro", Repo: "holos-run/distro", Tag: "v1.2.3", Commit: commit, Docs: []Docs{{Path: "docs"}}},
				{Name: "holos", Repo: "holos-run/holos", Tag: "v0.108.1", Commit: commit, Docs: []Docs{{Path: "doc/hugo"}, {Path: "docs", Sub: "dev"}}},
			},
		},
		{
			name: "prerelease",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3-rc.1", commit: "` + commit + `", docs: [{path: "docs"}]}
`,
			err: "tag",
		},
		{
			name: "short commit",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3", commit: "0123abc", docs: [{path: "docs"}]}
`,
			err: "commit",
		},
		{
			name: "no docs",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3", commit: "` + commit + `", docs: []}
`,
			err: "docs",
		},
		{
			name: "docs path leaves the repository",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "../docs"}]}
`,
			err: "path",
		},
		{
			name: "two docs directories at one path",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}, {path: "doc"}]}
`,
			err: "/docs/distro/",
		},
		{
			name: "two sources pin one repository",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}]}
sources: distro2: {repo: "holos-run/distro", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}]}
`,
			err: "both pin holos-run/distro",
		},
		{
			name: "name of a company page",
			pins: `package sources
sources: contract: {repo: "holos-run/contract", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}]}
`,
			err: "contract",
		},
		{
			name: "repo with dots",
			pins: `package sources
sources: distro: {repo: "holos-run/..", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}]}
`,
			err: "repo",
		},
		{
			name: "repo with a path",
			pins: `package sources
sources: distro: {repo: "holos-run/distro/../x", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}]}
`,
			err: "repo",
		},
		{
			name: "repo with dots inside",
			pins: `package sources
sources: distro: {repo: "holos-run/a..b", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}]}
`,
			err: "repo",
		},
		{
			name: "unknown field",
			pins: `package sources
sources: distro: {repo: "holos-run/distro", tag: "v1.2.3", commit: "` + commit + `", docs: [{path: "docs"}], branch: "main"}
`,
			err: "branch",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "sources.cue")
			if err := os.WriteFile(p, []byte(tt.pins), 0o644); err != nil {
				t.Fatal(err)
			}
			got, err := Load(p)
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("err = %v, want one naming %q", err, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !slices.EqualFunc(got, tt.want, func(a, b Source) bool {
				return a.Name == b.Name && a.Repo == b.Repo && a.Tag == b.Tag && a.Commit == b.Commit && slices.Equal(a.Docs, b.Docs)
			}) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

// The pins file of the repository loads.
func TestRepositoryPins(t *testing.T) {
	if _, err := Load("../../sources.cue"); err != nil {
		t.Fatal(err)
	}
}
