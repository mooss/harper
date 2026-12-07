package spe

import (
	"github.com/mooss/harper/go/harp/typ"
	"github.com/mooss/harper/go/lib"
)

// unpack asserts that the node's value is of type A and wraps failure in a located Diag.
func unpack[A any](node typ.Syntax) (A, error) {
	return node.Loc.Wrap2(lib.As[A](node.Value))
}

// IIE adapts a special form that receives two located arguments.
func IIE[R any](fn func(*typ.Env, typ.Syntax, typ.Syntax) (R, error)) typ.Special {
	return func(env *typ.Env, args ...typ.Syntax) (any, error) {
		if err := lib.ExpectNArgs(2, args); err != nil {
			return nil, err
		}
		return fn(env, args[0], args[1])
	}
}
