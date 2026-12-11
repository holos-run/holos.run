// Package holosrun holds the website of Holos Distributes, Inc. The site
// is in site/, and site/README.md says how it is built.
package holosrun

import _ "embed"

// Schema is sources_schema.cue, the schema of the pins file, sources.cue.
//
//go:embed sources_schema.cue
var Schema []byte

// Write the docs of each pinned source into site/content.
//go:generate go run ./cmd/generate
