package core

// Token is a token of type T, its source text and its location within a source.
type Token[T any] struct {
	Type T
	Loc  Loc
}

func (tok Token[T]) Text() string { return tok.Loc.Text() }
