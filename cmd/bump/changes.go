package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// fileChanges is the FileChanges input of the createCommitOnBranch
// mutation: the files to write, with their contents in base64, and the
// files to delete.
type fileChanges struct {
	Additions []fileAddition `json:"additions"`
	Deletions []fileDeletion `json:"deletions"`
}

type fileAddition struct {
	Path     string `json:"path"`
	Contents string `json:"contents"`
}

type fileDeletion struct {
	Path string `json:"path"`
}

// size is the number of bytes the additions hold, in base64.
func (c fileChanges) size() int {
	n := 0
	for _, a := range c.Additions {
		n += len(a.Contents)
	}
	return n
}

// workingTreeChanges returns the changes of the working tree in dir against
// HEAD below paths, untracked files included.
func workingTreeChanges(dir string, paths ...string) (fileChanges, error) {
	args := append([]string{"status", "--porcelain=v1", "-z", "--untracked-files=all", "--no-renames", "--"}, paths...)
	out, err := git(dir, args...)
	if err != nil {
		return fileChanges{}, err
	}
	changes, err := parseStatus(string(out))
	if err != nil {
		return fileChanges{}, err
	}
	for i, a := range changes.Additions {
		b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(a.Path)))
		if err != nil {
			return fileChanges{}, err
		}
		changes.Additions[i].Contents = base64.StdEncoding.EncodeToString(b)
	}
	return changes, nil
}

// parseStatus reads the output of git status --porcelain=v1 -z
// --no-renames, and returns the deleted files and the files to add, with
// no contents.
func parseStatus(out string) (fileChanges, error) {
	changes := fileChanges{Additions: []fileAddition{}, Deletions: []fileDeletion{}}
	for entry := range strings.SplitSeq(out, "\x00") {
		if entry == "" {
			continue
		}
		if len(entry) < 4 || entry[2] != ' ' {
			return fileChanges{}, fmt.Errorf("git status: unexpected entry %q", entry)
		}
		xy, path := entry[:2], entry[3:]
		if strings.Contains(xy, "T") {
			// A file that became a link, or the reverse, which a commit
			// through the API cannot make.
			return fileChanges{}, fmt.Errorf("git status: %s changed type", path)
		}
		if strings.Contains(xy, "D") {
			changes.Deletions = append(changes.Deletions, fileDeletion{Path: path})
		} else {
			changes.Additions = append(changes.Additions, fileAddition{Path: path})
		}
	}
	return changes, nil
}
