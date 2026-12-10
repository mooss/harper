package rad

import (
	"errors"
	"fmt"

	"github.com/mooss/harper/go/core"
)

////////////////
// Production //

// prodOp discriminates the kind of a grammar production (atom, sequence, prefix, macro, or closing
// marker).
type prodOp uint8

// Known production operations.
const (
	// opNone is the zero value of prodOp and matches no operation.
	opNone prodOp = iota //nolint:unused
	// opAtom converts a single token into a value with an atom function.
	opAtom
	// opClosing marks the closing delimiter registered for a sequence production.
	opClosing
	// opMacro delegates reading to a first-class reader macro function.
	opMacro
	// opPrefix applies a transform to the single form following a sigil.
	opPrefix
	// opSequence collects a variable-length run of forms between delimiters.
	opSequence
)

// Production is a single grammar rule part of a dialect definition.
// It declares how tokens are transformed into a proper structure (the AST).
type Production[K comparable, V any] struct {
	// op selects which of the other fields are meaningful.
	op prodOp
	// kind is the token type matched or produced.
	kind K
	// trigger is the token text the production matches, empty for kind-level productions.
	trigger string
	// close is the closing delimiter for sequences.
	close string
	// read consumes the reader and the triggering token to build a value.
	read func(*Reader[K, V], core.Token[K]) (core.Node[V], error)
	// validationErr records a construction error to be surfaced at compile time.
	validationErr error
}

// Validate reports whether the production is well-formed.
//
//revive:disable:cyclomatic
func (prod Production[K, V]) Validate() error {
	if prod.validationErr != nil {
		return prod.validationErr
	}
	if prod.read == nil {
		return errors.New("rad: nil production reader")
	}
	if prod.op == opSequence && prod.trigger == "" {
		return errors.New("rad: empty open")
	}
	if prod.op == opSequence && prod.close == "" {
		return errors.New("rad: empty close")
	}
	if prod.op == opPrefix && prod.trigger == "" {
		return errors.New("rad: empty sigil")
	}
	if prod.op != opAtom && prod.op != opSequence &&
		prod.op != opPrefix && prod.op != opMacro {
		return fmt.Errorf("rad: unknown production operation %d", prod.op)
	}
	return nil
}

// Label returns the diagnostic label for the production.
func (prod Production[K, V]) Label() string {
	switch prod.op { //nolint:exhaustive
	case opSequence:
		return "delimiter"
	case opPrefix:
		return "sigil"
	default:
		return "token"
	}
}

// CompileInto compiles a validated production into table.
func (prod Production[K, V]) CompileInto(table *ReadTable[K, V]) error {
	entry := table.entry(prod.kind)
	entry.setUnexpected(prod.Label())

	h := handler[K, V]{op: prod.op, read: prod.read}
	if err := entry.register(prod.kind, prod.trigger, h); err != nil {
		return err
	}
	if prod.op == opSequence && prod.trigger != prod.close {
		closeHandler := handler[K, V]{
			op: opClosing,
			read: func(r *Reader[K, V], tok core.Token[K]) (core.Node[V], error) {
				return core.Node[V]{}, r.ErrAt(tok.Loc, "unexpected closing %q", tok.Text())
			},
		}
		if err := entry.register(prod.kind, prod.close, closeHandler); err != nil {
			return err
		}
	}

	return nil
}

// Skip tells the reader to discard the current token and continue reading.
var Skip = errors.New("rad: SKIP") //nolint:revive,staticcheck

// Stop tells the reader to cease to process the input now.
var Stop = errors.New("rad: STOP") //nolint:revive,staticcheck

/////////////
// Compile //

// Compile validates productions and builds a readtable.
func Compile[K comparable, V any](prods ...Production[K, V]) (*ReadTable[K, V], error) {
	table := &ReadTable[K, V]{dispatch: make(map[K]*kindDispatcher[K, V], len(prods))}
	for _, prod := range prods {
		if err := prod.Validate(); err != nil {
			return nil, err
		}
		if err := prod.CompileInto(table); err != nil {
			return nil, err
		}
	}
	return table, nil
}

/////////////////////////
// Production builders //

type takeOne[K comparable, V any] = func(core.Token[K]) (V, error)
type takeAll[K comparable, V any] = func([]core.Node[V]) (V, error)
type takePref[K comparable, V any] = func(core.Token[K], core.Node[V]) (V, error)

// Atom defines a kind-level atom conversion.
func Atom[K comparable, V any](kind K, convert takeOne[K, V]) Production[K, V] {
	prod := Production[K, V]{op: opAtom, kind: kind}
	if convert == nil {
		prod.validationErr = errors.New("rad: nil atom converter")
	}
	prod.read = func(r *Reader[K, V], tok core.Token[K]) (core.Node[V], error) {
		v, err := convert(tok)
		if err != nil {
			return core.Node[V]{}, r.ErrAt(tok.Loc, "%w", err)
		}
		return core.Node[V]{Value: v, Loc: tok.Loc}, nil
	}
	return prod
}

// Sequence defines a variable-length delimited sequence.
// The slice given to build is only valid for the duration of build and must be copied if retained.
func Sequence[K comparable, V any](
	kind K, opener, closer string, build takeAll[K, V],
) Production[K, V] {
	prod := Production[K, V]{op: opSequence, kind: kind, trigger: opener, close: closer}
	if build == nil {
		prod.validationErr = errors.New("rad: nil sequence builder")
	}
	prod.read = func(r *Reader[K, V], tok core.Token[K]) (core.Node[V], error) {
		forms, closing, err := r.ReadDelimited(tok.Loc, kind, closer)
		if err != nil {
			return core.Node[V]{}, err
		}
		span := tok.Loc.Join(closing)
		v, err := build(forms)
		if err != nil {
			return core.Node[V]{}, r.ErrAt(span, "%w", err)
		}
		return core.Node[V]{Value: v, Loc: span}, nil
	}
	return prod
}

// Table defines a delimited table whose element count must be divisible by arity.
// The slice given to build is only valid for the duration of build and must be copied if retained.
func Table[K comparable, V any](
	kind K, opener, closer string, arity int, build takeAll[K, V],
) Production[K, V] {
	builder := func(forms []core.Node[V]) (V, error) {
		if len(forms)%arity != 0 {
			var zero V
			return zero, fmt.Errorf(
				"incomplete table literal %q: expected multiple of %d forms", closer, arity,
			)
		}
		return build(forms)
	}
	prod := Sequence(kind, opener, closer, builder)

	if arity <= 0 {
		prod.validationErr = fmt.Errorf("rad: invalid arity %d", arity)
	} else if build == nil {
		prod.validationErr = errors.New("rad: nil table builder")
	}
	return prod
}

// Prefix defines a sigil that expands the following form.
func Prefix[K comparable, V any](
	kind K, sigil string, expand takePref[K, V],
) Production[K, V] {
	prod := Production[K, V]{op: opPrefix, kind: kind, trigger: sigil}
	if expand == nil {
		prod.validationErr = errors.New("rad: nil prefix expander")
	}
	prod.read = func(r *Reader[K, V], tok core.Token[K]) (core.Node[V], error) {
		form, err := r.ReadForm()
		if err == Stop { //nolint:errorlint
			return core.Node[V]{}, r.ErrAt(tok.Loc, "dangling prefix %q (missing form)", tok.Text())
		}
		if err != nil {
			return core.Node[V]{}, err
		}

		here := tok.Loc.Join(form.Loc)
		v, err := expand(tok, form)
		if err != nil {
			return core.Node[V]{}, r.ErrAt(here, "%w", err)
		}
		return core.Node[V]{Value: v, Loc: here}, nil
	}
	return prod
}

// MacroFunc reads a form using the reader and the token that triggered the macro.
type MacroFunc[K comparable, V any] func(*Reader[K, V], core.Token[K]) (core.Node[V], error)

// Macro defines a first-class reader macro for a kind and optional text trigger.
func Macro[K comparable, V any](
	kind K, trigger string, read MacroFunc[K, V],
) Production[K, V] {
	prod := Production[K, V]{op: opMacro, kind: kind, trigger: trigger, read: read}
	if read == nil {
		prod.validationErr = errors.New("rad: nil reader macro")
	}
	return prod
}

///////////////
// Low level //
// handler and kindDispatcher.

// handler is the compiled form of a production, registered in a dispatch table.
type handler[K comparable, V any] struct {
	// op is the production operation performed by this handler.
	op prodOp
	// read consumes the reader and the triggering token to build a value.
	read func(*Reader[K, V], core.Token[K]) (core.Node[V], error)
}

// kindDispatcher groups the handlers registered for a single token kind.
type kindDispatcher[K comparable, V any] struct {
	// text maps token text to the handler registered for it.
	text map[string]handler[K, V]
	// fallback handles tokens of this kind that match no text handler.
	fallback *handler[K, V]
	// unexpected labels the kind in diagnostics when no handler matches.
	unexpected string
}

// setUnexpected records the diagnostic label for the kind, generalizing to "token" when the kind
// serves multiple roles.
func (entry *kindDispatcher[K, V]) setUnexpected(label string) {
	if entry.unexpected == "" {
		entry.unexpected = label
	} else if entry.unexpected != label {
		entry.unexpected = "token"
	}
}

// register installs a handler for (kind, trigger), rejecting conflicting productions.
func (entry *kindDispatcher[K, V]) register(
	kind K, trigger string, h handler[K, V],
) error {
	if trigger == "" {
		if entry.fallback != nil {
			return fmt.Errorf("rad: duplicate kind-level production for %v", kind)
		}
		entry.fallback = &h
		return nil
	}
	if entry.text == nil {
		entry.text = make(map[string]handler[K, V])
	}
	if previous, ok := entry.text[trigger]; ok {
		if previous.op == opClosing && h.op == opClosing {
			return nil
		}
		if previous.op == opClosing {
			msg := "rad: production (%v, %q) conflicts with a closing delimiter"
			return fmt.Errorf(msg, kind, trigger)
		}
		return fmt.Errorf("rad: duplicate text production (%v, %q)", kind, trigger)
	}
	entry.text[trigger] = h
	return nil
}
