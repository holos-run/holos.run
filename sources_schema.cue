package sources

// sources holds the source repositories the site publishes, by name. The
// name is the repository's name and its URL segment: a source lands at
// /docs/<name>/. cmd/generate reads sources.cue with this schema.
sources: [Name=string]: #Source & {name: Name}

// #Source is one source repository, pinned to one release.
#Source: {
	// name is the URL segment of the source, such as distro. It must not
	// be a path of the site under /docs/: /docs/contract/ redirects to
	// docs/contract.md on GitHub (site/static/_redirects).
	name: =~"^[a-z0-9]([a-z0-9-]*[a-z0-9])?$" & !="contract"
	// repo is the repository on GitHub, as owner/name. Each part starts
	// with a letter or digit, so neither is . or .., and each source pins
	// its own repository (cmd/generate checks that).
	repo: =~"^[A-Za-z0-9][A-Za-z0-9-]*/[A-Za-z0-9][A-Za-z0-9_.-]*$" & !~"\\.\\."
	// tag is the release, vX.Y.Z with no prerelease suffix.
	tag: =~"^v(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)$"
	// commit is the commit the tag names, 40 lower case hex digits.
	commit: =~"^[0-9a-f]{40}$"
	// docs are the docs directories to read, at least one.
	docs: [#Docs, ...#Docs]
}

// #Docs is one docs directory of a source.
#Docs: {
	// path is the directory, a slash separated path from the repository
	// root, such as docs or doc/hugo.
	path: =~"^[^/.][^/]*(/[^/.][^/]*)*$"
	// sub is the path below /docs/<name>/ where the directory lands. It is
	// empty by default. Give each directory its own sub when a source has
	// two.
	sub: *"" | =~"^[a-z0-9][a-z0-9-]*(/[a-z0-9][a-z0-9-]*)*$"
}
