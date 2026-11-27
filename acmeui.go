// Package acmeui ships the acme-ui component library as a Go package.
//
// The library itself is the acme-ui/ folder of this repository: a
// brick-library.yaml, components/, data/ and lib/. A site can use it two
// ways, and both render the same components:
//
//   - vendored from a Git tag, with no Go dependency: list
//     github.com/ubgo/brick-example-library/acme-ui@v0.1.0 under brick.yaml's
//     libraries: and run `brick vendor`;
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

// files is the library folder and nothing else of this package, so the
// engine sees exactly what a vendored copy of the folder holds.
//
//go:embed acme-ui
var files embed.FS

// Library returns the library. Each call returns a fresh value, so a caller
// that sets Prefix or Only never changes another caller's copy.
func Library() brick.Library {
	return brick.Library{Name: Name, FS: FS()}
}

// FS is the library folder, with brick-library.yaml at its root.
func FS() fs.FS {
	sub, err := fs.Sub(files, Name)
	if err != nil {
		// fs.Sub fails only for an invalid path, and Name is a constant.
		panic(err)
	}
	return sub
}
