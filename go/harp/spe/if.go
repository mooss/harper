package spe

import (
	"github.com/mooss/harper/go/harp"
	"github.com/mooss/harper/go/harp/typ"
	"github.com/mooss/harper/go/lib"
)

// ifThenElse evaluates cond and:
//   - When truthy, returns the evaluation of then.
//   - When falsy, returns the evaluation of els.
func ifThenElse(envr *typ.Env, cond any, then any, els any) (any, error) {
	evcond, err := harp.Eval(cond, envr)
	if err != nil {
		return nil, err
	}

	if typ.Truthy(evcond) {
		return harp.Eval(then, envr)
	}

	return harp.Eval(els, envr)
}

// If is the `if` special form, accepting a condition with a required then branch and an optional
// else branch defaulting to void.
func If(envr *typ.Env, args ...any) (any, error) {
	switch len(args) {
	case 2:
		return ifThenElse(envr, args[0], args[1], typ.Void{})
	case 3:
		return ifThenElse(envr, args[0], args[1], args[2])
	default:
		return nil, lib.FmtExpectedNArgs("2 or 3", len(args))
	}
}
