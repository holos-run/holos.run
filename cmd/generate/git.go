package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// git runs git with args in dir and returns its standard output, trimmed.
func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	// Fail rather than wait for a password a run cannot give.
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(stdout.String()), nil
}

// clone makes a shallow clone of url at tag in dir, and checks that the
// tag names commit, both in the clone and on the remote.
func clone(url, tag, commit, dir string) error {
	if _, err := git("", "clone", "--depth", "1", "--branch", tag, "--no-tags", "--quiet", url, dir); err != nil {
		return err
	}
	head, err := git(dir, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	if head != commit {
		return fmt.Errorf("tag %s of %s names commit %s, but the pin is %s", tag, url, head, commit)
	}
	remote, err := remoteCommit(url, tag)
	if err != nil {
		return err
	}
	if remote != commit {
		return fmt.Errorf("tag %s of %s names commit %s on the remote, but the pin is %s", tag, url, remote, commit)
	}
	return nil
}

// remoteCommit asks the remote which commit tag names. An annotated tag
// names the commit its peeled ref gives; a lightweight tag names it
// directly.
func remoteCommit(url, tag string) (string, error) {
	ref := "refs/tags/" + tag
	out, err := git("", "ls-remote", url, ref, ref+"^{}")
	if err != nil {
		return "", err
	}
	refs := map[string]string{}
	for line := range strings.SplitSeq(out, "\n") {
		hash, name, ok := strings.Cut(line, "\t")
		if ok {
			refs[name] = hash
		}
	}
	if c, ok := refs[ref+"^{}"]; ok {
		return c, nil
	}
	if c, ok := refs[ref]; ok {
		return c, nil
	}
	return "", fmt.Errorf("%s has no tag %s", url, tag)
}
