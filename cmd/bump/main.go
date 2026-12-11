// Command bump proposes a newer release of each source repository the site
// publishes. It never merges: a person reviews and merges each pull request.
//
// For each source in the pins file it lists the tags of the repository and
// takes the highest release vX.Y.Z, with no prerelease suffix, above the
// pinned tag. It first checks that the pinned tag still names the pinned
// commit, and fails the source if the tag moved. Then it writes the new tag
// and its commit into the pins file, runs cmd/generate for the source, and
// commits both on the branch bot/bump-<name> through GitHub's
// createCommitOnBranch mutation, which signs the commit. Last, it opens a
// pull request from that branch, or updates the one already open.
//
// A problem with one source fails that source alone; bump goes on with the
// rest and exits 1 at the end.
//
// It reads the token from GITHUB_TOKEN, and needs none with -dry-run, which
// prints what it would do and changes nothing. Run it at the repository
// root, with a clean sources.cue and site/content.
//
// Usage:
//
//	go run ./cmd/bump [-pins sources.cue] [-source name] [-repo holos-run/holos.run] [-dry-run] [-list]
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/holos-run/holos.run/internal/pins"
)

// baseBranch is the branch each pull request merges into.
const baseBranch = "main"

// contentDir is where cmd/generate writes the pages of each source.
const contentDir = "site/content"

func main() {
	var opts options
	flag.StringVar(&opts.pins, "pins", "sources.cue", "the pins file")
	flag.StringVar(&opts.source, "source", "", "bump this source alone, by name; all sources when empty")
	flag.StringVar(&opts.repo, "repo", "holos-run/holos.run", "the repository the pull requests go to, as owner/name")
	flag.StringVar(&opts.api, "api", "https://api.github.com", "the GitHub API root")
	flag.BoolVar(&opts.dryRun, "dry-run", false, "print what would change, and change nothing")
	flag.BoolVar(&opts.list, "list", false, "print the names of the sources as a JSON array, and exit")
	flag.Parse()
	if flag.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "bump: unexpected arguments: %v\n", flag.Args())
		os.Exit(2)
	}
	opts.token = os.Getenv("GITHUB_TOKEN")
	if err := run(context.Background(), opts, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "bump: %v\n", err)
		os.Exit(1)
	}
}

type options struct {
	pins   string
	source string
	repo   string
	api    string
	token  string
	dryRun bool
	list   bool
}

// run bumps the sources opts names, and writes a line a source to w.
func run(ctx context.Context, opts options, w io.Writer) error {
	srcs, err := pins.Load(opts.pins)
	if err != nil {
		return err
	}
	if opts.source != "" {
		var one []pins.Source
		for _, s := range srcs {
			if s.Name == opts.source {
				one = append(one, s)
			}
		}
		if len(one) == 0 {
			return fmt.Errorf("%s pins no source named %q", opts.pins, opts.source)
		}
		srcs = one
	}
	if opts.list {
		names := []string{}
		for _, s := range srcs {
			names = append(names, s.Name)
		}
		return json.NewEncoder(w).Encode(names)
	}

	var gh *client
	if !opts.dryRun {
		if opts.token == "" {
			return errors.New("GITHUB_TOKEN is not set; use -dry-run to run without one")
		}
		gh = &client{api: opts.api, token: opts.token, repo: opts.repo, http: &http.Client{Timeout: 2 * time.Minute}}
		if err := checkClean(opts.pins); err != nil {
			return err
		}
	}

	var failed []string
	for _, s := range srcs {
		msg, err := bump(ctx, opts, gh, s)
		if !opts.dryRun {
			// Leave the tree as it was for the next source, even on error.
			if rerr := restore(opts.pins); rerr != nil && err == nil {
				err = rerr
			}
		}
		if err != nil {
			failed = append(failed, s.Name)
			fmt.Fprintf(w, "- %s: FAILED: %v\n", s.Name, err)
			continue
		}
		fmt.Fprintf(w, "- %s: %s\n", s.Name, msg)
	}
	if len(failed) > 0 {
		return fmt.Errorf("%d of %d sources failed: %s", len(failed), len(srcs), strings.Join(failed, ", "))
	}
	return nil
}

// update is the change of one source from one release to a newer one.
type update struct {
	source    pins.Source
	newTag    string
	newCommit string
}

func (u update) branch() string { return "bot/bump-" + u.source.Name }

// marker names the update in the pull request body, so a later run can
// tell the pull request already proposes it.
func (u update) marker() string {
	return fmt.Sprintf("<!-- holos-run-bump %s %s -->", u.source.Name, u.newTag)
}

func (u update) title() string {
	return fmt.Sprintf("Bump %s to %s", u.source.Name, u.newTag)
}

func (u update) compareURL() string {
	return fmt.Sprintf("https://github.com/%s/compare/%s...%s", u.source.Repo, u.source.Tag, u.newTag)
}

// commitBody is the body of the commit message. The commit has no
// Signed-off-by trailer: the DCO check passes a pull request a bot opened.
func (u update) commitBody() string {
	return fmt.Sprintf("Pin %s at its release %s, commit %s, in place of %s, and\n"+
		"generate its pages.\n\n%s\n", u.source.Repo, u.newTag, u.newCommit, u.source.Tag, u.compareURL())
}

// body is the body of the pull request.
func (u update) body() string {
	s := u.source
	var b strings.Builder
	fmt.Fprintln(&b, u.marker())
	fmt.Fprintf(&b, "Bump the source **%s** ([%s](https://github.com/%s)) from `%s` to `%s`.\n\n", s.Name, s.Repo, s.Repo, s.Tag, u.newTag)
	fmt.Fprintf(&b, "| | Tag | Commit |\n| --- | --- | --- |\n")
	fmt.Fprintf(&b, "| Old | `%s` | `%s` |\n", s.Tag, s.Commit)
	fmt.Fprintf(&b, "| New | `%s` | `%s` |\n\n", u.newTag, u.newCommit)
	fmt.Fprintf(&b, "Changes: %s\n\n", u.compareURL())
	fmt.Fprintf(&b, "The bump workflow wrote the new pin into `sources.cue` and ran `go run ./cmd/generate -source %s`, "+
		"which rewrote the pages of the source under `%s`. Review the pages and the preview, then merge. "+
		"The workflow never merges.\n", s.Name, contentDir)
	return b.String()
}

// bump proposes the newest release of s, and returns a line saying what it
// did.
func bump(ctx context.Context, opts options, gh *client, s pins.Source) (string, error) {
	tags, err := remoteTags("https://github.com/" + s.Repo)
	if err != nil {
		return "", err
	}
	if err := checkPinned(tags, s.Tag, s.Commit); err != nil {
		return "", err
	}
	newTag, ok := newerRelease(tags, s.Tag)
	if !ok {
		return fmt.Sprintf("up to date at %s", s.Tag), nil
	}
	u := update{source: s, newTag: newTag, newCommit: tags[newTag]}

	raw, err := os.ReadFile(opts.pins)
	if err != nil {
		return "", err
	}
	edited, err := setPin(opts.pins, raw, s.Name, u.newTag, u.newCommit)
	if err != nil {
		return "", err
	}
	if opts.dryRun {
		return fmt.Sprintf("would bump %s to %s (%s), regenerate %s, commit on %s and open or update the pull request %q; %s",
			s.Tag, u.newTag, u.newCommit, contentDir, u.branch(), u.title(), u.compareURL()), nil
	}

	head, err := gh.branchHead(ctx, baseBranch)
	if err != nil {
		return "", err
	}
	pr, err := gh.openPull(ctx, u.branch())
	if err != nil {
		return "", err
	}
	if pr != nil && strings.Contains(pr.Body, u.marker()) {
		current, err := upToDate(ctx, gh, u.branch(), head)
		if err != nil {
			return "", err
		}
		if current {
			return fmt.Sprintf("%s already proposes %s", pr.HTMLURL, u.newTag), nil
		}
	}

	if err := os.WriteFile(opts.pins, edited, 0o644); err != nil {
		return "", err
	}
	cmd := exec.CommandContext(ctx, "go", "run", "./cmd/generate", "-pins", opts.pins, "-out", contentDir, "-source", s.Name)
	// The generator clones public repositories, and needs no token.
	cmd.Env = withoutTokens(os.Environ())
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("generate: %w", err)
	}
	changes, err := workingTreeChanges(".", opts.pins, contentDir)
	if err != nil {
		return "", err
	}
	oid, err := gh.publishCommit(ctx, u.branch(), head, u.title(), u.commitBody(), changes)
	if err != nil {
		return "", fmt.Errorf("commit %d additions and %d deletions (%d KiB in base64): %w",
			len(changes.Additions), len(changes.Deletions), changes.size()/1024, err)
	}
	verb := "updated"
	if pr == nil {
		verb = "opened"
		pr, err = gh.createPull(ctx, u.branch(), baseBranch, u.title(), u.body())
	} else {
		pr, err = gh.updatePull(ctx, pr.Number, u.title(), u.body())
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s %s: %s to %s, commit %s (%d files written, %d deleted, %d KiB)",
		verb, pr.HTMLURL, s.Tag, u.newTag, oid, len(changes.Additions), len(changes.Deletions), changes.size()/1024), nil
}

// withoutTokens returns env without the GitHub tokens, so a child
// process does not get the App's token.
func withoutTokens(env []string) []string {
	var out []string
	for _, kv := range env {
		name, _, _ := strings.Cut(kv, "=")
		if name == "GITHUB_TOKEN" || name == "GH_TOKEN" {
			continue
		}
		out = append(out, kv)
	}
	return out
}

// upToDate reports whether branch holds one commit on top of head, the
// head of the base branch. A branch made from an older base is made again.
func upToDate(ctx context.Context, gh *client, branch, head string) (bool, error) {
	sha, err := gh.branchHead(ctx, branch)
	if errors.Is(err, errNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	parents, err := gh.parents(ctx, sha)
	if err != nil {
		return false, err
	}
	return len(parents) == 1 && parents[0] == head, nil
}

// checkClean fails when the pins file or the content directory has a
// change: bump restores both after each source, which would lose it.
func checkClean(pinsPath string) error {
	changes, err := workingTreeChanges(".", pinsPath, contentDir)
	if err != nil {
		return err
	}
	if n := len(changes.Additions) + len(changes.Deletions); n > 0 {
		return fmt.Errorf("%s or %s has %d changed files; commit or stash them first", pinsPath, contentDir, n)
	}
	return nil
}

// restore puts the pins file and the content directory back as HEAD has
// them.
func restore(pinsPath string) error {
	if _, err := git(".", "checkout", "HEAD", "--", pinsPath, contentDir); err != nil {
		return err
	}
	_, err := git(".", "clean", "-fdq", "--", contentDir)
	return err
}
