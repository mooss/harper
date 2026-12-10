//nolint:errorlint
package rad

import (
	"fmt"

	"github.com/mooss/harper/go/core"
)

// Reader constructs values from tokens while retaining the full input and a non-destructive cursor.
type Reader[K comparable, V any] struct {
	// tokens is the full input token slice.
	tokens []core.Token[K]
	// pos is the index of the next token to read.
	pos int
	// table holds the compiled readtable driving the read methods.
	table *ReadTable[K, V]
	// scratch accumulates the Nodes of the sequence currently being read.
	scratch []core.Node[V]
}

///////////////////////
// Iteration methods //

// Done reports whether all input tokens have been consumed.
func (r *Reader[K, V]) Done() bool {
	return r.pos >= len(r.tokens)
}

// Next returns and consumes the next token, or a zero token at end of input.
func (r *Reader[K, V]) Next() core.Token[K] {
	if r.Done() {
		var zero core.Token[K]
		return zero
	}
	tok := r.tokens[r.pos]
	r.pos++
	return tok
}

// Peek returns the next token without advancing the cursor.
func (r *Reader[K, V]) Peek() core.Token[K] {
	if r.Done() {
		var zero core.Token[K]
		return zero
	}
	return r.tokens[r.pos]
}

// Rest returns the unconsumed input tokens.
func (r *Reader[K, V]) Rest() []core.Token[K] {
	if r.Done() {
		return nil
	}
	return r.tokens[r.pos:]
}

///////////////////
// Error methods //

// ErrAt formats a shape diagnostic at loc.
func (*Reader[K, V]) ErrAt(loc core.Loc, format string, args ...any) *core.Diag {
	return &core.Diag{Err: fmt.Errorf("shape: "+format, args...), Loc: loc}
}

// Where returns the location of the last consumed token, clamped to valid input bounds.
func (r *Reader[K, V]) Where() core.Loc {
	if len(r.tokens) == 0 {
		return core.Loc{}
	}
	pos := min(max(r.pos-1, 0), len(r.tokens)-1)
	return r.tokens[pos].Loc
}

/////////////////////
// Reading methods //

// ReadAll consumes all input and returns its Nodes.
func (r *Reader[K, V]) ReadAll() ([]core.Node[V], error) {
	var nodes []core.Node[V]
	for {
		node, err := r.ReadForm()
		if err == Stop {
			return nodes, nil
		}
		if err != nil {
			return nil, err
		}
		nodes = append(nodes, node)
	}
}

// ReadForm reads the next form, skipping tokens whose handlers return ErrSkip.
func (r *Reader[K, V]) ReadForm() (core.Node[V], error) {
	for {
		if r.Done() {
			return core.Node[V]{}, Stop
		}
		node, err := r.readOne()
		if err == Skip {
			continue
		}
		return node, err
	}
}

// ReadDelimited reads Nodes up to and including the expected closing token, returning the collected
// children together with the closer token location.
// The slice result is only valid until the next call to ReadDelimited and must be copied if
// retained.
func (r *Reader[K, V]) ReadDelimited(
	openLoc core.Loc, closeKind K, closeText string,
) ([]core.Node[V], core.Loc, error) {
	base := len(r.scratch)
	for {
		if r.Done() {
			r.discardScratch(base)
			msg := "unbalanced expression (missing %q)"
			span := openLoc.Join(r.Where())
			return nil, core.Loc{}, r.ErrAt(span, msg, closeText)
		}
		tok := r.tokens[r.pos]
		if tok.Type == closeKind && tok.Text() == closeText {
			r.pos++
			count := len(r.scratch) - base
			if count == 0 {
				r.discardScratch(base)
				return nil, tok.Loc, nil
			}
			nodes := r.scratch[base:len(r.scratch):len(r.scratch)]
			r.discardScratch(base)
			return nodes, tok.Loc, nil
		}
		node, err := r.readOne()
		if err == Skip {
			continue
		}
		if err != nil {
			r.discardScratch(base)
			return nil, core.Loc{}, err
		}
		r.scratch = append(r.scratch, node)
	}
}

// discardScratch drops the forms accumulated since base, clearing them for reuse.
func (r *Reader[K, V]) discardScratch(base int) {
	r.scratch = r.scratch[:base]
}

// readOne consumes the next token and applies the handler registered for it.
func (r *Reader[K, V]) readOne() (core.Node[V], error) {
	tok := r.tokens[r.pos]
	r.pos++
	entry := r.table.dispatch[tok.Type]
	if entry != nil {
		if entry.text != nil {
			if h, ok := entry.text[tok.Text()]; ok {
				return h.read(r, tok)
			}
		}
		if entry.fallback != nil {
			return entry.fallback.read(r, tok)
		}
		if entry.unexpected != "" {
			err := r.ErrAt(tok.Loc, "unexpected %s %q", entry.unexpected, tok.Text())
			return core.Node[V]{}, err
		}
	}
	return core.Node[V]{}, r.ErrAt(tok.Loc, "unexpected token %q", tok.Text())
}
