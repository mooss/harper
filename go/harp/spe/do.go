package spe

import (
	"github.com/mooss/harper/go/harp"
	"github.com/mooss/harper/go/harp/typ"
)

func Do(envr *typ.Env, actions ...any) (any, error) {
	if len(actions) == 0 {
		return typ.Void{}, nil
	}

	for _, act := range actions[:len(actions)-1] {
		_, err := harp.Eval(act, envr)
		if err != nil {
			return nil, err
		}
	}

	//TODO: TCO
	return harp.Eval(actions[len(actions)-1], envr)
}
