package harp

import (
	"github.com/mooss/bagend/go/damn"
	"github.com/mooss/bagend/go/fun/eager/lie"
	"github.com/mooss/harper/go/core"
	"github.com/mooss/harper/go/harp/typ"
	"github.com/mooss/harper/go/lib"
)

// Eval evaluates a Harp node in the given environment, returning the result.
// The input is syntax objects (value + location), the output is bare values (any).
//
//revive:disable:cyclomatic
func Eval(node any, envr *typ.Env) (any, error) {
	node, loc := typ.Valoc(node)
	switch val := node.(type) {
	case typ.Bool, typ.Int, typ.Keyword, typ.String:
		return val, nil
	case typ.Builtin, typ.Closure, typ.Special:
		return nil, loc.FmtErr("cannot evaluate %#q", damn.Must(Repr(val)))
	case typ.List:
		if len(val) == 0 {
			return nil, loc.NewErr("cannot evaluate the empty list")
		}
		op, err := Eval(val[0], envr)
		if err != nil {
			return nil, err
		}

		var res any

		switch op := op.(type) {
		case typ.Builtin:
			res, err = evalFun(envr, op, val[1:])
		case typ.Closure:
			res, err = evalFun(envr, op, val[1:])
		case typ.Special:
			res, err = op(envr, val[1:]...)
		default:
			err = lib.Expected("callable", op)
		}

		if err != nil {
			_, opLoc := typ.Valoc(val[0])
			return nil, opLoc.Wrap(err)
		}
		return res, nil
	case typ.Symbol:
		return core.Wrap2[any](loc)(envr.Need(string(val)))
	default:
	}
	return nil, loc.FmtErr("cannot evaluate %T (unknown type)", node)
}

func evalFun(
	envr *typ.Env, fn func(...any) (any, error), args []any,
) (any, error) {
	evald, err := EvalArgs(envr, args...)
	if err != nil {
		return nil, err
	}
	return fn(evald...)
}

// EvalArgs evaluates all its arguments in order, returning them as a slice.
// The first error encountered triggers a short-circuit and is returned as an error.
func EvalArgs(envr *typ.Env, args ...any) ([]any, error) {
	return lie.MapE(func(arg any) (any, error) { return Eval(arg, envr) }, args)
}
