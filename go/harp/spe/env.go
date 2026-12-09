// This file implements special forms all about environment manipulation.

package spe

import (
	"errors"

	"github.com/mooss/harper/go/harp"
	"github.com/mooss/harper/go/harp/typ"
)

// Def introduces a new binding in the environment.
func Def(envr *typ.Env, key typ.Symbol, value any) (any, error) {
	evald, err := harp.Eval(value, envr)
	if err != nil {
		return nil, err
	}

	envr.Set(string(key), evald)
	return evald, nil
}

// Let creates a temporary environment containing the given bindings and evaluates form in this new
// environment.
func Let(envr *typ.Env, bindings typ.List, form any) (any, error) {
	if len(bindings)%2 != 0 {
		return nil, errors.New("odd-numbered let bindings")
	}

	letenv := envr.Nest(nil)
	for i := 0; i < len(bindings); i += 2 {
		key, err := unpack[typ.Symbol](bindings[i])
		if err != nil {
			return nil, err
		}

		value, err := harp.Eval(bindings[i+1], letenv)
		if err != nil {
			return nil, err
		}

		letenv.Set(string(key), value)
	}

	//TODO: find out how to do TCO with this.
	return harp.Eval(form, letenv)
}
