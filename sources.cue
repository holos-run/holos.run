package sources

// The releases the site publishes, one entry a source. sources_schema.cue
// holds the schema. After a change, run go generate ./... and commit
// site/content (site/README.md, Docs).
//
// An entry looks like this:
//
//	sources: distro: {
//		repo:   "holos-run/distro"
//		tag:    "v1.2.3"
//		commit: "0123456789abcdef0123456789abcdef01234567"
//		docs: [{path: "docs"}]
//	}
//
// The commit is the one the tag names:
//
//	git ls-remote https://github.com/holos-run/distro 'refs/tags/v1.2.3^{}'
sources: {}
