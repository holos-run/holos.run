# The holos.run website

The website of Holos Distributes, Inc., built with
[Hugo](https://gohugo.io/) and the [Docsy](https://www.docsy.dev/) theme.
Docsy is a Hugo module, pinned in `go.mod` here. This directory is a Go
module of its own, so `go list ./...`, `go build ./...` and `go test ./...`
at the repository root never reach it.

The site came from holos-run/distro `site/`, at the commit the import commit
of this repository names.

## Build locally

You need:

- [Hugo extended](https://gohugo.io/installation/), at least
  `module.hugoVersion.min` in `hugo.yaml`.
- Go at the version the root `go.mod` asks for, or older with
  `GOTOOLCHAIN=auto`, which fetches it. Hugo uses Go to fetch Docsy.
- Node.js 22 or later and npm, for PostCSS in production builds. Hugo runs
  PostCSS under Node's permission model, which older Node refuses.

From the repository root:

```sh
hack/site.sh serve   # live-reloading dev server at http://localhost:1313/
hack/site.sh build   # production build into site/public/
```

Set `HUGO` to use a hugo that is not on `PATH`. Hugo flags after the command
are passed on, such as `hack/site.sh build --baseURL https://example.pages.dev/`.

## The pages

`pages/` holds the pages of the company, which are written here: the landing
page, About, Capabilities, Foundation, Clusters, Developers, For executives with the
one-page briefing, Security, License, Privacy, the blog and
`pages/docs/_index.md`, the `/docs/` page that lists the sources.
`hugo.yaml` mounts `pages/` as Hugo's content.

The docs of each source repository, holos, distro, controller,
authenticator and secrets-manager, are published from the source's latest
release at `/docs/<source>/`, written to `content/` by `go generate` (Docs
from the sources, below).

A source publishes by the docsite contract, `docs/contract.md` at the
repository root. The contract is for maintainers, so the site does not
publish it: `/docs/contract/` redirects to the file on GitHub. The Go
module in `tools/` holds the code that applies it: package `docsite` finds
and transforms the pages of a source, and the `docsite` command checks a
source (`docsite check`) and makes CRD reference pages (`docsite crd`).

The layouts that serve the holos docs read `/docs/holos/<version>/`:

- `params.cli_versions` lists the versions, current first.
  `layouts/_partials/cli-version-menu.html`, through Docsy's
  `version-banner.html` hook, shows a version menu above a page of the holos
  docs, linking to the same page in each version, and on an older version a
  note linking to the current one.
- `layouts/_shortcodes/readfile.html` overrides Hugo's `readfile`, so
  `highlight="linenos=inline"` gives line numbers.
  `layouts/_shortcodes/tabpane.html` is Docsy's with `aria-labelledby`
  spelled right, for the accessibility check. YouTube embeds come from
  youtube-nocookie.com (`privacy` in `hugo.yaml`).
- The Markdown forms of a holos page turn its shortcodes into Markdown with
  `layouts/_partials/cli-markdown.html` (Machine-readable docs, below).

## The blog

The blog is Docsy's blog section, `pages/blog/`, one page bundle a post:
`pages/blog/<slug>/index.md`, with its images beside it. A post sets
`title`, `slug`, `date`, `author`, `tags` and `description` in its front
matter, and ends its summary with `<!--more-->`. `hugo.yaml` serves a post at
`/blog/<slug>/` and its tags at `/blog/tags/<tag>/`, the URLs the Docusaurus
blog of holos-run/holos gave them; an image named `featured-*` is the post's
social card and its picture in the list. The blog's RSS is `/blog/index.xml`,
and `static/_redirects` sends the old feeds there. `/blog/` links it, and
`layouts/_partials/hooks/head-end.html` names it in the head of each post and
tag page, for a feed reader given one of those. `testdata/urls-blog.txt`
lists the old blog URLs, which the URL check proves served or redirected. `llms.txt` lists the
posts under the blog, and `llms-full.txt` leaves them out.

## Docs from the sources

`sources.cue` at the repository root pins the release each source publishes:
its name, which is its URL segment, its GitHub repository, its tag, the
commit the tag names, and its docs directories. `sources_schema.cue` is the
schema. A source lands at `/docs/<name>/`; a docs directory with a `sub`
lands below that, at `/docs/<name>/<sub>/`.

`go generate ./...` at the repository root runs `cmd/generate`, which, for
each source:

1. clones the repository at the tag, and fails unless the tag names the
   pinned commit, in the clone and on GitHub;
2. applies the docsite contract with package `docsite` from `tools/` in this
   tree, and fails on any problem, listing them all;
3. removes what the source wrote before, `content/docs/<name>/` and the
   foundation pages whose `source_repo` names it, and writes what the
   release publishes: its pages under `content/docs/<name>/`, its foundation
   pages in `content/foundation/`.

It checks everything before it removes or writes a file, so a failed run
changes nothing. A foundation page that has the name of a page in
`pages/foundation/`, or of one another source wrote, fails the run, since
Hugo would serve the first mount's page without a word.

Each page it writes names its source in its front matter: `source_repo`,
`source_ref` (the tag) and `source_path`.
`layouts/_partials/page-meta-links.html` links them: View source to the file
at the tag, Edit this page to the file on `main`, Open an issue to the
source's issues. A page of the company names no source and shows no links.
`hugo.yaml` mounts `content/` beside `pages/`.

To bump a source, change its tag and commit in `sources.cue`, run
`go generate ./...`, and commit `sources.cue` and `site/content/` together.
`-source <name>` generates one source; `-pins` reads another pins file,
`-out` writes to another directory and `-pages` names the company pages. CI runs `go generate ./...` and fails
when `site/content/` differs from what is committed, so the committed pages
always match the pins. Hugo builds from the committed pages, with no clone.
`.gitattributes` marks them generated, so a diff on GitHub folds them.

## The bump bot

`.github/workflows/bump.yaml` runs `cmd/bump` once a day, and on demand
with an optional `source` input. For each source it:

1. lists the tags of the repository and takes the highest release `vX.Y.Z`
   above the pinned tag. Prereleases and other tags do not count. A source
   with no newer release is left alone;
2. checks that the pinned tag still names the pinned commit, and fails the
   source if the tag moved or is gone;
3. writes the new tag and its commit into `sources.cue`, runs
   `go run ./cmd/generate -source <name>`, and commits both on top of
   `main`. It commits on `bot/bump-<name>-next`, then force-moves
   `bot/bump-<name>` to the commit, so a failed commit leaves the pull
   request as it was;
4. opens a pull request from that branch, or updates the one already open.
   Its body names the old and new tags and commits and links the compare
   view of the two releases.

Each source runs in a job of its own, so a broken release fails its own
job and no other. A run leaves an open pull request alone while it still
proposes the newest release on top of the head of `main`.

A person reviews each pull request, its pages and its preview, and merges
it. The workflow never merges. It commits through GitHub's
`createCommitOnBranch` mutation, which signs the commit and makes the App
its author. The commit has no `Signed-off-by` trailer; the DCO check passes
a pull request a bot opened. The App's setup is in CI and deploys, below.

The bot force-resets the `bot/bump-*` branches, so do not push to them by
hand; a push there is lost on the next run. Closing a bump pull request does
not decline the release: the next run opens it again. To hold a source back,
leave its pull request open and unmerged: the bot keeps it current but
never merges it.

To see what it would do, with no token and no change, from the repository
root:

```sh
go run ./cmd/bump -dry-run
go run ./cmd/bump -dry-run -source holos
```

To run it for real by hand, set `GITHUB_TOKEN` to a token that can write
contents and pull requests of holos-run/holos.run, and leave out
`-dry-run`. It refuses to run while `sources.cue` or `site/content` has
uncommitted changes, and puts both back as `HEAD` has them after each
source. `-list` prints the names of the sources as JSON, which the workflow
uses for its jobs.

## Foundation

On the site, a capability is something a platform team offers and a project
uses, and a control is something that is true of the whole platform.
`pages/capabilities/_index.md`, at `/capabilities/`, says so. It lists the
capabilities that there are, free or paid, and the site offers no other: list one there
only when it is built and works. The one exception is the Capability Studio, which
the page names as planned until it is available. What both stand on, such as identity or the
network, is the foundation. Do not call a part of it a capability.

A part of the foundation is a page of type `foundation` at
`/foundation/<slug>/`, in the form of the contract's foundation pages: `title`, `group`,
`outcome`, `planned`, `components`, `projects` and `vendors` in its front
matter, and a body of three sections, What it does, How Holos delivers it and
Evidence. Its `weight` orders it within its group. holos-run/distro
publishes them from its docs, and `go generate` writes them
to `content/foundation/`. `pages/foundation/_index.md` is the list page
at `/foundation/`.

- `params.foundation_groups` in `hugo.yaml` lists the groups, Secure,
  Contain, Govern, Monitor, Evaluate and Platform, in the order the lists
  show them. Govern is the group `control`, renamed on the site so that nobody
  takes it for the controls. A page whose group is not there fails the build.
- `layouts/_partials/foundation/data.html` reads the foundation pages
  into the groups, each by weight, then title. A build with no foundation
  page fails.
- `layouts/foundation/page.html` renders a foundation page. It places the
  three sections, which `layouts/_partials/foundation/prose.html` splits,
  between the parts it renders from the front matter. A missing or unknown
  section, or text before the first, fails the build.
  `layouts/_partials/foundation/markdown.html` makes the same page as
  Markdown, for its Markdown form and `llms-full.txt`.
- `layouts/_partials/foundation/list.html` groups them by verb, then the
  platform group; the `foundation` shortcode puts it on
  `/foundation/`.
- `{{< foundation compact="true" >}}` is the short form,
  `layouts/_partials/foundation/compact.html`: a row a verb, each
  part by name, for the one-page briefing.

## Machine-readable docs

Hugo writes, beside the HTML:

- `/llms.txt` (`layouts/index.llms.txt`), an index linking to the Markdown form
  of each page;
- `/llms-full.txt` (`layouts/index.llmsfull.txt`), every docs page in one file,
  but the holos docs, which `llms.txt` lists, the current version page by page;
- `index.md` beside each page's `index.html` (`layouts/all.md`), the page's
  Markdown with site links made absolute.

All three use `layouts/_partials/raw-markdown.html`, which turns the site's
own `foundation` shortcode into Markdown
(`layouts/_partials/site-shortcodes-markdown.html`). A holos page's source
is mostly shortcodes, so `layouts/_partials/cli-markdown.html` rewrites each
into Markdown first: a readfile becomes the file in a code fence, a tab its
header in bold, an alert a block quote, a relref the page's URL. A shortcode
it does not know fails the build.

## Theme

Solarized Dark only, with no light mode toggle.
`assets/scss/_variables_project.scss` sets the palette and lists the contrast
of each text colour: body text is base1, links a lightened blue, and base01,
red and orange are never text, so the site meets WCAG AA.
`assets/scss/_chroma.scss` is the code highlighter's Solarized Dark with its
accents lightened the same way. `assets/scss/_styles_project.scss` holds the
rest: Docsy's alerts as base02 boxes with base1 text and the accent in the
border alone, and a print stylesheet in Solarized Light colours with the
navigation hidden, so a page saves as a readable PDF. A table takes the
whole docs column, and code in a cell wraps, so a CRD reference's long
field paths do not make it scroll. The holos code map's own styles,
`assets/scss/_codemap.scss`, come from the library's
`scripts/codemap-to-docsy.py`; `_styles_project.scss` lightens its colours
that fall below AA, gives it print colours, and wraps its code blocks.

The one-page briefing, `pages/executives/briefing.md`, sets
`page_class: hr-briefing`, which `layouts/page.html` adds to the page, and
the print rules for `.hr-briefing` shrink its type so it prints on one US
Letter or A4 page. Check that after changing its words or the foundation
data: print it to PDF from Chromium in both sizes and count the pages.

The type follows the Docusaurus site that holos.run replaces: body text and
headings in the same system sans-serif stack, body text at a line height of
1.65, and headings bold at Docusaurus's sizes, smaller on a small screen,
below 576px. Code is in Source Code Pro, self-hosted from
`static/fonts/source-code-pro/` under the SIL Open Font License (`LICENSE.md`
there).

`layouts/_partials/navbar.html` replaces Docsy's to keep the Book a briefing
button beside the brand on a narrow screen, where the menu becomes a
scrolling row. Discord is in the footer, from `params.links` in `hugo.yaml`.
`layouts/_partials/footer/center.html` replaces Docsy's to add links to the
About, Security and License pages under the copyright, since the top nav is
fixed.

## Social cards and the 404 page

Docsy's head includes Hugo's own Open Graph and Twitter card templates, so
every page carries `og:` and `twitter:` tags with absolute URLs. A page's
image is its own `images` front matter or `featured-*` resource, such as a
blog post's `featured-card.png`, and otherwise `params.images` in `hugo.yaml`,
`static/images/social-card.png`: 1200 by 630, Solarized Dark, "Holos" in
Source Code Pro and `params.description` on the left, and the Holos mark on
the right. Its source is `assets/images/social-card.svg`, which loads the font
from `static/fonts/` and the logo from `static/images/logo.svg`.

`static/images/logo.svg` is the logo, the original drawing. After a change to
it or to the card, write the files made from them again, from `tests/a11y`
once `npm ci` has run there (Accessibility check, below, says how to give it a
Chromium):

```sh
node logo.mjs
```

`layouts/_partials/head.html` is Docsy's with a title on each RSS link, so a
tag page's own feed and the blog's, which `hooks/head-end.html` adds, read
apart in a feed reader.
`layouts/_partials/favicons.html` replaces Docsy's, which links the icon
files Docsy ships with its own logo, with the three `logo.mjs` writes to
`static/favicons/`: the SVG, a 32 px PNG and the 180 px apple-touch-icon.
Docsy's files are still served, but no page links them. `logo.mjs` also
writes `static/favicon.ico`, the 32 px PNG in an ICO, for a browser that asks
for `/favicon.ico` without reading the page, such as for a feed.

`layouts/404.html` is the page Cloudflare Pages serves, with status 404, for a
path the site does not have: the search box and links to Capabilities, Foundation,
Docs, the Blog and the home page.

## Search and analytics

Search is Docsy's offline Lunr search: an index built with the site, and no
third party. It leaves out the older versions of the holos docs. Analytics is
Cloudflare Web Analytics, which sets no cookie
(`layouts/_partials/analytics/cloudflare.html`). Its snippet is left out
unless `params.cloudflare_analytics_token` is set, for instance with
`HUGOxPARAMSxCLOUDFLARE_ANALYTICS_TOKEN` in the deploy (`x` as the
delimiter, since the key holds underscores), and only production builds
include it. There is no Google script.

`/privacy/` (`pages/privacy/_index.md`) says so for visitors: the analytics,
Cloudflare Pages as the host, the scripts pages load from `code.jquery.com`,
`unpkg.com` and `static.cloudflareinsights.com`, the youtube-nocookie.com
embeds and Cal.com, with links to Cloudflare's and
Cal.com's own pages. Keep it true when a third party is added or goes.

## URL check

Every holos.run URL known to be linked or once served must keep working:
`testdata/urls.txt` lists them, as path and fragment, and
`internal/urlcheck` proves each one after the build. Its test serves
`public/` as Cloudflare Pages does, with `static/_redirects` applied, and
passes a URL that answers 200, or redirects in at most three hops to a page
that does, or redirects off the site. A fragment must name an `id` (or an
`<a name>`) in the final page, so a link to `#BuildPlan` fails if the API
reference drops that anchor. The test also fails on a `_redirects` Pages
would refuse, a static rule below a dynamic one, a static rule an earlier
rule hides, and a rule, static or dynamic, that matches a page the site
serves, since Pages follows a redirect before it looks for a file. A splat
`*` must match at least one character, since Cloudflare does not say it
matches none, so `/a/` needs a static rule beside `/a/*`. The package comment lists the subset of Pages' rules it implements.

After `hack/site.sh build`, from the repository root:

```sh
URL_CHECK_REQUIRE_SITE=1 go test -count=1 ./internal/urlcheck/
```

When a page moves or goes, add a rule to `static/_redirects` for its old
URL; the check names each URL that broke. Keep static rules above the
dynamic ones (`*`, `:name`).

`testdata/urls.txt` is generated, and committed so CI needs no clones.
`cmd/url-list` scans local clones of the repositories that link to
holos.run (their tracked text files, without `vendor/`, `node_modules/` or
a Hugo site's own sources), a `sitemap.xml`, and lists of paths. Its header
names the sources, how many URLs each gave, and the command that wrote it.
The first list was made from the old Docusaurus site's sitemap and
`_redirects`; the file keeps every URL it has held, since it reads itself
with `-list`. Each run adds the clones' links, the pages of this build, from
`public/sitemap.xml`, so a page that moves later needs a redirect, and the
source of each static rule in `static/_redirects`, so the check proves
where each rule lands.
This repository is not scanned: its own links are test fixtures and the
site's sources. Regenerate it when a repository gains holos.run links or a
source publishes new pages, after `hack/site.sh build`, with the clones side
by side, from the repository root:

```sh
go run ./cmd/url-list -out site/testdata/urls.txt \
  -sitemap site/public/sitemap.xml \
  -list site/testdata/urls.txt \
  -list site/testdata/urls-blog.txt \
  -list site/static/_redirects \
  ../holos ../distro ../controller ../authenticator ../secrets-manager \
  ../stacks ../onyx-foss ../substrate
```

`testdata/dead-urls.txt` lists URLs that stay dead, each followed by
` # ` and the decision; the check skips them. Add one only when nothing can
serve it, such as an anchor with no counterpart on any page, and prefer a
redirect whenever a page is a fair answer. A URL on that list that starts to
resolve fails the check until it is taken off, so the list only shrinks.

## Accessibility check

`tests/a11y/check.mjs` serves `public/` on a localhost port and runs
[axe](https://github.com/dequelabs/axe-core) in Chromium against the home
page, `/docs/`, `/capabilities/`, `/foundation/`, `/foundation/signed-and-governed-delivery/`,
`/clusters/`, `/developers/`, `/executives/`, `/executives/briefing/`,
`/privacy/`, `/404.html`, the blog, About, Security and License, and one or
more pages of each source: the holos docs' landing page, a tutorial with
tabs and line numbers, an API reference, an older version's page and the
code map, distro's landing page and getting-started guide, the landing
pages of controller, authenticator and secrets-manager, a CRD reference and
the contract, on screen and in print, and fails on any WCAG 2.0 or 2.1
A or AA violation. An embedded YouTube player is YouTube's page, so it is left
out. It has its own `package.json`, so the site's PostCSS dependencies stay as
they are. After `hack/site.sh build`:

```sh
cd site/tests/a11y
npm ci
npx playwright install chromium   # once; or set CHROMIUM_PATH to a Chromium
node check.mjs
```

## The executive deck

`static/briefing/` is the executive deck, served as-is at `/briefing/`:
`index.html`, one self-contained file with its images inlined, and
`holos-executive-briefing.pdf`, the same deck one page per slide, for phones
and forwarding. The site's build runs Hugo only, so the deck is rendered in
the library repository, the hub that holds the decks, and its output is
committed here. Do not edit these files by hand.

The source is `decks/holos-for-regulated-executives/presentation.md` in the
library, with the theme in `decks/themes/default`, written with
[presentmd](https://github.com/choria-io/presentmd). To update it, set `LIB`
to the library root and `SITE` to this repository, then:

```sh
cd "$LIB" && make deck DECK=holos-for-regulated-executives
cp "$LIB/decks/holos-for-regulated-executives/index.html" "$SITE/site/static/briefing/index.html"

# The PDF prints reveal's print view with the accessibility check's Playwright.
cd "$SITE/site/tests/a11y" && npm ci
LIB="$LIB" OUT="$SITE/site/static/briefing/holos-executive-briefing.pdf" node --input-type=module -e '
import { chromium } from "playwright";
const b = await chromium.launch();
const p = await b.newPage({ viewport: { width: 1280, height: 720 }, colorScheme: "light" });
await p.goto(`file://${process.env.LIB}/decks/holos-for-regulated-executives/index.html?print-pdf`);
await p.waitForSelector(".pdf-page");
await p.waitForTimeout(1000);
await p.pdf({ path: process.env.OUT, width: "1280px", height: "720px", printBackground: true });
await b.close();'
pdfinfo "$SITE/site/static/briefing/holos-executive-briefing.pdf" | grep Pages   # one per slide
```

Chromium's own `--print-to-pdf` is not used: it often prints a single blank
page before the deck has laid out its print view.

The accessibility check leaves `/briefing/` out. Axe reports two failures
that come from the deck tool, not the site: reveal.js marks the slides not on
screen `aria-hidden` while their links stay focusable (`aria-hidden-focus`),
and the deck theme's small grey and blue type, the subtitle, captions and
footer, measures 3.7 to 4.45:1 in light mode, below the 4.5:1 AA needs
(`color-contrast`). Fixing either is a change to the deck tool or its theme
in the library.

## CI and deploys

`.github/workflows/site.yaml` runs on every pull request and push to `main`,
and on demand. It never uses `pull_request_target` and never commits or
pushes.

- **Build** runs `go test ./...`, then `hack/site.sh build` with Hugo
  extended at `HUGO_VERSION` (checked against the release's checksums), Go
  from the root `go.mod` (Hugo's cache, which holds the fetched modules, is
  kept with `actions/cache`, keyed on `site/go.sum` and the Hugo version) and
  Node 22, runs the URL check above, and uploads `public/` as the
  `site-public` artifact.
- **Accessibility** runs the check above on that artifact.
- **Preview**, for a pull request from a branch of holos-run/holos.run, deploys
  the artifact to the Pages project under the pull request's branch name and
  keeps one comment on the pull request with the URL. A fork's pull request
  gets no secrets, so its preview is skipped and the run summary says so.
- **Production**, for a push to `main` or a manual run on `main`, deploys the
  artifact to the project's `main` branch, its production branch, once the
  accessibility check passes.

Both deploys are off until turned on, and the run summary says which
variable turns each on. Once on, a deploy whose secret or variables are
missing is skipped, not failed, with a line in the run summary naming what is
missing.

### Settings

Everything below is made in holos-run/holos.run's settings, with exactly
these names. Repository variables are under Settings, Secrets and variables,
Actions, Variables. Environments are under Settings, Environments; an
environment's secrets and variables are on its own page.

| Kind | Name | Where | Value |
| --- | --- | --- | --- |
| Variable | `CLOUDFLARE_ACCOUNT_ID` | Repository | The Cloudflare account that holds the Pages project. |
| Variable | `CLOUDFLARE_PAGES_PROJECT` | Repository | The Pages project's name; a direct-upload project with `main` as its production branch. |
| Variable | `CLOUDFLARE_ANALYTICS_TOKEN` | Repository | The Web Analytics beacon token. It is public, in every page, so a variable, not a secret; only `main` builds set it. |
| Environment | `holos-run-site-preview` | Environments | No deployment branch rule: a preview deploys from a pull request's branch. |
| Secret | `CLOUDFLARE_PREVIEW_API_TOKEN` | Environment `holos-run-site-preview` | A token with Cloudflare Pages edit rights, for previews. |
| Environment | `holos-run-site` | Environments | Deployment branches limited to `main` alone (Selected branches and tags, the rule `main`). |
| Secret | `CLOUDFLARE_API_TOKEN` | Environment `holos-run-site` | A token with Cloudflare Pages edit rights, for production. |
| Variable | `SITE_PREVIEW_ENABLED` | Repository | `true` turns previews on. |
| Variable | `SITE_PRODUCTION_ENABLED` | Repository | `true` turns production deploys on. |
| Environment | `holos-run-bump` | Environments | Deployment branches limited to `main` alone. Only the bump workflow names it. |
| Variable | `BUMP_APP_ID` | Repository | The App ID of the GitHub App below. Set, it turns the bump workflow on. It is a repository variable so that the workflow names the environment only once it is set. |
| Secret | `BUMP_APP_PRIVATE_KEY` | Environment `holos-run-bump` | The whole `.pem` private key of the GitHub App, from `-----BEGIN` to `-----END`. |

A Pages token reaches every project in the account, go.holos.run's among
them, unless Cloudflare lets it be scoped to one project; if it does, scope
both tokens to the site's Pages project. Each token lives only in its own
environment, so only the job that names the environment can read it, and the
production environment opens only for a run on `main`. A run that names an
environment that does not exist creates it without protection, so neither
deploy job names its environment until its `SITE_*_ENABLED` variable is set.

### Cloudflare

Turn deploys on in this order:

1. In Cloudflare, Workers & Pages, Create, Pages, Use direct upload: make the
   Pages project, with `main` as its production branch. Upload any small
   folder to create it; the workflow deploys the site. Set
   `CLOUDFLARE_ACCOUNT_ID` (on the account's overview page) and
   `CLOUDFLARE_PAGES_PROJECT` (the project's name).
2. In Cloudflare, Analytics & Logs, Web Analytics: add the site and copy the
   token from its JavaScript snippet into `CLOUDFLARE_ANALYTICS_TOKEN`.
3. In Cloudflare, My Profile, API Tokens, Create Token, Custom token: make
   two tokens, each with the permission Account, Cloudflare Pages, Edit, on
   this account alone. Name one for previews and one for production.
4. Make the `holos-run-site-preview` environment, add the preview token to it
   as `CLOUDFLARE_PREVIEW_API_TOKEN`, then set `SITE_PREVIEW_ENABLED` to
   `true`. The next pull request from a branch of this repository gets a
   comment with its preview URL.
5. Make the `holos-run-site` environment and its deployment branch rule
   (`main` alone), add the production token to it as `CLOUDFLARE_API_TOKEN`,
   and only then set `SITE_PRODUCTION_ENABLED` to `true`. The next push to
   `main`, or a manual run of the workflow on `main`, deploys to the project's
   `pages.dev` address.

### The bump bot's GitHub App

The bump workflow opens a pull request when a source makes a new release. It
uses a token of a GitHub App, since a pull request that `GITHUB_TOKEN` opens
starts no workflow, so its checks would never run. The App commits through
GitHub's API, which signs the commits, so the signed-commit rule of `main`
holds for the bot's branches.

1. In the holos-run organization, Settings, Developer settings, GitHub Apps,
   New GitHub App:
   - GitHub App name: `holos-run-bump`, or any free name.
   - Homepage URL: `https://holos.run`.
   - Webhook: clear Active. The App needs no events.
   - Repository permissions: Contents, Read and write; Pull requests, Read
     and write. Metadata, Read-only, is set for you. Leave every other
     permission at No access, and every organization and account
     permission too.
   - Where can this GitHub App be installed: Only on this account.
2. Create the App. On its page, note the App ID. Under Private keys,
   Generate a private key; the browser downloads a `.pem` file.
3. Install App, holos-run, Only select repositories: holos-run/holos.run
   alone.
4. Make the `holos-run-bump` environment with its deployment branch rule
   (`main` alone). Add the secret `BUMP_APP_PRIVATE_KEY`, the contents of
   the `.pem` file. Then delete the `.pem` file; a new key can be generated
   at any time.
5. Do not add the App to the bypass list of the `main` ruleset. Its pull
   requests pass the same checks as anyone's, and a person merges them.
6. Last, set the repository variable `BUMP_APP_ID` to the App ID. The next
   scheduled run, or a manual run of the bump workflow on `main`, opens a
   pull request for each source with a newer release.

Until `BUMP_APP_ID` is set, each run skips the bump and its summary says so.

The preview build runs a pull request's code, the Go tests and Hugo,
but holds no secret; the preview job runs none of it and only uploads the
files the build made. Previews are built with the production `baseURL`, so
pages link to each other by path and work on the preview host, while the
`og:url` tags and `llms.txt` name `https://holos.run/`.
