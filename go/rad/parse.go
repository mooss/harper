package rad

import (
	"fmt"

	"github.com/mooss/harper/go/core"
)

func (s *Spec[K, V]) ParseOne(tokens []core.Token[K]) (V, error) {
	r := s.NewReader(tokens)
	v, err := r.ReadForm()
	if err != nil {
		return v, err
	}
	if !r.Done() {
		var zero V
		return zero, fmt.Errorf("reader: leftover tokens remain: %v", r.Rest())
	}
	return v, nil
}
