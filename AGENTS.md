# AGENTS.md

This file is for a coding agent, and for the person it works for.

holos.run is the website of Holos Distributes, Inc. It holds the pages of
the company, and publishes the docs of each Holos source repository at its
latest release.

## Layout

| Path | What |
| --- | --- |
| `site/` | The Hugo site, a Go module of its own for Docsy. `site/README.md` says how to build it and how each part works. |
| `site/pages/` | The pages of the company, written here. |
| `site/static/_redirects` | The redirects Cloudflare Pages serves, for every URL holos.run has served. |
| `site/testdata/` | The URLs the URL check proves, and the lists of URLs it skips. |
| `hack/site.sh` | Serves or builds the site. |
| `cmd/` | The programs of the root Go module: `logo` draws the logo, `url-list` lists the known URLs, `site-content` is the start of the generator. |
| `internal/urlcheck/` | The URL check, a Go test over the built site. |
| `.github/workflows/site.yaml` | Builds and checks the site; its deploy jobs are off until turned on (`site/README.md`, CI and deploys). |

## Checks

Before a pull request, from the repository root:

```sh
go test ./...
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
