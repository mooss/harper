package spe

import (
	"github.com/mooss/harper/go/harp/typ"
	"github.com/mooss/harper/go/lib"
)

func IE[A, R any](fn func(*typ.Env, A) (R, error)) typ.Special {
	return func(env *typ.Env, args ...any) (any, error) {
		a, err := lib.As1[A](args)
		if err != nil {
			return nil, err
		}

		return fn(env, a)
	}
}

func IIE[A, B, R any](fn func(*typ.Env, A, B) (R, error)) typ.Special {
	return func(env *typ.Env, args ...any) (any, error) {
		a, b, err := lib.As2[A, B](args)
		if err != nil {
			return nil, err
		}

		return fn(env, a, b)
	}
}
