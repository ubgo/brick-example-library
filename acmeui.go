// Package acmeui ships the acme-ui component library as a Go package.
//
// The library sits at the root of this repository: brick-library.yaml,
// components/, data/ and lib/, beside this README, Taskfile, go.mod and
// the tests. A site can use it two ways, and both render the same
// components:
//
//   - vendored from a Git tag, with no Go dependency: list
//     github.com/ubgo/brick-example-library@v0.2.0 under brick.yaml's
//     libraries: and run `brick vendor`, which copies the manifest, the
//     licence, components/ and the files they import, and nothing else;
//
//   - embedded in a Go program, by importing this package: the folder is
//     compiled in, go.mod pins its version, and nothing is copied:
//
//     brick.Options{Libraries: []brick.Library{acmeui.Library()}}
//
//     or, to let brick.yaml pick it by name (libraries: [acme-ui]),
//     cfg.Apply(&opts, acmeui.Library()).
package acmeui

import (
	"embed"
	"io/fs"

	"github.com/ubgo/brick"
)

// Name is the library's name: the bare name brick.yaml picks it by and the
// mount of the embedded copy (brick_libs/acme-ui/). It matches the
// manifest's name.
const Name = "acme-ui"

// files is the library and nothing else of this package (no Go sources,
// tests or README), so the engine sees what a vendored copy holds.
//
//go:embed brick-library.yaml components data lib
var files embed.FS

// Library returns the library. Each call returns a fresh value, so a caller
// that sets Prefix or Only never changes another caller's copy.
func Library() brick.Library {
	return brick.Library{Name: Name, FS: FS()}
}

// FS is the library, with brick-library.yaml at its root.
func FS() fs.FS {
	return files
}
