package core

// Node pairs a value with its source location.
type Node[V any] struct {
	Value V
	Loc   Loc
}
