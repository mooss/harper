// This file implements special forms all about environment manipulation.

package spe

import (
	"github.com/mooss/harper/go/harp"
	"github.com/mooss/harper/go/harp/typ"
)

// Def introduces a new binding in the environment.
func Def(envr *typ.Env, key typ.Syntax, value typ.Syntax) (any, error) {
	sym, err := unpack[typ.Symbol](key)
	if err != nil {
		return nil, err
	}

	evald, err := harp.Eval(value, envr)
	if err != nil {
		return nil, err
	}

	envr.Set(string(sym), evald)
	return evald, nil
}

// Let creates a temporary environment containing the given bindings and evaluates form in this new
// environment.
func Let(envr *typ.Env, bindings typ.Syntax, form typ.Syntax) (any, error) {
	bindlist, err := unpack[typ.List](bindings)
	if err != nil {
		return nil, err
	}

	if len(bindlist)%2 != 0 {
		return nil, bindings.Loc.NewDiag("odd-numbered let bindings")
	}

	letenv := envr.Nest(nil)
	for i := 0; i < len(bindlist); i += 2 {
		key, err := unpack[typ.Symbol](bindlist[i])
		if err != nil {
			return nil, err
		}

		value, err := harp.Eval(bindlist[i+1], letenv)
		if err != nil {
			return nil, err
		}

		letenv.Set(string(key), value)
	}

	//TODO: find out how to do TCO with this.
	return harp.Eval(form, letenv)
}
