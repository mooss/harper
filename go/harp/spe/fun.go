package spe

import (
	"slices"

	"github.com/mooss/bagend/go/fun/eager/lie"
	"github.com/mooss/harper/go/harp"
	"github.com/mooss/harper/go/harp/typ"
	"github.com/mooss/harper/go/lib"
)

// Fun builds a closure capturing the current environment, with fixed or variadic parameters.
// An '&' symbol before the last parameter marks it as capturing the remainder arguments.
func Fun(envr *typ.Env, paramlist typ.Syntax, body typ.Syntax) (any, error) {
	bindings, err := unpack[typ.List](paramlist)
	if err != nil {
		return nil, err
	}

	symlist, err := lie.MapE(unpack[typ.Symbol], bindings)
	if err != nil {
		return nil, err
	}

	amperpos := slices.Index(symlist, typ.Symbol("&"))
	if amperpos < 0 {
		return typ.Closure(mkFixedClosure(envr, symlist, body)), nil
	}
	if amperpos != len(symlist)-2 {
		msg := "invalid `&` in fun params, should be just before the last symbol"
		return nil, bindings[amperpos].Loc.NewDiag(msg)
	}

	rest := string(symlist[amperpos+1])
	return typ.Closure(mkVariadicClosure(envr, symlist[:amperpos], rest, body)), nil
}

// mkFixedClosure returns a closure binding exactly len(symlist) arguments to the given symbols.
func mkFixedClosure(
	envr *typ.Env, symlist []typ.Symbol, body typ.Syntax,
) func(args ...any) (any, error) {
	return func(args ...any) (any, error) {
		if err := lib.ExpectNArgs(len(symlist), args); err != nil {
			return nil, err
		}

		bindings := make(map[string]any, len(symlist))
		for i, sym := range symlist {
			bindings[string(sym)] = args[i]
		}
		//TODO: tail call.
		return harp.Eval(body, envr.Nest(bindings))
	}
}

// mkVariadicClosure returns a closure binding at least len(symlist) arguments, with the remaining
// arguments collected in a list bound to restKey.
func mkVariadicClosure(
	envr *typ.Env, symlist []typ.Symbol, restKey string, body typ.Syntax,
) func(args ...any) (any, error) {
	return func(args ...any) (any, error) {
		if err := lib.ExpectAtLeastNArgs(len(symlist), args); err != nil {
			return nil, err
		}

		bindings := make(map[string]any, len(symlist))
		for i, sym := range symlist {
			bindings[string(sym)] = args[i]
		}

		// Temporary hack to turn []any into []Syntax, List needs to be changed back to []any.
		tosyn := func(val any) typ.Syntax { return typ.Syntax{Value: val} }
		bindings[restKey] = typ.List(lie.Map(tosyn, args[len(symlist):]))
		//TODO: tail call.
		return harp.Eval(body, envr.Nest(bindings))
	}
}
