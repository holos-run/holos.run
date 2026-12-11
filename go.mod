module github.com/holos-run/holos.run

go 1.25.0

require (
	cuelang.org/go v0.17.1
	github.com/holos-run/holos.run/tools v0.1.0
	go.yaml.in/yaml/v3 v3.0.6
	golang.org/x/image v0.42.0
)

require (
	github.com/cockroachdb/apd/v3 v3.2.3 // indirect
	github.com/emicklei/proto v1.14.3 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mitchellh/go-wordwrap v1.0.1 // indirect
	github.com/pelletier/go-toml/v2 v2.3.1 // indirect
	github.com/protocolbuffers/txtpbfmt v0.0.0-20260420112717-c39628bde8b5 // indirect
	golang.org/x/net v0.56.0 // indirect
	golang.org/x/text v0.38.0 // indirect
	google.golang.org/protobuf v1.33.0 // indirect
)

// The generator always uses the docsite package in this tree, so the site
// and the check a source runs agree at each commit.
replace github.com/holos-run/holos.run/tools => ./tools
