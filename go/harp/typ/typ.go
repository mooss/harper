package typ

import (
	"github.com/mooss/harper/go/core"
	"github.com/mooss/harper/go/lib"
)

type Env = lib.Env[any]

// Syntax is a Harp syntax element, a value associated to a source location.
type Syntax = core.Node[any]

// Unpack asserts that the node's value is of type A and wraps failure in a located Diag, if the
// node provides it.
func Unpack[A any](node any) (A, error) {
	//nolint:gocritic // Having A potentially short-circuit Syntax is the whole point.
	switch typed := node.(type) {
	case A:
		return typed, nil
	case Syntax:
		return typed.Loc.Wrap2(lib.As[A](typed.Value))
	default:
		return lib.As[A](node)
	}
}

// Valoc returns the underlying value location of node, returning NoLoc if it is not a syntax node.
func Valoc(node any) (any, core.LocLike) {
	if syntax, isSyntax := node.(Syntax); isSyntax {
		return syntax.Value, syntax.Loc
	}
	return node, core.NoLoc{}
}
