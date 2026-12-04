package rad

import (
	"fmt"
	"io"

	"github.com/mooss/bagend/go/fun/eager/lie"
	"github.com/mooss/harper/go/core"
)

// Reader constructs Lisp values from tokens.
type Reader[K comparable, V any] struct {
	// tokens is the full input token slice.
	tokens []core.Token[K]
	// pos is the index of the next token to read.
	pos int
	// spec holds the compiled lookup tables driving the read methods.
	spec *Spec[K, V]
}

// NewReader returns a reader that consumes tokens according to the compiled spec.
func (s *Spec[K, V]) NewReader(tokens []core.Token[K]) *Reader[K, V] {
	return &Reader[K, V]{tokens: tokens, pos: 0, spec: s}
}

//////////////////////
// Public interface //

// Done returns true when all the input has been read.
func (r *Reader[K, V]) Done() bool {
	return r.pos >= len(r.tokens)
}

// Next returns the next token (zero when exhausted) and advances the input.
func (r *Reader[K, V]) Next() core.Token[K] {
	t := r.Peek()
	if r.pos < len(r.tokens) {
		r.pos++
	}
	return t
}

// Peek returns the next token (zero when exhausted) without advancing the input.
func (r *Reader[K, V]) Peek() core.Token[K] {
	if r.Done() {
		var zero core.Token[K]
		return zero
	}
	return r.tokens[r.pos]
}

// slc builds a slice from its arguments.
func slc[T any](args ...T) []T { return args }

// ReadAll consumes all the input tokens and returns the constructed forms.
func (r *Reader[K, V]) ReadAll() ([]V, error) {
	res, err := lie.Harvest(r.ReadForm)
	if err == io.EOF { //nolint:errorlint
		return res, nil
	}
	return nil, err
}

// ReadForm constructs the next type from the input tokens, after ensuring that there are tokens
// left to read.
// Returns io.EOF when there are no more tokens left to read.
func (r *Reader[K, V]) ReadForm() (V, error) {
	var zero V
	if r.Done() {
		return zero, io.EOF
	}
	t := r.Next()
	for _, fn := range slc(r.readPrefix, r.readCompound) {
		if v, handled, err := fn(t); err != nil {
			return zero, err
		} else if handled {
			return v, nil
		}
	}
	return r.readAtom(t)
}

// Rest returns all the tokens that are yet to be read.
func (r *Reader[K, V]) Rest() []core.Token[K] {
	if r.pos >= len(r.tokens) {
		return nil
	}
	return r.tokens[r.pos:]
}

////////////////////////////////////
// Private read and build methods //

// buildAtom converts a token into a value using the atom function registered for its kind.
func (r *Reader[K, V]) buildAtom(t core.Token[K]) (V, error) {
	var zero V
	if atom, ok := r.spec.atoms[t.Type]; ok {
		v, err := atom(t)
		if err != nil {
			return zero, r.erf(t.Loc, "%w", err)
		}
		return v, nil
	}
	return zero, r.erf(t.Loc, "unexpected token %q", t.Text())
}

// readAtom constructs an atomic value from t, rejecting stray delimiters and sigils.
func (r *Reader[K, V]) readAtom(t core.Token[K]) (V, error) {
	var zero V

	if r.spec.delimKinds[t.Type] {
		if r.spec.closes[t.Text()] {
			return zero, r.erf(t.Loc, "unexpected closing %q", t.Text())
		}
		return zero, r.erf(t.Loc, "unexpected delimiter %q", t.Text())
	}

	if r.spec.prefixKinds[t.Type] {
		return zero, r.erf(t.Loc, "unexpected sigil %q", t.Text())
	}

	return r.buildAtom(t)
}

// readCompound dispatches a read delimiter to the appropriate read* method.
func (r *Reader[K, V]) readCompound(t core.Token[K]) (V, bool, error) {
	var zero V
	open, ok := r.spec.opens[token[K]{t.Type, t.Text()}]
	if !ok {
		return zero, false, nil
	}
	forms, err := r.readSequence(open.close, open.kind)
	if err != nil {
		return zero, true, err
	}
	if open.isTable && len(forms)%open.arity != 0 {
		msg := "incomplete table literal %q: expected multiple of %d forms"
		return zero, true, r.erf(r.where(), msg, open.close, open.arity)
	}
	return r.wrap(open.build(forms))
}

// readPrefix applies the transform registered for the sigil in t to the form that follows it.
func (r *Reader[K, V]) readPrefix(t core.Token[K]) (V, bool, error) {
	var zero V
	expand, ok := r.spec.prefixes[token[K]{t.Type, t.Text()}]
	if !ok {
		return zero, false, nil
	}
	if r.Done() {
		return zero, true, r.erf(t.Loc, "dangling prefix %q (missing form)", t.Text())
	}
	n, err := r.ReadForm()
	if err != nil {
		return zero, true, err
	}
	return r.wrap(expand(n))
}

// readSequence constructs a sequence type from the remaining input tokens (assumes that the opening
// delimiter has already been consumed).
func (r *Reader[K, V]) readSequence(untilValue string, untilType K) ([]V, error) {
	var res []V
	for {
		if r.Done() {
			return nil, r.erf(r.where(), "unbalanced expression (missing %q)", untilValue)
		}
		p := r.Peek()
		if p.Type == untilType && p.Text() == untilValue {
			r.Next()
			break
		}
		f, err := r.ReadForm()
		if err != nil {
			return nil, err
		}
		res = append(res, f)
	}
	return res, nil
}

///////////////////////////
// Private error methods //

// erf returns an error located at loc and formatted with msg and args.
func (*Reader[K, V]) erf(loc core.Loc, format string, a ...any) error {
	return &core.Diag{Err: fmt.Errorf("shape: "+format, a...), Loc: loc}
}

// where returns the location of the last consumed token, or that of the first if no token has been
// consumed.
func (r *Reader[K, V]) where() core.Loc {
	if len(r.tokens) == 0 {
		return core.Loc{}
	}

	pos := min(max(r.pos-1, 0), len(r.tokens)-1)
	return r.tokens[pos].Loc
}

// wrap wraps err into a reader error.
func (r *Reader[K, V]) wrap(v V, err error) (V, bool, error) {
	if err != nil {
		var zero V
		return zero, true, r.erf(r.where(), "%w", err)
	}
	return v, true, nil
}
