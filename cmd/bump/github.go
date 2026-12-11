package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// client calls the GitHub REST and GraphQL APIs for one repository.
type client struct {
	api   string // the API root, such as https://api.github.com
	token string
	repo  string // owner/name
	http  *http.Client
}

// errNotFound is the error of a request GitHub answers with 404.
var errNotFound = errors.New("not found")

// do sends a request with the JSON of in as its body, when in is not nil,
// and decodes the JSON answer into out, when out is not nil.
func (c *client) do(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimSuffix(c.api, "/")+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("%s %s: %w", method, path, errNotFound)
	}
	if resp.StatusCode/100 != 2 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("%s %s: %s: %s", method, path, resp.Status, strings.TrimSpace(string(msg)))
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("%s %s: decode: %w", method, path, err)
	}
	return nil
}

// branchHead returns the commit branch points at, and errNotFound when
// there is no such branch.
func (c *client) branchHead(ctx context.Context, branch string) (string, error) {
	var ref struct {
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	if err := c.do(ctx, http.MethodGet, "/repos/"+c.repo+"/git/ref/heads/"+branch, nil, &ref); err != nil {
		return "", err
	}
	return ref.Object.SHA, nil
}

// resetBranch points branch at sha, and makes branch when it does not exist.
func (c *client) resetBranch(ctx context.Context, branch, sha string) error {
	_, err := c.branchHead(ctx, branch)
	if errors.Is(err, errNotFound) {
		in := map[string]string{"ref": "refs/heads/" + branch, "sha": sha}
		return c.do(ctx, http.MethodPost, "/repos/"+c.repo+"/git/refs", in, nil)
	}
	if err != nil {
		return err
	}
	in := map[string]any{"sha": sha, "force": true}
	return c.do(ctx, http.MethodPatch, "/repos/"+c.repo+"/git/refs/heads/"+branch, in, nil)
}

// deleteBranch deletes branch. A branch that does not exist is no error.
func (c *client) deleteBranch(ctx context.Context, branch string) error {
	err := c.do(ctx, http.MethodDelete, "/repos/"+c.repo+"/git/refs/heads/"+branch, nil, nil)
	if errors.Is(err, errNotFound) {
		return nil
	}
	return err
}

// publishCommit makes one commit of changes on top of head and points
// branch at it. It commits on the scratch branch <branch>-next first, and
// moves branch only once the commit exists, so a failed commit leaves
// branch, and any pull request from it, as it was. It returns the commit's
// ID.
func (c *client) publishCommit(ctx context.Context, branch, head, headline, body string, changes fileChanges) (string, error) {
	scratch := branch + "-next"
	if err := c.resetBranch(ctx, scratch, head); err != nil {
		return "", err
	}
	oid, err := c.createCommit(ctx, scratch, head, headline, body, changes)
	if err != nil {
		if derr := c.deleteBranch(ctx, scratch); derr != nil {
			err = fmt.Errorf("%w; and deleting %s: %v", err, scratch, derr)
		}
		return "", err
	}
	if err := c.resetBranch(ctx, branch, oid); err != nil {
		return "", err
	}
	if err := c.deleteBranch(ctx, scratch); err != nil {
		return "", err
	}
	return oid, nil
}

// parents returns the parents of commit sha.
func (c *client) parents(ctx context.Context, sha string) ([]string, error) {
	var commit struct {
		Parents []struct {
			SHA string `json:"sha"`
		} `json:"parents"`
	}
	if err := c.do(ctx, http.MethodGet, "/repos/"+c.repo+"/git/commits/"+sha, nil, &commit); err != nil {
		return nil, err
	}
	var shas []string
	for _, p := range commit.Parents {
		shas = append(shas, p.SHA)
	}
	return shas, nil
}

const createCommitMutation = `mutation ($input: CreateCommitOnBranchInput!) {
  createCommitOnBranch(input: $input) {
    commit { oid url }
  }
}`

// commitInput is the CreateCommitOnBranchInput of the mutation.
type commitInput struct {
	Branch struct {
		RepositoryNameWithOwner string `json:"repositoryNameWithOwner"`
		BranchName              string `json:"branchName"`
	} `json:"branch"`
	Message struct {
		Headline string `json:"headline"`
		Body     string `json:"body,omitempty"`
	} `json:"message"`
	ExpectedHeadOid string      `json:"expectedHeadOid"`
	FileChanges     fileChanges `json:"fileChanges"`
}

// createCommit makes one commit on branch, whose head must be expectedHead,
// with changes, through the createCommitOnBranch mutation. GitHub signs the
// commit and makes the App its author. It returns the commit's ID.
func (c *client) createCommit(ctx context.Context, branch, expectedHead, headline, body string, changes fileChanges) (string, error) {
	var input commitInput
	input.Branch.RepositoryNameWithOwner = c.repo
	input.Branch.BranchName = branch
	input.Message.Headline = headline
	input.Message.Body = body
	input.ExpectedHeadOid = expectedHead
	input.FileChanges = changes
	req := map[string]any{
		"query":     createCommitMutation,
		"variables": map[string]any{"input": input},
	}
	var resp struct {
		Data struct {
			CreateCommitOnBranch struct {
				Commit struct {
					OID string `json:"oid"`
				} `json:"commit"`
			} `json:"createCommitOnBranch"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := c.do(ctx, http.MethodPost, "/graphql", req, &resp); err != nil {
		return "", err
	}
	if len(resp.Errors) > 0 {
		var msgs []string
		for _, e := range resp.Errors {
			msgs = append(msgs, e.Message)
		}
		return "", fmt.Errorf("createCommitOnBranch: %s", strings.Join(msgs, "; "))
	}
	oid := resp.Data.CreateCommitOnBranch.Commit.OID
	if oid == "" {
		return "", errors.New("createCommitOnBranch: no commit in the answer")
	}
	return oid, nil
}

// pull is a pull request.
type pull struct {
	Number  int    `json:"number"`
	HTMLURL string `json:"html_url"`
	Body    string `json:"body"`
}

// openPull returns the open pull request from branch of the repository,
// or nil when there is none.
func (c *client) openPull(ctx context.Context, branch string) (*pull, error) {
	owner, _, _ := strings.Cut(c.repo, "/")
	q := url.Values{"state": {"open"}, "head": {owner + ":" + branch}}
	var pulls []pull
	if err := c.do(ctx, http.MethodGet, "/repos/"+c.repo+"/pulls?"+q.Encode(), nil, &pulls); err != nil {
		return nil, err
	}
	if len(pulls) == 0 {
		return nil, nil
	}
	return &pulls[0], nil
}

// createPull opens a pull request from head into base.
func (c *client) createPull(ctx context.Context, head, base, title, body string) (*pull, error) {
	in := map[string]any{"head": head, "base": base, "title": title, "body": body}
	var p pull
	if err := c.do(ctx, http.MethodPost, "/repos/"+c.repo+"/pulls", in, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// updatePull sets the title and body of pull request number.
func (c *client) updatePull(ctx context.Context, number int, title, body string) (*pull, error) {
	in := map[string]string{"title": title, "body": body}
	var p pull
	if err := c.do(ctx, http.MethodPatch, fmt.Sprintf("/repos/%s/pulls/%d", c.repo, number), in, &p); err != nil {
		return nil, err
	}
	return &p, nil
}
