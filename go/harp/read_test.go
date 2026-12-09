//nolint:errorlint
//revive:disable:cognitive-complexity,cyclomatic,function-length,line-length-limit
package harp_test

import (
	"testing"

	"github.com/mooss/bagend/go/assert"
	"github.com/mooss/bagend/go/fun"
	"github.com/mooss/bagend/go/fun/eager/lie"
	"github.com/mooss/harper/go/core"
	"github.com/mooss/harper/go/harp"
	"github.com/mooss/harper/go/harp/typ"
	"github.com/mooss/harper/go/rad"
)

type PO = assert.Case[string, any]
type PA = assert.Case[string, []any]

// Node builders for location-free expectations.
func mkint(n int) typ.Syntax         { return typ.Syntax{Value: typ.Int(n)} }
func mkstr(s string) typ.Syntax      { return typ.Syntax{Value: typ.String(s)} }
func mksym(s string) typ.Syntax      { return typ.Syntax{Value: typ.Symbol(s)} }
func mkkw(s string) typ.Syntax       { return typ.Syntax{Value: typ.Keyword(s)} }
func mkbool(b bool) typ.Syntax       { return typ.Syntax{Value: typ.Bool(b)} }
func mklist(nodes ...any) typ.Syntax { return typ.Syntax{Value: typ.List(nodes)} }

// stripLoc returns node with its location cleared and, recursively, the locations of nested list
// elements, so parsed values can be compared against location-free expectations.
func stripLoc(node typ.Syntax) typ.Syntax {
	if list, isList := node.Value.(typ.List); isList {
		node.Value = typ.List(lie.Map(asLoclessSyntax, list))
	}
	node.Loc = core.Loc{}
	return node
}

func asLoclessSyntax(node any) any {
	if syn, isSyn := node.(typ.Syntax); isSyn {
		return stripLoc(syn)
	}
	return typ.Syntax{Value: node}
}

// stripNodes strips the locations of every node in the slice.
func stripNodes(nodes []typ.Syntax) []any {
	return lie.Map(fun.Box(stripLoc), nodes)
}

func checkOne(a assert.A, c PO) {
	a.Helper()
	got, err := harp.ParseOne(src(c.Input))
	if c.WantErr {
		a.MustError(err)
		return
	}
	a.NoError(err)
	a.Equal(stripLoc(got), c.Want)
}

func checkAll(a assert.A, c PA) {
	a.Helper()
	got, err := harp.ParseAll(src(c.Input))
	if c.WantErr {
		a.MustError(err)
		return
	}
	a.NoError(err)
	a.Equal(stripNodes(got), c.Want)
}

func TestParseOneAtoms(t *testing.T) {
	a := assert.New(t)
	a.RunCases("atoms", checkOne,
		PO{Name: "zero", Input: "0", Want: mkint(0)},
		PO{Name: "int", Input: "42", Want: mkint(42)},
		PO{Name: "int leading zeros", Input: "007", Want: mkint(7)},
		PO{Name: "int large", Input: "1234567890", Want: mkint(1234567890)},
		PO{Name: "int surrounding space", Input: "  7  ", Want: mkint(7)},
		PO{Name: "int newline", Input: "\n99\n", Want: mkint(99)},

		PO{Name: "empty string", Input: `""`, Want: mkstr("")},
		PO{Name: "simple string", Input: `"hello"`, Want: mkstr("hello")},
		PO{Name: "string with spaces", Input: `"a b c"`, Want: mkstr("a b c")},
		PO{Name: "string escaped quote", Input: `"a\"b"`, Want: mkstr(`a"b`)},
		PO{Name: "string escaped backslash", Input: `"a\\b"`, Want: mkstr(`a\b`)},
		PO{Name: "string escaped newline", Input: `"a\nb"`, Want: mkstr("a\nb")},
		PO{Name: "string escaped tab", Input: `"a\tb"`, WantErr: true},

		PO{Name: "symbol", Input: "foo", Want: mksym("foo")},
		PO{Name: "symbol with dash", Input: "foo-bar", Want: mksym("foo-bar")},
		PO{Name: "symbol plus", Input: "+", Want: mksym("+")},
		PO{Name: "symbol star", Input: "*", Want: mksym("*")},
		PO{Name: "symbol with digits", Input: "a1", Want: mksym("a1")},
		PO{Name: "symbol true prefix", Input: "trueX", Want: mksym("trueX")},
		PO{Name: "symbol false prefix", Input: "falsey", Want: mksym("falsey")},
		PO{Name: "symbol question", Input: "foo?", Want: mksym("foo?")},

		PO{Name: "true", Input: "true", Want: mkbool(true)},
		PO{Name: "false", Input: "false", Want: mkbool(false)},

		PO{Name: "keyword", Input: ":foo", Want: mkkw("foo")},
		PO{Name: "keyword dash", Input: ":foo-bar", Want: mkkw("foo-bar")},
		PO{Name: "keyword single char", Input: ":a", Want: mkkw("a")},
	)
}

func TestParseOneLists(t *testing.T) {
	a := assert.New(t)
	a.RunCases("lists", checkOne,
		PO{Name: "empty", Input: "()", Want: mklist()},
		PO{Name: "empty spaced", Input: "( )", Want: mklist()},
		PO{Name: "empty multiline", Input: "(\n)", Want: mklist()},
		PO{Name: "single int", Input: "(1)", Want: mklist(mkint(1))},
		PO{Name: "two ints", Input: "(1 2)", Want: mklist(mkint(1), mkint(2))},
		PO{Name: "many ints", Input: "(1 2 3 4)", Want: mklist(mkint(1), mkint(2), mkint(3), mkint(4))},
		PO{Name: "nested empty", Input: "(())", Want: mklist(mklist())},
		PO{Name: "nested", Input: "((1) (2 3))", Want: mklist(mklist(mkint(1)), mklist(mkint(2), mkint(3)))},
		PO{Name: "deep nest", Input: "(((((1)))))", Want: mklist(mklist(mklist(mklist(mklist(mkint(1))))))},
		PO{Name: "mixed", Input: `(1 "a" foo :k true false)`, Want: mklist(mkint(1), mkstr("a"), mksym("foo"), mkkw("k"), mkbool(true), mkbool(false))},
		PO{Name: "whitespace", Input: "  (  1   2  )  ", Want: mklist(mkint(1), mkint(2))},
		PO{Name: "newlines", Input: "(1\n2\n3)", Want: mklist(mkint(1), mkint(2), mkint(3))},
		PO{Name: "list of lists strings", Input: `(("a" "b") ("c"))`, Want: mklist(mklist(mkstr("a"), mkstr("b")), mklist(mkstr("c")))},
		PO{Name: "single symbol", Input: "(foo)", Want: mklist(mksym("foo"))},
		PO{Name: "quote inside", Input: "('a 'b)", Want: mklist(mklist(mksym("quote"), mksym("a")), mklist(mksym("quote"), mksym("b")))},
	)
}

func TestParseQuote(t *testing.T) {
	a := assert.New(t)
	a.RunCases("quote", checkOne,
		PO{Name: "quote sym", Input: "'a", Want: mklist(mksym("quote"), mksym("a"))},
		PO{Name: "quote int", Input: "'1", Want: mklist(mksym("quote"), mkint(1))},
		PO{Name: "quote string", Input: `'"hi"`, Want: mklist(mksym("quote"), mkstr("hi"))},
		PO{Name: "quote true", Input: "'true", Want: mklist(mksym("quote"), mkbool(true))},
		PO{Name: "quote keyword", Input: "':k", Want: mklist(mksym("quote"), mkkw("k"))},
		PO{Name: "quote empty", Input: "'()", Want: mklist(mksym("quote"), mklist())},
		PO{Name: "quote list", Input: "'(1 2)", Want: mklist(mksym("quote"), mklist(mkint(1), mkint(2)))},
		PO{Name: "double quote", Input: "''a", Want: mklist(mksym("quote"), mklist(mksym("quote"), mksym("a")))},
		PO{Name: "triple quote", Input: "'''a", Want: mklist(mksym("quote"), mklist(mksym("quote"), mklist(mksym("quote"), mksym("a"))))},
		PO{Name: "quote with space", Input: "' a", Want: mklist(mksym("quote"), mksym("a"))},
		PO{Name: "quote list spaced", Input: "' (1 2)", Want: mklist(mksym("quote"), mklist(mkint(1), mkint(2)))},
		PO{Name: "quote nested list", Input: "'((1) 2)", Want: mklist(mksym("quote"), mklist(mklist(mkint(1)), mkint(2)))},
		PO{Name: "quote in list", Input: "('a)", Want: mklist(mklist(mksym("quote"), mksym("a")))},
		PO{Name: "list quoted tail", Input: "(a 'b c)", Want: mklist(mksym("a"), mklist(mksym("quote"), mksym("b")), mksym("c"))},
	)
}

func TestParseOneErrors(t *testing.T) {
	a := assert.New(t)
	a.RunCases("parse one errors", checkOne,
		PO{Name: "empty", Input: "", WantErr: true},
		PO{Name: "blank", Input: "   ", WantErr: true},
		PO{Name: "newline only", Input: "\n", WantErr: true},
		PO{Name: "unbalanced open", Input: "(", WantErr: true},
		PO{Name: "unbalanced body", Input: "(1 2", WantErr: true},
		PO{Name: "unbalanced nested", Input: "((1)", WantErr: true},
		PO{Name: "unexpected close", Input: ")", WantErr: true},
		PO{Name: "close in list?", Input: "(1 2))", WantErr: true},
		PO{Name: "extra close", Input: "((1)))", WantErr: true},
		PO{Name: "dangling quote", Input: "'", WantErr: true},
		PO{Name: "dangling quote space", Input: "'   ", WantErr: true},
		PO{Name: "dangling quote open", Input: "'(", WantErr: true},
		PO{Name: "quote unbalanced", Input: "'(1 2", WantErr: true},
		PO{Name: "leftover two forms", Input: "1 2", WantErr: true},
		PO{Name: "leftover list sym", Input: "(1) a", WantErr: true},
		PO{Name: "unterminated string", Input: `"hi`, WantErr: true},
		PO{Name: "single dquote", Input: `"`, WantErr: true},
	)
}

func TestParseAll(t *testing.T) {
	a := assert.New(t)
	a.RunCases("parse all", checkAll,
		PA{Name: "empty", Input: "", Want: nil},
		PA{Name: "blank", Input: "   \n\t  ", Want: nil},
		PA{Name: "one int", Input: "1", Want: []any{mkint(1)}},
		PA{Name: "two ints", Input: "1 2", Want: []any{mkint(1), mkint(2)}},
		PA{Name: "newlines", Input: "1\n2\n3", Want: []any{mkint(1), mkint(2), mkint(3)}},
		PA{Name: "mixed", Input: `foo 1 "a" :k true`, Want: []any{mksym("foo"), mkint(1), mkstr("a"), mkkw("k"), mkbool(true)}},
		PA{Name: "two lists", Input: "(1) (2)", Want: []any{mklist(mkint(1)), mklist(mkint(2))}},
		PA{Name: "list and atom", Input: "(1 2) 3 'a", Want: []any{mklist(mkint(1), mkint(2)), mkint(3), mklist(mksym("quote"), mksym("a"))}},
		PA{Name: "quotes", Input: "'a 'b", Want: []any{mklist(mksym("quote"), mksym("a")), mklist(mksym("quote"), mksym("b"))}},
		PA{Name: "nested lists", Input: "((1) (2)) ((3))", Want: []any{mklist(mklist(mkint(1)), mklist(mkint(2))), mklist(mklist(mkint(3)))}},
	)
}

func TestParseAllErrors(t *testing.T) {
	a := assert.New(t)
	a.RunCases("parse all errors", checkAll,
		PA{Name: "unbalanced", Input: "(", WantErr: true},
		PA{Name: "unbalanced trailing", Input: "1 (2", WantErr: true},
		PA{Name: "unexpected close", Input: ")", WantErr: true},
		PA{Name: "unexpected close after", Input: "1 )", WantErr: true},
		PA{Name: "dangling quote", Input: "1 '", WantErr: true},
		PA{Name: "unterminated string", Input: `"oops`, WantErr: true},
		PA{Name: "extra close", Input: "(1))", WantErr: true},
	)
}

func TestQuoteEqualsExplicit(t *testing.T) {
	a := assert.New(t)
	inputs := [][2]string{
		{"'a", "(quote a)"},
		{"'1", "(quote 1)"},
		{`'"x"`, `(quote "x")`},
		{"'(1 2)", "(quote (1 2))"},
		{"''a", "(quote (quote a))"},
	}
	for _, pair := range inputs {
		quoted, err1 := harp.ParseOne(src(pair[0]))
		a.NoError(err1)
		explicit, err2 := harp.ParseOne(src(pair[1]))
		a.NoError(err2)
		a.Equal(stripLoc(quoted), stripLoc(explicit))
	}
}

func TestReadStrReader(t *testing.T) {
	a := assert.New(t)

	a.Run("empty done", func(a assert.A) {
		r, err := harp.ReadSource(src(""))
		a.NoError(err)
		if r == nil {
			a.Fatal("nil reader")
		}
		if !r.Done() {
			a.Fatal("expected Done")
		}
		if got := r.Rest(); len(got) != 0 {
			a.Fatalf("expected no rest, got %#v", got)
		}
		_, err = r.ReadForm()
		if err != rad.Stop {
			a.Fatalf("expected EOF, got %v", err)
		}
	})

	a.Run("single form", func(a assert.A) {
		r := a.Must(harp.ReadSource(src("42")))
		if r.Done() {
			a.Fatal("unexpected Done")
		}
		v := a.Must(r.ReadForm())
		a.Equal(stripLoc(v), mkint(42))
		if !r.Done() {
			a.Fatal("expected Done after read")
		}
		_, err := r.ReadForm()
		if err != rad.Stop {
			a.Fatalf("expected EOF, got %v", err)
		}
	})

	a.Run("rest shrinks", func(a assert.A) {
		r := a.Must(harp.ReadSource(src("1 2 3")))
		if l := len(r.Rest()); l != 3 {
			a.Fatalf("rest len = %d, want 3", l)
		}
		v1 := a.Must(r.ReadForm())
		a.Equal(stripLoc(v1), mkint(1))
		if l := len(r.Rest()); l != 2 {
			a.Fatalf("rest len = %d, want 2", l)
		}
		v2 := a.Must(r.ReadForm())
		a.Equal(stripLoc(v2), mkint(2))
		v3 := a.Must(r.ReadForm())
		a.Equal(stripLoc(v3), mkint(3))
		if !r.Done() {
			a.Fatal("expected Done")
		}
	})

	a.Run("peek next", func(a assert.A) {
		r := a.Must(harp.ReadSource(src("1 2")))
		p1 := r.Peek()
		if p1.Text() != "1" {
			a.Fatalf("peek = %q, want %q", p1.Text(), "1")
		}
		if r.Done() {
			a.Fatal("peek advanced input")
		}
		n1 := r.Next()
		a.Equal(n1, p1)
		p2 := r.Peek()
		if p2.Text() != "2" {
			a.Fatalf("peek = %q, want %q", p2.Text(), "2")
		}
		v := a.Must(r.ReadForm())
		a.Equal(stripLoc(v), mkint(2))
		if !r.Done() {
			a.Fatal("expected Done")
		}
	})

	a.Run("tokenize error", func(a assert.A) {
		_, err := harp.ReadSource(src(`"unterminated`))
		a.MustError(err)
	})

	a.Run("reader sees tokens", func(a assert.A) {
		r := a.Must(harp.ReadSource(src("(a 'b)")))
		v := a.Must(r.ReadForm())
		a.Equal(stripLoc(v), mklist(mksym("a"), mklist(mksym("quote"), mksym("b"))))
	})

	a.Run("error contains shape", func(a assert.A) {
		r := a.Must(harp.ReadSource(src(")")))
		_, err := r.ReadForm()
		a.MustError(err)
		a.ErrorContains(err, "shape")
		_, err = harp.ParseOne(src("("))
		a.ErrorContains(err, "shape")
		_, err = harp.ParseOne(src("'"))
		a.ErrorContains(err, "shape")
	})
}

func TestParseOneVsParseAll(t *testing.T) {
	a := assert.New(t)
	a.Run("one equals first of all", func(a assert.A) {
		for _, input := range []string{"1", "foo", `"hi"`, "(1 2)", "'a", ":k", "true"} {
			one := a.Must(harp.ParseOne(src(input)))
			all := a.Must(harp.ParseAll(src(input)))
			if len(all) != 1 {
				a.Fatalf("ParseAll(%q) len = %d, want 1", input, len(all))
			}
			a.Equal(one, all[0])
		}
	})
}
