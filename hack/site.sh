#!/usr/bin/env bash
# hack/site.sh serves or builds the holos.run website in site/
# (site/README.md):
#
#   hack/site.sh serve     live-reloading dev server at http://localhost:1313/
#   hack/site.sh build     production build into site/public, as CI runs it
#
# Hugo flags after the command are passed on, such as
# `hack/site.sh build --baseURL https://example.pages.dev/`.
#
# It needs Hugo extended, at least module.hugoVersion.min in site/hugo.yaml,
# and Go, which Hugo uses to fetch Docsy; build also needs npm, for PostCSS.
# Set HUGO to use a hugo that is not on PATH.
set -euo pipefail

ROOT="$(git rev-parse --show-toplevel)"
cd "${ROOT}/site"

HUGO="${HUGO:-hugo}"

case "${1:-}" in
  serve)
    shift
    exec "${HUGO}" server "$@"
    ;;
  build)
    shift
    npm ci --no-audit --no-fund
    exec "${HUGO}" build --environment production --minify --cleanDestinationDir "$@"
    ;;
  *)
    echo "usage: $0 serve|build [hugo flags...]" >&2
    exit 2
    ;;
esac
