//go:build !tinygo.wasm

package sqlla

var (
	ToPackages       = toPackages
	DeclToTable      = declToTable
	ErrNotTargetDecl = errNotTargetDecl
)
