package spe

import (
	"github.com/mooss/harper/go/harp/typ"
	"github.com/mooss/harper/go/lib"
)

func unpack[A any](node any) (A, error) { return typ.Unpack[A](node) }

// IIE adapts a special form that receives two located arguments.
func IIE[A, B, R any](fn func(*typ.Env, A, B) (R, error)) typ.Special {
	return func(env *typ.Env, args ...any) (any, error) {
		if err := lib.ExpectNArgs(2, args); err != nil {
			return nil, err
		}

		a, err := unpack[A](args[0])
		if err != nil {
			return nil, err
		}
		b, err := unpack[B](args[1])
		if err != nil {
			return nil, err
		}

		return fn(env, a, b)
	}
}
