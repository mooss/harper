package rad

import (
	"fmt"

	"github.com/mooss/harper/go/core"
)

// ReadTable is a compiled readtable keyed first by token kind, then optionally by token text.
type ReadTable[K comparable, V any] struct {
	// dispatch maps token kinds to their registered handlers.
	dispatch map[K]*kindDispatcher[K, V]
}

// NewReader returns a stateful reader for streaming callers.
func (s *ReadTable[K, V]) NewReader(tokens []core.Token[K]) *Reader[K, V] {
	return &Reader[K, V]{tokens: tokens, table: s}
}

// ParseAll reads all forms from tokens.
func (s *ReadTable[K, V]) ParseAll(tokens []core.Token[K]) ([]core.Node[V], error) {
	return s.NewReader(tokens).ReadAll()
}

// ParseOne reads exactly one form and rejects leftover input.
func (s *ReadTable[K, V]) ParseOne(tokens []core.Token[K]) (core.Node[V], error) {
	r := s.NewReader(tokens)
	form, err := r.ReadForm()
	if err != nil {
		return form, err
	}
	if !r.Done() {
		var zero core.Node[V]
		return zero, fmt.Errorf("reader: leftover tokens remain: %v", r.Rest())
	}
	return form, nil
}

// entry returns the dispatch for kind, creating and registering it on first use.
func (s *ReadTable[K, V]) entry(kind K) *kindDispatcher[K, V] {
	if s.dispatch == nil {
		s.dispatch = make(map[K]*kindDispatcher[K, V])
	}
	entry := s.dispatch[kind]
	if entry == nil {
		entry = &kindDispatcher[K, V]{}
		s.dispatch[kind] = entry
	}
	return entry
}
