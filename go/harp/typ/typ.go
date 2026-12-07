package typ

import (
	"github.com/mooss/harper/go/core"
	"github.com/mooss/harper/go/lib"
)

type Env = lib.Env[any]

// Syntax is a Harp syntax element, a value associated to a source location.
type Syntax = core.Node[any]
