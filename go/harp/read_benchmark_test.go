package harp

import (
	"math/rand"
	"strconv"
	"strings"
	"testing"

	"github.com/mooss/harper/go/core"
)

// The benchmarks in this file measure the efficiency of the reader pipeline
// (tokenize + read) on realistic Harp source code. The dialect compilation is
// performed once at package level and therefore excluded from the measurements.

// benchSymbols is the vocabulary of function and variable symbols used by the
// synthetic data generator.
var benchSymbols = []string{
	"def", "lambda", "let", "if", "cond", "list", "cons", "head", "tail", "map",
	"reduce", "filter", "apply", "empty?", "not", "and", "or", "+", "-", "*", "/",
	"<", ">", "=", "fib", "double", "foldl", "foldr", "identity", "compose",
}

// benchKeywords is the vocabulary of keywords used by the synthetic data generator.
var benchKeywords = []string{":name", ":value", ":key", ":type", ":flag", ":user"}

// benchStrings is the vocabulary of string literals used by the synthetic data generator.
var benchStrings = []string{"alpha", "beta-1", "the quick brown fox", "x"}

// genAtom picks a plausible atom (symbol, number, string or keyword) at random.
func genAtom(r *rand.Rand) string {
	switch r.Intn(6) {
	case 0, 1:
		return benchSymbols[r.Intn(len(benchSymbols))]
	case 2:
		return strconv.Itoa(r.Intn(2000) - 1000)
	case 3:
		return `"` + benchStrings[r.Intn(len(benchStrings))] + `"`
	case 4:
		return benchKeywords[r.Intn(len(benchKeywords))]
	default:
		return strconv.Itoa(r.Intn(100))
	}
}

// genForm builds one pseudorandom form of at most the given nesting depth.
func genForm(r *rand.Rand, depth int) string {
	if depth <= 0 {
		return genAtom(r)
	}
	switch r.Intn(8) {
	case 0, 1, 2:
		return genAtom(r)
	case 3, 4:
		// Quote of a nested form.
		return "'" + genForm(r, depth-1)
	default:
		n := 1 + r.Intn(6)
		parts := make([]string, 0, n+1)
		parts = append(parts, benchSymbols[r.Intn(len(benchSymbols))])
		for range n {
			parts = append(parts, genForm(r, depth-1))
		}
		return "(" + strings.Join(parts, " ") + ")"
	}
}

// genCode generates count pseudorandom top-level forms joined by newlines.
func genCode(r *rand.Rand, count, depth int) string {
	parts := make([]string, count)
	for i := range parts {
		parts[i] = genForm(r, depth)
	}
	return strings.Join(parts, "\n")
}

// handcraftedSnippet is a small, hand-written Harp program exercising every construct of the reader
// dialect (ints, strings, symbols, keywords, lists, nested lists and quoted forms).
const handcraftedSnippet = `(def double (lambda (x) (* x 2)))
(def map (lambda (f xs)
  (if (empty? xs)
      (list)
      (cons (f (head xs)) (map f (tail xs))))))
(let ((answer 42)) (quote (answer :answer "42" 42 -42)))
'(1 2 3 (4 5 (6 7)) "eight" :nine)
(foldl + 0 (map double (list 1 2 3 4 5)))`

// readAll runs the full read pipeline (tokenize + read) on code b.N times.
func readAll(b *testing.B, code string) {
	b.Helper()
	src := core.NewSource("bench.harp", code)
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		reader, err := ReadSource(src)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := reader.ReadAll(); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkReaderSynthetic measures the reader on generated pseudorandom code of increasing size
// and nesting complexity.
func BenchmarkReaderSynthetic(b *testing.B) {
	for _, size := range []struct {
		name  string
		forms int
		depth int
	}{
		{"small-shallow", 10, 3},
		{"medium-shallow", 1000, 3},
		{"medium-deep", 1000, 8},
		{"large-shallow", 100000, 3},
		{"large-deep", 100000, 8},
	} {
		b.Run(size.name, func(b *testing.B) {
			r := rand.New(rand.NewSource(42)) //nolint:gosec // deterministic benchmark data
			code := genCode(r, size.forms, size.depth)
			b.SetBytes(int64(len(code)))
			readAll(b, code)
		})
	}
}

// BenchmarkReaderHandcrafted measures the reader on hand-written Harp code
// repeated to reach the desired input size.
func BenchmarkReaderHandcrafted(b *testing.B) {
	for _, n := range []struct {
		name    string
		repeats int
	}{
		{"single", 1},
		{"x100", 100},
		{"x10000", 10000},
	} {
		b.Run(n.name, func(b *testing.B) {
			var sb strings.Builder
			for i := 0; i < n.repeats; i++ {
				sb.WriteString(handcraftedSnippet)
				sb.WriteString("\n")
			}
			code := sb.String()
			b.SetBytes(int64(len(code)))
			readAll(b, code)
		})
	}
}

// nested builds a form nested depth levels deep, e.g. (((leaf))).
func nested(depth int) string {
	var sb strings.Builder
	for range depth {
		sb.WriteString("(")
	}
	sb.WriteString("leaf")
	for range depth {
		sb.WriteString(")")
	}
	return sb.String()
}

// BenchmarkReaderNested measures the reader on deeply nested hand-crafted
// sequences, stressing the recursive descent of the reader.
func BenchmarkReaderNested(b *testing.B) {
	for _, depth := range []int{10, 100, 1000} {
		b.Run(strconv.Itoa(depth), func(b *testing.B) {
			code := nested(depth)
			b.SetBytes(int64(len(code)))
			readAll(b, code)
		})
	}
}
