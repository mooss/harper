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
func Eval(node typ.Syntax, envr *typ.Env) (any, error) {
	switch val := node.Value.(type) {
	case typ.Bool, typ.Int, typ.Keyword, typ.String:
		return val, nil
	case typ.Builtin, typ.Closure, typ.Special:
		return nil, node.Loc.FmtDiag("cannot evaluate %#q", damn.Must(Repr(val)))
	case typ.List:
		if len(val) == 0 {
			return nil, node.Loc.NewDiag("cannot evaluate the empty list")
		}
		op, err := Eval(val[0], envr)
		if err != nil {
			return nil, err
		}

		switch op := op.(type) {
		case typ.Builtin:
			return evalFun(envr, op, val[1:], val[0].Loc)
		case typ.Closure:
			return evalFun(envr, op, val[1:], val[0].Loc)
		case typ.Special:
			return val[0].Loc.Wrap2(op(envr, val[1:]...))
		default:
			return nil, val[0].Loc.Wrap(lib.Expected("callable", op))
		}
	case typ.Symbol:
		return node.Loc.Wrap2(envr.Need(string(val)))
	default:
	}
	return nil, node.Loc.FmtDiag("cannot evaluate %T (unknown type)", node.Value)
}

func evalFun(
	envr *typ.Env, fn func(...any) (any, error), args []typ.Syntax, loc core.Loc,
) (any, error) {
	evald, err := EvalArgs(envr, args...)
	if err != nil {
		return nil, err
	}
	return loc.Wrap2(fn(evald...))
}

// EvalArgs evaluates all its arguments in order, returning them as a slice.
// The first error encountered triggers a short-circuit and is returned as an error.
func EvalArgs(envr *typ.Env, args ...typ.Syntax) ([]any, error) {
	return lie.MapE(func(arg typ.Syntax) (any, error) { return Eval(arg, envr) }, args)
}
