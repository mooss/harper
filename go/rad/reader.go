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
	// scratch accumulates the forms of the sequence currently being read.
	scratch []V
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

// ReadAll consumes all input and returns its forms.
func (r *Reader[K, V]) ReadAll() ([]V, error) {
	var forms []V
	for {
		form, err := r.ReadForm()
		if err == Stop {
			return forms, nil
		}
		if err != nil {
			return nil, err
		}
		forms = append(forms, form)
	}
}

// ReadForm reads the next form, skipping tokens whose handlers return ErrSkip.
func (r *Reader[K, V]) ReadForm() (V, error) {
	for {
		if r.Done() {
			var zero V
			return zero, Stop
		}
		form, err := r.readOne()
		if err == Skip {
			continue
		}
		return form, err
	}
}

// ReadDelimited reads forms up to and including the expected closing token.
func (r *Reader[K, V]) ReadDelimited(closeKind K, closeText string) ([]V, error) {
	base := len(r.scratch)
	for {
		if r.Done() {
			r.discardScratch(base)
			return nil, r.ErrAt(r.Where(), "unbalanced expression (missing %q)", closeText)
		}
		tok := r.tokens[r.pos]
		if tok.Type == closeKind && tok.Text() == closeText {
			r.pos++
			count := len(r.scratch) - base
			if count == 0 {
				r.scratch = r.scratch[:base]
				return nil, nil
			}
			forms := make([]V, count)
			copy(forms, r.scratch[base:])
			r.discardScratch(base)
			return forms, nil
		}
		form, err := r.readOne()
		if err == Skip {
			continue
		}
		if err != nil {
			r.discardScratch(base)
			return nil, err
		}
		r.scratch = append(r.scratch, form)
	}
}

// discardScratch drops the forms accumulated since base, clearing them for reuse.
func (r *Reader[K, V]) discardScratch(base int) {
	clear(r.scratch[base:])
	r.scratch = r.scratch[:base]
}

// readOne consumes the next token and applies the handler registered for it.
func (r *Reader[K, V]) readOne() (V, error) {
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
		switch entry.unexpected {
		case "delimiter":
			var zero V
			return zero, r.ErrAt(tok.Loc, "unexpected delimiter %q", tok.Text())
		case "sigil":
			var zero V
			return zero, r.ErrAt(tok.Loc, "unexpected sigil %q", tok.Text())
		}
	}
	var zero V
	return zero, r.ErrAt(tok.Loc, "unexpected token %q", tok.Text())
}
