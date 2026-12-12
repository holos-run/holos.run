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
sources: {
	holos: {
		repo:   "holos-run/holos"
		tag:    "v0.108.2"
		commit: "3b254866cf04dd72466b24e49586469bc1dfd74e"
		docs: [{path: "doc/hugo"}]
	}
	distro: {
		repo:   "holos-run/distro"
		tag:    "v0.3.0"
		commit: "13867eef924c93253b270ee6eec2e4d14db7efba"
		docs: [{path: "docs"}]
	}
	controller: {
		repo:   "holos-run/controller"
		tag:    "v0.33.3"
		commit: "9dc20fbdc299cadcc6bfeb1c0eed3c19bb019b3d"
		docs: [{path: "docs"}]
	}
	authenticator: {
		repo:   "holos-run/authenticator"
		tag:    "v0.24.3"
		commit: "fc1b79c0ec761e3d60546d8f47cb4ea6cdf558c7"
		docs: [{path: "docs"}]
	}
	"secrets-manager": {
		repo:   "holos-run/secrets-manager"
		tag:    "v0.21.1"
		commit: "3a9cae5bff9c09a8198d0709b4f2021063887767"
		docs: [{path: "docs/user"}]
	}
}
