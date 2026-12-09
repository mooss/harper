package core

// Token is a token of type T, its source text and its location within a source.
type Token[T any] struct {
	Type T
	Loc  Loc
}

// Text returns the source text covered by the token's location.
func (tok Token[T]) Text() string { return tok.Loc.Text() }
