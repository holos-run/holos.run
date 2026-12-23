# The docsite contract

The rules a source repository follows to publish its docs on holos.run, and
the tool that checks them. This file is for the maintainers of a source. It
is not published on the site.

holos.run publishes the docs of each Holos source repository at its latest
release. A source keeps its docs in its own repository, in one or more docs
directories, such as `docs` or `doc/hugo`. This file is the contract between
a source and the site. The `docsite` tool checks a source against it.

## What publishes

- A page publishes only when its front matter says `docsite: true`. A page
  without the field stays off the site.
- The mark cascades. A mark on the `_index.md` of a directory applies to
  every page and subdirectory below it.
- `docsite: false` takes a page off the site. On a lower `_index.md`, it
  takes that directory and its subtree off.
- The mark nearest a page wins. A page, or a deeper `_index.md`, below a
  `docsite: false` can turn itself back on with `docsite: true`.
- A section page is a normal Hugo `_index.md`. A `README.md` in a docs
  directory is the section page of its directory when the directory has no
  `_index.md`. When both exist, the `README.md` stays a repository file and
  does not publish.
- The root `README.md` and `AGENTS.md` of the repository never publish. A
  mark on either is an error.
- Symlinks never publish. Files and directories whose names start with a dot
  never publish.

## Where a page publishes

The site decides where each page publishes: a docs page under
`/docs/<source>/`, by its path in the docs directory, and a foundation page
at `/foundation/<name>/`. A page's front matter must not set `url`,
`slug`, `permalink` or `aliases`, and a `cascade` must not set them for the
pages below it.

## Page bundles

A marked directory publishes its whole page bundle:

- Markdown pages.
- `.html` pages that start with front matter.
- Every other file, such as images and the files that shortcodes such as
  `readfile` read, for example `_hello-holos/script-01/command.sh`.

A marked directory never publishes a `*_test.go` file, or anything under a
directory named `examples`.

A directory with an `index.md` is a Hugo leaf bundle. Hugo publishes the
`index.md` alone as a page. Another page in the bundle, or below it, is an
error. Use `_index.md` for a directory that holds more pages.

## Titles and summaries

- A page without a `title` takes its title from its leading `# Heading`.
  The site removes the heading, since the theme prints the title.
- A page without a `description` or a `summary` takes a summary from its
  first paragraph.
- A foundation page without a `description` or a `summary` takes its
  `outcome` as its summary.
- A page with no title and no leading heading is an error.

## Links

- A relative link to a published page becomes a link to that page on the
  site.
- A relative link to anything else in the repository goes to GitHub at the
  release tag: `blob` for a file, `tree` for a directory.
- A link into another source is a full URL, such as
  `https://holos.run/docs/holos/`.
- A relative link to a file that does not exist is an error. So is a link
  that leaves the repository.
- Links inside code fences, code spans and Hugo shortcodes stay as they are.
- A `ref` or `relref` shortcode with a relative target must name a published
  page, resolved from the directory of the page. A target that starts with
  `/` is left to Hugo.
- Links in raw HTML, and in `.html` pages, are not rewritten. Write each
  `href` and `src` there as a full URL or a site path. A relative one is an
  error.

## Foundation pages

A page with `type: capabilities` in its front matter is a foundation page: it
describes one part of the foundation that capabilities and controls stand on.
The site publishes it at `/foundation/<name>/`, where `<name>` is the file
name without `.md`. The type, and the messages of `docsite check`, keep the
name these pages had before. On the site a capability is something a platform
team offers its projects, and nothing else.

Its front matter must have each of these keys. A list may be empty, but the
key must be there.

| Key | Value |
| --- | --- |
| `title` | The name of the part. |
| `group` | The group, such as `secure` or `platform`. |
| `outcome` | One paragraph on what the part gives the customer. |
| `planned` | `true` when Holos does not deliver it yet, else `false`. |
| `components` | A list of the distro components that deliver it. |
| `projects` | A list of `{name, url}`, with an optional `note`. |
| `vendors` | A list of `{name, offer, project, url}`. |

Its body has exactly three sections, in this form, with no text before the
first:

```markdown
## What it does

## How Holos delivers it

## Evidence
```

The site splits the body on each line that starts with `## `, so a line in a
code fence must not start that way. Indent it.

## Reference pages

A reference page made from code, such as a CRD reference, is made by the
source in its own `go generate`, and committed. The site never runs code of
a source.

## Releases

A release is the only step. holos.run publishes the highest semver tag
`vX.Y.Z` of a source with no prerelease suffix. The site follows within a
day, after a maintainer merges the pull request that bumps the source.

## The docsite tool

Add the tool to the `go.mod` of the source:

```sh
go get -tool github.com/holos-run/holos.run/tools/cmd/docsite@v0.5.0
```

The tool is in the module `github.com/holos-run/holos.run/tools`, in the
`tools/` directory of holos.run. Its git tags are `tools/vX.Y.Z`, and its
version, as `go get` and `go.mod` name it, is `vX.Y.Z`.

This adds a line to `go.mod`:

```text
tool github.com/holos-run/holos.run/tools/cmd/docsite
```

Check the docs directories as the site will read them. The check writes
nothing and needs no network. It prints each problem as
`path:line: message` and exits 1 when it finds one.

```sh
go tool docsite check docs
```

Make the reference pages of the CustomResourceDefinitions in the
`go generate` of the source, such as in a `generate.go` at its root. The
tool writes one page for each served version of each kind, at
`<version>/<plural>.md`, with a heading for each field. A directory stands
for the `.yaml` files in it. `-index` also writes an `_index.md` that lists
the versions, and a `<version>/_index.md` that lists the kinds of one
version. The `-out` directory belongs to the tool: each run removes the
`.md` files below it that the run did not write.

```go
//go:generate go tool docsite crd -index -out docs/reference config/crd/bases
```

Run the check in CI, with this job in a GitHub Actions workflow:

```yaml
  docsite:
    name: docsite check
    runs-on: ubuntu-latest
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          persist-credentials: false
      - uses: actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5 # v7.1.0
        with:
          go-version-file: go.mod
      - name: generated pages are committed
        run: |
          go generate ./...
          git diff --exit-code
      - name: docsite check
        run: go tool docsite check docs
```
