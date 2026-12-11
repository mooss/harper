package typ

// Bool is a Harp boolean.
type Bool bool

// Fun is a Harp function, implemented in Go or Harp.
type Fun struct {
	Impl func(...any) (any, error)
	kind funKind
}

// Int is a Harp integer.
type Int int

// Keyword is a Harp keyword, starting with a colon.
type Keyword string

// List is a Harp list holding Harp values.
type List []any

// Special is a Harp special form, evaluated with its raw (unevaluated) arguments.
type Special func(*Env, ...any) (any, error)

// String is a Harp double-quoted string.
type String string

// Symbol is a Harp symbol taking a value in an environment.
type Symbol string

// Void is nothingness.
type Void struct{}

//////////////////////
// Function details //

type funKind int

const (
	funInvalid funKind = iota
	funHarp
	funBuiltin
)

// NewHarpfun creates a function tagged as implemented in Harp.
func NewHarpFun(fun func(...any) (any, error)) Fun { return Fun{Impl: fun, kind: funHarp} }

// NewBuiltinFun creates a function tagged as implemented in Go.
func NewBuiltinFun(fun func(...any) (any, error)) Fun { return Fun{Impl: fun, kind: funBuiltin} }

func (fun Fun) Repr() string {
	//nolint:exhaustive
	switch fun.kind {
	case funHarp:
		return "<harp function>"
	case funBuiltin:
		return "<builtin function>"
	default:
		return "<invalid function>"
	}
}
