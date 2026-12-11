package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/holos-run/holos.run/internal/pins"
)

const (
	c1 = "1111111111111111111111111111111111111111"
	c2 = "2222222222222222222222222222222222222222"
	c3 = "3333333333333333333333333333333333333333"
)

func TestParseTags(t *testing.T) {
	out := c1 + "\trefs/tags/v1.0.0\n" + // annotated: the tag object
		c2 + "\trefs/tags/v1.0.0^{}\n" + // and the commit it names
		c3 + "\trefs/tags/v1.1.0\n" + // lightweight
		c1 + "\trefs/heads/main\n"
	got := parseTags(out)
	want := map[string]string{"v1.0.0": c2, "v1.1.0": c3}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for tag, commit := range want {
		if got[tag] != commit {
			t.Errorf("tag %s names %s, want %s", tag, got[tag], commit)
		}
	}
}

func TestNewerRelease(t *testing.T) {
	tests := []struct {
		name    string
		tags    []string
		current string
		want    string // empty when none is newer
	}{
		{name: "patch", tags: []string{"v1.2.3", "v1.2.4"}, current: "v1.2.3", want: "v1.2.4"},
		{name: "highest of several", tags: []string{"v1.2.4", "v2.0.0", "v1.3.0"}, current: "v1.2.3", want: "v2.0.0"},
		{name: "minor 10 above 9", tags: []string{"v1.9.0", "v1.10.0", "v1.2.0"}, current: "v1.9.0", want: "v1.10.0"},
		{name: "patch 10 above 9", tags: []string{"v0.1.9", "v0.1.10"}, current: "v0.1.2", want: "v0.1.10"},
		{name: "prerelease skipped", tags: []string{"v1.2.3", "v1.3.0-rc.1", "v2.0.0-alpha"}, current: "v1.2.3"},
		{name: "prerelease skipped beside a release", tags: []string{"v1.3.0-rc.1", "v1.2.4"}, current: "v1.2.3", want: "v1.2.4"},
		{name: "non-semver skipped", tags: []string{"latest", "1.5.0", "v1.5", "v01.5.0", "tools/v1.5.0", "v1.5.0+build"}, current: "v1.2.3"},
		{name: "older only", tags: []string{"v1.0.0", "v1.2.2"}, current: "v1.2.3"},
		{name: "same", tags: []string{"v1.2.3"}, current: "v1.2.3"},
		{name: "no tags", current: "v1.2.3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tags := map[string]string{}
			for _, tag := range tt.tags {
				tags[tag] = c1
			}
			got, ok := newerRelease(tags, tt.current)
			if got != tt.want || ok != (tt.want != "") {
				t.Errorf("newerRelease(%v, %s) = %q, %v, want %q", tt.tags, tt.current, got, ok, tt.want)
			}
		})
	}
}

func TestCheckPinned(t *testing.T) {
	tags := map[string]string{"v1.0.0": c1}
	tests := []struct {
		name   string
		tag    string
		commit string
		err    string
	}{
		{name: "in place", tag: "v1.0.0", commit: c1},
		{name: "moved", tag: "v1.0.0", commit: c2, err: "moved"},
		{name: "gone", tag: "v0.9.0", commit: c1, err: "gone"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkPinned(tags, tt.tag, tt.commit)
			if tt.err == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.err) {
				t.Fatalf("err = %v, want one naming %q", err, tt.err)
			}
		})
	}
}

func TestSetPin(t *testing.T) {
	raw, err := os.ReadFile("../../sources.cue")
	if err != nil {
		t.Fatal(err)
	}
	srcs, err := pins.Parse("sources.cue", raw)
	if err != nil {
		t.Fatal(err)
	}

	// The same values leave the file as it is, byte for byte.
	for _, s := range srcs {
		got, err := setPin("sources.cue", raw, s.Name, s.Tag, s.Commit)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != string(raw) {
			t.Errorf("%s: setPin with the pinned values changed the file:\n%s", s.Name, got)
		}
	}

	tests := []struct {
		name   string
		source string
		tag    string
		commit string
		err    string
	}{
		{name: "identifier label", source: "holos", tag: "v9.8.7", commit: c3},
		{name: "quoted label", source: "secrets-manager", tag: "v9.8.7", commit: c3},
		{name: "no such source", source: "widgets", tag: "v9.8.7", commit: c3, err: "widgets"},
		{name: "prerelease", source: "holos", tag: "v9.8.7-rc.1", commit: c3, err: "tag"},
		{name: "short commit", source: "holos", tag: "v9.8.7", commit: "abc", err: "commit"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := setPin("sources.cue", raw, tt.source, tt.tag, tt.commit)
			if tt.err != "" {
				if err == nil || !strings.Contains(err.Error(), tt.err) {
					t.Fatalf("err = %v, want one naming %q", err, tt.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			// Exactly two lines change: the tag and the commit.
			before, after := strings.Split(string(raw), "\n"), strings.Split(string(got), "\n")
			if len(before) != len(after) {
				t.Fatalf("line count changed from %d to %d", len(before), len(after))
			}
			var changed []string
			for i := range before {
				if before[i] != after[i] {
					changed = append(changed, strings.TrimSpace(after[i]))
				}
			}
			want := []string{`tag:    "` + tt.tag + `"`, `commit: "` + tt.commit + `"`}
			if !slices.Equal(changed, want) {
				t.Errorf("changed lines %q, want %q", changed, want)
			}
			srcs, err := pins.Parse("sources.cue", got)
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range srcs {
				if s.Name == tt.source && (s.Tag != tt.tag || s.Commit != tt.commit) {
					t.Errorf("%s pins %s %s, want %s %s", s.Name, s.Tag, s.Commit, tt.tag, tt.commit)
				}
			}
		})
	}
}

func testUpdate() update {
	return update{
		source:    pins.Source{Name: "holos", Repo: "holos-run/holos", Tag: "v0.108.2", Commit: c1},
		newTag:    "v0.109.0",
		newCommit: c2,
	}
}

func TestBody(t *testing.T) {
	u := testUpdate()
	want := "<!-- holos-run-bump holos v0.109.0 -->\n" +
		"Bump the source **holos** ([holos-run/holos](https://github.com/holos-run/holos)) from `v0.108.2` to `v0.109.0`.\n\n" +
		"| | Tag | Commit |\n| --- | --- | --- |\n" +
		"| Old | `v0.108.2` | `" + c1 + "` |\n" +
		"| New | `v0.109.0` | `" + c2 + "` |\n\n" +
		"Changes: https://github.com/holos-run/holos/compare/v0.108.2...v0.109.0\n\n" +
		"The bump workflow wrote the new pin into `sources.cue` and ran `go run ./cmd/generate -source holos`, " +
		"which rewrote the pages of the source under `site/content`. Review the pages and the preview, then merge. " +
		"The workflow never merges.\n"
	if got := u.body(); got != want {
		t.Errorf("body:\n%s\nwant:\n%s", got, want)
	}
	if got, want := u.title(), "Bump holos to v0.109.0"; got != want {
		t.Errorf("title = %q, want %q", got, want)
	}
	if got, want := u.branch(), "bot/bump-holos"; got != want {
		t.Errorf("branch = %q, want %q", got, want)
	}
}

func TestParseStatus(t *testing.T) {
	out := " M sources.cue\x00?? site/content/docs/x/new page.md\x00 D site/content/docs/x/old.md\x00D  site/content/docs/x/staged.md\x00A  site/content/docs/x/added.md\x00"
	got, err := parseStatus(out)
	if err != nil {
		t.Fatal(err)
	}
	wantAdd := []string{"sources.cue", "site/content/docs/x/new page.md", "site/content/docs/x/added.md"}
	wantDel := []string{"site/content/docs/x/old.md", "site/content/docs/x/staged.md"}
	var add, del []string
	for _, a := range got.Additions {
		add = append(add, a.Path)
	}
	for _, d := range got.Deletions {
		del = append(del, d.Path)
	}
	if !slices.Equal(add, wantAdd) || !slices.Equal(del, wantDel) {
		t.Errorf("additions %q, deletions %q; want %q, %q", add, del, wantAdd, wantDel)
	}
	if _, err := parseStatus("bad"); err == nil {
		t.Error("parseStatus accepted a malformed entry")
	}
}

// gitRepo makes a repository with one commit of files, and returns its
// directory.
func gitRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_AUTHOR_NAME", "Test")
	t.Setenv("GIT_AUTHOR_EMAIL", "test@example.com")
	t.Setenv("GIT_COMMITTER_NAME", "Test")
	t.Setenv("GIT_COMMITTER_EMAIL", "test@example.com")
	dir := t.TempDir()
	writeFiles(t, dir, files)
	for _, args := range [][]string{{"init", "--quiet"}, {"add", "--all"}, {"commit", "--quiet", "-m", "init"}} {
		if _, err := git(dir, args...); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// The commit request carries the working tree's changes below the paths
// given, untracked files included, and nothing else.
func TestCreateCommit(t *testing.T) {
	dir := gitRepo(t, map[string]string{
		"sources.cue":               "old pins\n",
		"site/content/docs/a.md":    "a\n",
		"site/content/docs/gone.md": "gone\n",
		"README.md":                 "readme\n",
	})
	writeFiles(t, dir, map[string]string{
		"sources.cue":                "new pins\n",
		"site/content/docs/new/b.md": "b\n",
		"README.md":                  "outside the paths\n",
	})
	if err := os.Remove(filepath.Join(dir, "site/content/docs/gone.md")); err != nil {
		t.Fatal(err)
	}
	changes, err := workingTreeChanges(dir, "sources.cue", "site/content")
	if err != nil {
		t.Fatal(err)
	}

	var got struct {
		Query     string `json:"query"`
		Variables struct {
			Input commitInput `json:"input"`
		} `json:"variables"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/graphql" {
			t.Errorf("request %s %s, want POST /graphql", r.Method, r.URL.Path)
		}
		if a := r.Header.Get("Authorization"); a != "Bearer secret" {
			t.Errorf("Authorization = %q", a)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		w.Write([]byte(`{"data":{"createCommitOnBranch":{"commit":{"oid":"` + c3 + `"}}}}`))
	}))
	defer srv.Close()

	gh := &client{api: srv.URL, token: "secret", repo: "holos-run/holos.run", http: srv.Client()}
	u := testUpdate()
	oid, err := gh.createCommit(context.Background(), u.branch(), c1, u.title(), u.commitBody(), changes)
	if err != nil {
		t.Fatal(err)
	}
	if oid != c3 {
		t.Errorf("oid = %s, want %s", oid, c3)
	}
	if !strings.Contains(got.Query, "createCommitOnBranch(input: $input)") {
		t.Errorf("query %q is not the createCommitOnBranch mutation", got.Query)
	}
	in := got.Variables.Input
	if in.Branch.RepositoryNameWithOwner != "holos-run/holos.run" || in.Branch.BranchName != "bot/bump-holos" {
		t.Errorf("branch = %+v", in.Branch)
	}
	if in.ExpectedHeadOid != c1 {
		t.Errorf("expectedHeadOid = %s, want %s", in.ExpectedHeadOid, c1)
	}
	if in.Message.Headline != "Bump holos to v0.109.0" || !strings.Contains(in.Message.Body, u.compareURL()) {
		t.Errorf("message = %+v", in.Message)
	}
	additions := map[string]string{}
	for _, a := range in.FileChanges.Additions {
		b, err := base64.StdEncoding.DecodeString(a.Contents)
		if err != nil {
			t.Fatalf("%s: %v", a.Path, err)
		}
		additions[a.Path] = string(b)
	}
	wantAdd := map[string]string{"sources.cue": "new pins\n", "site/content/docs/new/b.md": "b\n"}
	if len(additions) != len(wantAdd) {
		t.Errorf("additions %v, want %v", additions, wantAdd)
	}
	for p, c := range wantAdd {
		if additions[p] != c {
			t.Errorf("addition %s = %q, want %q", p, additions[p], c)
		}
	}
	if len(in.FileChanges.Deletions) != 1 || in.FileChanges.Deletions[0].Path != "site/content/docs/gone.md" {
		t.Errorf("deletions = %+v, want site/content/docs/gone.md", in.FileChanges.Deletions)
	}
}

func TestCreateCommitErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":null,"errors":[{"message":"Expected branch to point to \"x\""}]}`))
	}))
	defer srv.Close()
	gh := &client{api: srv.URL, token: "secret", repo: "holos-run/holos.run", http: srv.Client()}
	_, err := gh.createCommit(context.Background(), "bot/bump-holos", c1, "h", "", fileChanges{})
	if err == nil || !strings.Contains(err.Error(), "Expected branch") {
		t.Fatalf("err = %v, want the GraphQL error", err)
	}
}

// openPull asks for the open pull request whose head is the bot's branch in
// the repository itself, not a fork.
func TestOpenPull(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/holos-run/holos.run/pulls" {
			t.Errorf("path = %s", r.URL.Path)
		}
		q := r.URL.Query()
		if q.Get("head") != "holos-run:bot/bump-holos" || q.Get("state") != "open" {
			t.Errorf("query = %s", r.URL.RawQuery)
		}
		w.Write([]byte(`[{"number":7,"html_url":"https://github.com/holos-run/holos.run/pull/7","body":"b"}]`))
	}))
	defer srv.Close()
	gh := &client{api: srv.URL, token: "secret", repo: "holos-run/holos.run", http: srv.Client()}
	pr, err := gh.openPull(context.Background(), "bot/bump-holos")
	if err != nil {
		t.Fatal(err)
	}
	if pr == nil || pr.Number != 7 {
		t.Fatalf("pull = %+v, want number 7", pr)
	}
}

func TestParseStatusTypeChange(t *testing.T) {
	_, err := parseStatus(" T site/content/docs/x/link.md\x00")
	if err == nil || !strings.Contains(err.Error(), "site/content/docs/x/link.md") {
		t.Fatalf("err = %v, want one naming the file", err)
	}
}

func TestWithoutTokens(t *testing.T) {
	got := withoutTokens([]string{"PATH=/bin", "GITHUB_TOKEN=a", "GH_TOKEN=b", "GITHUB_TOKENS=c", "HOME=/h"})
	want := []string{"PATH=/bin", "GITHUB_TOKENS=c", "HOME=/h"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

// fakeRefs is a GitHub that holds branches and answers the requests
// publishCommit makes, failing createCommitOnBranch when fail is set.
type fakeRefs struct {
	t        *testing.T
	branches map[string]string
	fail     bool
	requests []string
}

func (f *fakeRefs) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.requests = append(f.requests, r.Method+" "+r.URL.Path)
	const refs = "/repos/holos-run/holos.run/git/refs"
	var in map[string]any
	if r.Body != nil {
		json.NewDecoder(r.Body).Decode(&in)
	}
	switch {
	case r.URL.Path == "/graphql":
		if f.fail {
			w.Write([]byte(`{"errors":[{"message":"boom"}]}`))
			return
		}
		branch := in["variables"].(map[string]any)["input"].(map[string]any)["branch"].(map[string]any)["branchName"].(string)
		f.branches[branch] = c3
		w.Write([]byte(`{"data":{"createCommitOnBranch":{"commit":{"oid":"` + c3 + `"}}}}`))
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/repos/holos-run/holos.run/git/ref/heads/"):
		sha, ok := f.branches[strings.TrimPrefix(r.URL.Path, "/repos/holos-run/holos.run/git/ref/heads/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"object": map[string]string{"sha": sha}})
	case r.Method == http.MethodPost && r.URL.Path == refs:
		f.branches[strings.TrimPrefix(in["ref"].(string), "refs/heads/")] = in["sha"].(string)
		w.WriteHeader(http.StatusCreated)
	case r.Method == http.MethodPatch && strings.HasPrefix(r.URL.Path, refs+"/heads/"):
		f.branches[strings.TrimPrefix(r.URL.Path, refs+"/heads/")] = in["sha"].(string)
	case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, refs+"/heads/"):
		delete(f.branches, strings.TrimPrefix(r.URL.Path, refs+"/heads/"))
		w.WriteHeader(http.StatusNoContent)
	default:
		f.t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		http.Error(w, "unexpected", http.StatusBadRequest)
	}
}

// publishCommit moves the pull request's branch only once the commit
// exists, and leaves no scratch branch behind.
func TestPublishCommit(t *testing.T) {
	tests := []struct {
		name string
		fail bool
		want map[string]string
	}{
		{name: "commit made", want: map[string]string{"main": c1, "bot/bump-holos": c3}},
		{name: "commit failed", fail: true, want: map[string]string{"main": c1, "bot/bump-holos": c2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeRefs{t: t, fail: tt.fail, branches: map[string]string{"main": c1, "bot/bump-holos": c2}}
			srv := httptest.NewServer(f)
			defer srv.Close()
			gh := &client{api: srv.URL, token: "secret", repo: "holos-run/holos.run", http: srv.Client()}
			oid, err := gh.publishCommit(context.Background(), "bot/bump-holos", c1, "h", "b", fileChanges{})
			if tt.fail != (err != nil) {
				t.Fatalf("err = %v, want failure %v", err, tt.fail)
			}
			if !tt.fail && oid != c3 {
				t.Errorf("oid = %s, want %s", oid, c3)
			}
			if len(f.branches) != len(tt.want) {
				t.Errorf("branches %v, want %v", f.branches, tt.want)
			}
			for b, sha := range tt.want {
				if f.branches[b] != sha {
					t.Errorf("branch %s at %s, want %s (requests %q)", b, f.branches[b], sha, f.requests)
				}
			}
		})
	}
}
