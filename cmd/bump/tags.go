package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// git runs git with args in dir and returns its standard output.
func git(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	// Fail rather than wait for a password a run cannot give.
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}

// remoteTags lists the tags of the repository at url, with the commit each
// names.
func remoteTags(url string) (map[string]string, error) {
	out, err := git("", "ls-remote", "--tags", url)
	if err != nil {
		return nil, err
	}
	return parseTags(string(out)), nil
}

// parseTags reads the output of git ls-remote --tags and returns the commit
// each tag names. An annotated tag names the commit its peeled ref, tag^{},
// gives; a lightweight tag names its own hash.
func parseTags(out string) map[string]string {
	direct := map[string]string{}
	peeled := map[string]string{}
	for line := range strings.SplitSeq(out, "\n") {
		hash, ref, ok := strings.Cut(strings.TrimSpace(line), "\t")
		if !ok {
			continue
		}
		name, ok := strings.CutPrefix(ref, "refs/tags/")
		if !ok {
			continue
		}
		if tag, ok := strings.CutSuffix(name, "^{}"); ok {
			peeled[tag] = hash
		} else {
			direct[name] = hash
		}
	}
	for tag, hash := range peeled {
		direct[tag] = hash
	}
	return direct
}

// release is a version vX.Y.Z with no prerelease or build suffix.
type release struct {
	major, minor, patch int
}

var releaseRE = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

// parseRelease parses tag as a release. It reports false for any other
// tag, a prerelease such as v1.2.3-rc.1 among them.
func parseRelease(tag string) (release, bool) {
	m := releaseRE.FindStringSubmatch(tag)
	if m == nil {
		return release{}, false
	}
	var r release
	var err error
	for i, p := range []*int{&r.major, &r.minor, &r.patch} {
		if *p, err = strconv.Atoi(m[i+1]); err != nil {
			return release{}, false
		}
	}
	return r, true
}

// compare returns -1, 0 or 1 as r is lower than, equal to or higher than o.
func (r release) compare(o release) int {
	for _, d := range []int{r.major - o.major, r.minor - o.minor, r.patch - o.patch} {
		switch {
		case d < 0:
			return -1
		case d > 0:
			return 1
		}
	}
	return 0
}

// newerRelease returns the highest release among tags that is higher than
// current, and false when there is none.
func newerRelease(tags map[string]string, current string) (string, bool) {
	cur, ok := parseRelease(current)
	if !ok {
		return "", false
	}
	best, bestTag := cur, ""
	for tag := range tags {
		if r, ok := parseRelease(tag); ok && r.compare(best) > 0 {
			best, bestTag = r, tag
		}
	}
	return bestTag, bestTag != ""
}

// checkPinned checks that the pinned tag still names the pinned commit. A
// tag that moved, or vanished, means the release the site publishes is not
// the one a person reviewed.
func checkPinned(tags map[string]string, tag, commit string) error {
	got, ok := tags[tag]
	if !ok {
		return fmt.Errorf("pinned tag %s is gone from the remote", tag)
	}
	if got != commit {
		return fmt.Errorf("pinned tag %s moved: it names %s, but the pin is %s", tag, got, commit)
	}
	return nil
}
