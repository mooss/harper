package spe

import (
	"errors"
	"slices"

	"github.com/mooss/bagend/go/fun/eager/lie"
	"github.com/mooss/harper/go/harp"
	"github.com/mooss/harper/go/harp/typ"
	"github.com/mooss/harper/go/lib"
)

// Fun builds a closure capturing the current environment, with fixed or variadic parameters.
// An '&' symbol before the last parameter marks it as capturing the remainder arguments.
func Fun(envr *typ.Env, paramlist any, body any) (any, error) {
	bindings, err := lib.As[typ.List](paramlist)
	if err != nil {
		return nil, err
	}

	symlist, err := lie.MapE(lib.As[typ.Symbol], bindings)
	if err != nil {
		return nil, err
	}

	amperpos := slices.Index(symlist, typ.Symbol("&"))
	if amperpos < 0 {
		return typ.Closure(mkFixedClosure(envr, symlist, body)), nil
	}
	if amperpos != len(symlist)-2 {
		return nil, errors.New("invalid & in fun params, must be right before the last symbol")
	}

	rest := string(symlist[amperpos+1])
	return typ.Closure(mkVariadicClosure(envr, symlist[:amperpos], rest, body)), nil
}

// mkFixedClosure returns a closure binding exactly len(symlist) arguments to the given symbols.
func mkFixedClosure(
	envr *typ.Env, symlist []typ.Symbol, body any,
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
	envr *typ.Env, symlist []typ.Symbol, restKey string, body any,
) func(args ...any) (any, error) {
	return func(args ...any) (any, error) {
		if err := lib.ExpectAtLeastNArgs(len(symlist), args); err != nil {
			return nil, err
		}

		bindings := make(map[string]any, len(symlist))
		for i, sym := range symlist {
			bindings[string(sym)] = args[i]
		}

		rest := make(typ.List, len(args)-len(symlist))
		for i, val := range args[len(symlist):] {
			rest[i] = val
		}
		bindings[restKey] = rest
		//TODO: tail call.
		return harp.Eval(body, envr.Nest(bindings))
	}
}
