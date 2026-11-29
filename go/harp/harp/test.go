package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/mooss/bagend/go/fun"
	"github.com/mooss/bagend/go/fun/eager/lie"
	"github.com/mooss/bagend/go/fun/seq"
	"github.com/mooss/bagend/go/obj/ostr"
	"github.com/mooss/harper/go/harp/typ"
)

// asrtprf is the prefix starting a test assertion.
const asrtprf = ostr.Str("; => ")

// execTests parses a Harp test program and executes the tests in the given environment.
// Returns an error when the test are not properly formatted, not when they fail.
func execTests(input string, envr *typ.Env) (testResults, error) {
	cases, err := parseTests(input)
	if err != nil {
		return nil, err
	}

	run := func(tc testCase) testResult { return tc.run(envr) }
	return lie.Map(run, cases), nil
}

// runTests executes Harp tests in the given environment and displays the results.
func runTests(tests string, envr *typ.Env) error {
	results, err := execTests(tests, envr)
	if err != nil {
		return err
	}

	fmt.Print(results.Summary())
	if failed := results.Failed(); failed > 0 {
		return fmt.Errorf("%d test failure(s)", failed)
	}
	return nil
}

//////////////
// testCase //

type testCase struct {
	source   string
	expected string
}

func newCase(lines []string) (testCase, error) {
	if len(lines) < 2 {
		msg := "invalid test case, expected at least two lines, got %d (%v)"
		return testCase{}, fmt.Errorf(msg, len(lines), lines)
	}

	expected, wasAssert := asrtprf.CutLeft(lines[len(lines)-1])
	if !wasAssert {
		msg := "invalid test case, last line is not an assertion starting with %#q"
		return testCase{}, fmt.Errorf(msg, asrtprf)
	}

	return testCase{strings.Join(lines[:len(lines)-1], "\n"), expected}, nil
}

func parseTests(input string) ([]testCase, error) {
	groups := seq.SplitAfter(asrtprf.IsPrefix, strings.SplitSeq(input, "\n"))
	finalLine := func(s []string) bool { return len(s) == 1 && len(s[0]) == 0 }
	groups = seq.Filter(fun.Not(finalLine), groups) // The final empty line must be ignored.
	return lie.CollectE(seq.Map2(newCase, groups))
}

func (tc testCase) run(envr *typ.Env) testResult {
	res := testResult{testCase: tc}
	res.got, res.err = rep(tc.source, envr)
	return res
}

///////////////////
// testResult(s) //

type testResult struct {
	testCase
	got string
	err error
}

func (tr testResult) Passed() bool { return tr.err == nil && tr.got == tr.expected }

func (tr testResult) writeSummary(summary *strings.Builder, i int) {
	if tr.Passed() {
		fmt.Fprintf(summary, "test %d: PASS\n", i+1)
		return
	}

	fmt.Fprintf(summary, "test %d: FAIL\n", i+1)
	if tr.err != nil {
		fmt.Fprintf(summary, "  error: %s\n", tr.err)
		return
	}
	fmt.Fprintf(summary, "  expected: %s\n  got:      %s\n", tr.expected, tr.got)
}

type testResults []testResult

func (trs testResults) Failed() int {
	return seq.Count(fun.Not(testResult.Passed), slices.Values(trs))
}

func (trs testResults) Summary() string {
	var summary strings.Builder
	for i, result := range trs {
		result.writeSummary(&summary, i)
	}
	passed := len(trs) - trs.Failed()
	fmt.Fprintf(&summary, "%d/%d tests passed\n", passed, len(trs))
	return summary.String()
}
