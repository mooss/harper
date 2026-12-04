package rad

import (
	"errors"
	"fmt"

	"github.com/mooss/harper/go/core"
)

// ruleOp discriminates the kind of a grammar rule (atom, sequence, table, or prefix).
type ruleOp int

// Rule operations supported by a dialect.
const (
	// opAtom converts a single token into a value with an atom function.
	opAtom ruleOp = iota
	// opSequence collects a variable-length run of forms between delimiters.
	opSequence
	// opTable collects a delimited run of forms whose count is a multiple of the arity.
	opTable
	// opPrefix applies a transform to the single form following a sigil.
	opPrefix
)

// Rule is a single grammar rule declared by a dialect; only the fields relevant to its op are used.
type Rule[K comparable, V any] struct {
	// op selects which of the other fields are meaningful for this rule.
	op ruleOp
	// kind is the token type the rule matches or produces.
	kind K
	// open is the opening delimiter for sequence and table rules.
	open string
	// close is the closing delimiter for sequence and table rules.
	close string
	// sigil is the prefix marker for prefix rules.
	sigil string
	// arity is the fixed form-count divisor for table rules.
	arity int
	// atomFn converts an atom token into a value for atom rules.
	atomFn func(core.Token[K]) (V, error)
	// build assembles the collected forms into a value for sequence and table rules.
	build func([]V) (V, error)
	// expand transforms the operand form for prefix rules.
	expand func(V) (V, error)
}

// Dialect is an ordered set of rules describing a language grammar.
type Dialect[K comparable, V any] struct {
	// Rules is the ordered grammar definition of the dialect.
	Rules []Rule[K, V]
}

// openSpec holds the compiled data of a sequence or table rule, keyed by its opening delimiter.
type openSpec[K comparable, V any] struct {
	// close is the closing delimiter expected after the opening one.
	close string
	// kind is the kind reported for the rule (used to match closing tokens).
	kind K
	// isTable distinguishes fixed-arity table rules from variable sequences.
	isTable bool
	// arity is the required form-count divisor when isTable is true.
	arity int
	// build assembles the collected forms into a value.
	build func([]V) (V, error)
}

// token is the lookup key for open delimiters and prefix sigils.
type token[Kind comparable] struct {
	// kind is the expected token type.
	kind Kind
	// value is the expected token text (delimiter or sigil).
	value string
}

// Spec is a compiled dialect: lookup tables mapping tokens to the parse and build actions of the rules.
type Spec[K comparable, V any] struct {
	// atoms maps atom kinds to their token-to-value conversion functions.
	atoms map[K]func(core.Token[K]) (V, error)
	// opens maps (kind, opening delimiter) tokens to their compiled specs.
	opens map[token[K]]openSpec[K, V]
	// prefixes maps (kind, sigil) tokens to their operand transforms.
	prefixes map[token[K]]func(V) (V, error)
	// delimKinds reports kinds that act as delimiters.
	delimKinds map[K]bool
	// prefixKinds reports kinds that act as sigils.
	prefixKinds map[K]bool
	// closes reports closing delimiter texts.
	closes map[string]bool
}

// Atom defines an atomic value rule for kind using fn to convert a token.
func Atom[K comparable, V any](kind K, fn func(core.Token[K]) (V, error)) Rule[K, V] {
	return Rule[K, V]{op: opAtom, kind: kind, atomFn: fn}
}

// Sequence defines a variable-length delimited sequence rule.
func Sequence[K comparable, V any](
	kind K, open, until string, build func([]V) (V, error),
) Rule[K, V] {
	return Rule[K, V]{op: opSequence, kind: kind, open: open, close: until, build: build}
}

// Table defines a fixed-arity delimited table rule.
func Table[K comparable, V any](
	kind K, open, until string, arity int, build func([]V) (V, error),
) Rule[K, V] {
	return Rule[K, V]{op: opTable, kind: kind, open: open, close: until, arity: arity, build: build}
}

// Prefix defines a sigil prefix rule using expand to transform the operand.
func Prefix[K comparable, V any](kind K, sigil string, expand func(V) (V, error)) Rule[K, V] {
	return Rule[K, V]{op: opPrefix, kind: kind, sigil: sigil, expand: expand}
}

// Compile validates the dialect rules and builds a Spec for parsing.
//
//revive:disable:cognitive-complexity,cyclomatic,line-length-limit
func (d Dialect[K, V]) Compile() (*Spec[K, V], error) {
	res := &Spec[K, V]{
		atoms:       make(map[K]func(core.Token[K]) (V, error)),
		opens:       make(map[token[K]]openSpec[K, V]),
		prefixes:    make(map[token[K]]func(V) (V, error)),
		delimKinds:  make(map[K]bool),
		prefixKinds: make(map[K]bool),
		closes:      make(map[string]bool),
	}
	for _, rule := range d.Rules {
		switch rule.op {
		case opAtom:
			if _, ok := res.atoms[rule.kind]; ok {
				return nil, fmt.Errorf("rad: duplicate atom kind %v", rule.kind)
			}
			res.atoms[rule.kind] = rule.atomFn
		case opSequence:
			if rule.open == "" {
				return nil, errors.New("rad: empty open")
			}
			if rule.close == "" {
				return nil, errors.New("rad: empty close")
			}
			key := token[K]{rule.kind, rule.open}
			if _, ok := res.opens[key]; ok {
				return nil, fmt.Errorf("rad: duplicate open (%v, %q)", rule.kind, rule.open)
			}
			res.opens[key] = openSpec[K, V]{close: rule.close, kind: rule.kind,
				isTable: false, arity: 0, build: rule.build}
			res.delimKinds[rule.kind] = true
			res.closes[rule.close] = true
		case opTable:
			if rule.open == "" {
				return nil, errors.New("rad: empty open")
			}
			if rule.close == "" {
				return nil, errors.New("rad: empty close")
			}
			if rule.arity <= 0 {
				return nil, fmt.Errorf("rad: invalid arity %d", rule.arity)
			}
			key := token[K]{rule.kind, rule.open}
			if _, ok := res.opens[key]; ok {
				return nil, fmt.Errorf("rad: duplicate open (%v, %q)", rule.kind, rule.open)
			}
			res.opens[key] = openSpec[K, V]{close: rule.close, kind: rule.kind,
				isTable: true, arity: rule.arity, build: rule.build}
			res.delimKinds[rule.kind] = true
			res.closes[rule.close] = true
		case opPrefix:
			if rule.sigil == "" {
				return nil, errors.New("rad: empty sigil")
			}
			key := token[K]{rule.kind, rule.sigil}
			if _, ok := res.prefixes[key]; ok {
				return nil, fmt.Errorf("rad: duplicate sigil (%v, %q)", rule.kind, rule.sigil)
			}
			res.prefixes[key] = rule.expand
			res.prefixKinds[rule.kind] = true
		default:
			return nil, fmt.Errorf("unknown rule op: %v", rule)
		}
	}
	return res, nil
}
