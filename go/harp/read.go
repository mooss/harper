package harp

import (
	"errors"
	"math/bits"
	"strconv"

	"github.com/mooss/bagend/go/damn"
	"github.com/mooss/bagend/go/fun"
	"github.com/mooss/bagend/go/fun/eager/lie"
	"github.com/mooss/harper/go/core"
	"github.com/mooss/harper/go/harp/typ"
	"github.com/mooss/harper/go/lib"
	"github.com/mooss/harper/go/rad"
)

var prods = []rad.Production[Kind, any]{
	rad.Atom(KindInt, mkInt),
	rad.Atom(KindDQS, mkStr),
	rad.Atom(KindSymbol, mkSym),
	rad.Sequence(KindDelimiter, "(", ")", mkLst),
	rad.Prefix(KindSigil, "'", apply("quote")),
}
var grammar = damn.Must(rad.Compile(prods...))

func ReadSource(src *core.Source) (*rad.Reader[Kind, any], error) {
	toks, err := Tokenize(src)
	return grammar.NewReader(toks), err
}

func ParseOne(src *core.Source) (typ.Syntax, error) {
	toks, err := Tokenize(src)
	if err != nil {
		return typ.Syntax{}, err
	}
	return grammar.ParseOne(toks)
}

func ParseAll(src *core.Source) ([]typ.Syntax, error) {
	toks, err := Tokenize(src)
	if err != nil {
		return nil, err
	}
	return grammar.ParseAll(toks)
}

//////////////
// Builders //

// apply wraps the next form within a list application starting with the given symbol.
func apply(sym string) func(core.Token[Kind], typ.Syntax) (any, error) {
	return func(tok core.Token[Kind], n typ.Syntax) (any, error) {
		call := typ.Syntax{Value: typ.Symbol(sym), Loc: tok.Loc}
		return typ.List{call, n}, nil
	}
}

// mkInt constructs an int from the given input token.
func mkInt(tok Token) (any, error) {
	i, err := strconv.ParseInt(tok.Text(), 10, bits.UintSize)
	return typ.Int(i), damn.Qualify(errors.Unwrap(err), "int")
}

// mkLst wraps a sequence of elements into a list.
func mkLst(elements []typ.Syntax) (any, error) {
	// TODO: Provide a sequence in the rad API to avoid the double allocation.
	return typ.List(lie.Map(fun.Erase, elements)), nil
}

// mkStr constructs a string from the given input token.
func mkStr(tok Token) (any, error) {
	s, err := lib.Unquote(tok.Text())
	return typ.String(s), err
}

// mkSym constructs a symbol from the given input token, handling true, false and keywords as
// special cases.
func mkSym(tok Token) (any, error) {
	text := tok.Text()
	switch text {
	case "true":
		return typ.Bool(true), nil
	case "false":
		return typ.Bool(false), nil
	}
	if len(text) > 0 && text[0] == ':' {
		return typ.Keyword(text[1:]), nil
	}
	return typ.Symbol(text), nil
}
