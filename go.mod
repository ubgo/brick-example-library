module github.com/ubgo/brick-example-library

go 1.25.0

require (
	github.com/ubgo/brick v0.1.0
	github.com/ubgo/brick/contrib/script-starlark v0.1.0
)

require (
	go.starlark.net v0.0.0-20260908191801-89a6a09411d5 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/sys v0.42.0 // indirect
)

// brick has no release tag yet, and its contrib modules require
// github.com/ubgo/brick v0.1.0, so every brick module maps v0.1.0 to a
// commit's pseudo-version here (remote versions, never a local path).
// Delete this block once brick tags v0.1.0.
replace (
	github.com/ubgo/brick v0.1.0 => github.com/ubgo/brick v0.0.0-20261203122822-bc18da2d41c9
	github.com/ubgo/brick/contrib/script-starlark v0.1.0 => github.com/ubgo/brick/contrib/script-starlark v0.0.0-20261203122822-bc18da2d41c9
)
