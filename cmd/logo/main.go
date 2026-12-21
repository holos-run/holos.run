// Command logo writes the Holos mark, a round badge with a halo of seven
// colors around its edge and an H of cubes in its center, as SVG files, and as
// PNG files for favicons and for places that cannot show SVG. The numbers in
// Default are the source of the design; the files are build output.
//
//	go run ./cmd/logo -out site/static
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

// Files maps each output path, relative to -out, to its contents.
func Files(p Params) map[string][]byte {
	icon := PNG(p, Spectrum, 32)
	return map[string][]byte{
		"favicon.ico":                           ICO(icon, 32),
		"images/logo.svg":                       []byte(Full(p, Spectrum)),
		"images/logo-mono.svg":                  []byte(Mono(p)),
		"images/logo-512.png":                   PNG(p, Spectrum, 512),
		"favicons/favicon.svg":                  []byte(Full(p, Spectrum)),
		"favicons/favicon-32x32.png":            icon,
		"favicons/apple-touch-icon-180x180.png": PNG(p, Spectrum, 180),
	}
}

func main() {
	out := flag.String("out", "site/static", "directory to write the files under")
	flag.Parse()
	for name, body := range Files(Default) {
		path := filepath.Join(*out, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := os.WriteFile(path, body, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
