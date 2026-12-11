package env

import (
	"github.com/mooss/harper/go/harp/spe"
	"github.com/mooss/harper/go/harp/typ"
	"github.com/mooss/harper/go/lib"
	"github.com/mooss/harper/go/lib/fun"
	"github.com/mooss/harper/go/lib/math"
)

// fn converts a Go function into a Harp builtin.
func fn(impl func(...any) (any, error)) typ.Fun { return typ.NewBuiltinFun(impl) }

// ii converts a function with two arguments and a single result to typ.Builtin.
func ii[A, B, R any](impl func(A, B) R) typ.Fun { return fn(fun.II(impl)) }

// sp converts a Go function into a Harp special form.
func sp(impl func(*typ.Env, ...any) (any, error)) typ.Special { return impl }

// MkEnv creates a default Harp environment.
func MkEnv() *typ.Env {
	return lib.NewEnv(map[string]any{
		//////////
		// Math //

		"+": fn(fun.Fold(math.Add[typ.Int], 1)),
		"/": fn(fun.FoldE(math.Div[typ.Int], 2)),
		"*": fn(fun.Fold(math.Mul[typ.Int], 1)),
		"-": fn(fun.UnaryOrFold(math.Neg[typ.Int], math.Sub[typ.Int], 2)),

		"<":  ii(math.Lt[typ.Int, typ.Bool]),
		"<=": ii(math.Leq[typ.Int, typ.Bool]),
		">":  ii(math.Gt[typ.Int, typ.Bool]),
		">=": ii(math.Geq[typ.Int, typ.Bool]),

		///////////////////
		// Special forms //

		"def": spe.IIE(spe.Def),
		"let": spe.IIE(spe.Let),

		"do":  sp(spe.Do),
		"fun": spe.IIE(spe.Fun),
		"if":  sp(spe.If),
	})
}
