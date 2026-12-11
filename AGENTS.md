# AGENTS.md

This file is for a coding agent, and for the person it works for.

holos.run is the website of Holos Distributes, Inc. It holds the pages of
the company, and publishes the docs of each Holos source repository at its
latest release.

## Layout

| Path | What |
| --- | --- |
| `site/` | The Hugo site, a Go module of its own for Docsy. `site/README.md` says how to build it and how each part works. |
| `site/pages/` | The pages of the company, written here, and the capability snapshot, `site/pages/capabilities/<slug>.md`, until distro publishes its own. |
| `site/content/` | Generated: the pages of each source, written by `go generate ./...` from the release `sources.cue` pins. Never edit them by hand. |
| `sources.cue`, `sources_schema.cue` | The pins file: the release, commit and docs directories of each source, and its schema. |
| `generate.go` | The `go generate` line that runs `cmd/generate`. |
| `site/static/_redirects` | The redirects Cloudflare Pages serves, for every URL holos.run has served. |
| `site/testdata/` | The URLs the URL check proves, and the lists of URLs it skips. |
| `hack/site.sh` | Serves or builds the site. |
| `cmd/` | The programs of the root Go module: `generate` writes the pages of each source into `site/content/`, `logo` draws the logo, `url-list` lists the known URLs. |
| `docs/contract.md` | The docsite contract every source follows, published at `/docs/contract/`. |
| `tools/` | A Go module of its own, `github.com/holos-run/holos.run/tools`, tagged `tools/vX.Y.Z` for version `vX.Y.Z`. The root module uses it from this tree, by a `replace` in `go.mod`. `tools/docsite` finds and transforms the pages of a source; `tools/cmd/docsite` is the `check` and `crd` command a source runs. Keep it at `go 1.25.0`, with no Hugo or Kubernetes dependencies. |
| `internal/urlcheck/` | The URL check, a Go test over the built site. |
| `.github/workflows/site.yaml` | Builds and checks the site; its deploy jobs are off until turned on (`site/README.md`, CI and deploys). |

## Checks

Before a pull request, from the repository root:

```sh
go generate ./... && git status --porcelain site/content   # prints nothing
go vet ./... && go test ./...
(cd tools && go vet ./... && go test ./...)
gofmt -l .
hack/site.sh build
URL_CHECK_REQUIRE_SITE=1 go test -count=1 ./internal/urlcheck/
```

and the accessibility check in `site/README.md`.

## Commits

- Sign every commit with GPG and give it a DCO sign-off: `git commit -s -S`.
  A ruleset on `main` refuses an unsigned commit, and the DCO check refuses a
  commit without a `Signed-off-by` trailer.
- Change `main` through a pull request. Merge it with a merge commit or a
  squash, which GitHub signs. Rebase merging is off, since GitHub does not
  sign a rebased commit.
- Write the subject in the imperative, and say why in a wrapped body above
  the `Signed-off-by` trailer.
