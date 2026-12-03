package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/mooss/bagend/go/fun"
	"github.com/mooss/bagend/go/fun/eager/lie"
	"github.com/mooss/bagend/go/fun/seq"
	"github.com/mooss/bagend/go/obj/ostr"
	"github.com/mooss/harper/go/core"
	"github.com/mooss/harper/go/harp/typ"
)

// assertPrf is the prefix starting a test assertion.
const assertPrf = ostr.Str("; => ")

// assertErrPrf is the prefix starting a test error assertion.
const assertErrPrf = ostr.Str("; =>err ")

// assertLocErrPrf is the prefix starting a located test error assertion.
const assertLocErrPrf = ostr.Str("; =>err@ ")

////////////////
// testConfig //

type testConfig struct {
	verbose bool
	envr    *typ.Env
}

type testFile struct {
	filename string
	cases    []testCase
}

// parse parses the given file content as Harp tests.
// Returns an error when the file cannot be executed as a Harp test.
func (testConfig) parse(source *core.Source) (testFile, error) {
	cases, err := parseTests(source)
	if err != nil {
		return testFile{}, fmt.Errorf("%s: %w", source.Filename, err)
	}
	return testFile{filename: source.Filename, cases: cases}, nil
}

// exec executes the given test cases in a copy of the configured environment.
func (cfg testConfig) exec(cases []testCase) []testResult {
	envr := cfg.envr.Nest(nil)
	run := func(tc testCase) testResult { return tc.run(envr) }
	return lie.Map(run, cases)
}

func (cfg testConfig) report(tr testResults) error {
	fmt.Print(tr.Summary(cfg))
	if failed := tr.Failed(); failed > 0 {
		return fmt.Errorf("%d test failure(s) in %s", failed, tr.filename)
	}
	return nil
}

// run executes Harp tests in the given environment and displays the results.
func (cfg testConfig) run(files []*core.Source) error {
	parsed, errs := lie.CollectAllE(seq.Map2(cfg.parse, slices.Values(files)))
	if errs != nil {
		return errors.Join(errs...)
	}

	exec := func(file testFile) testResults {
		return testResults{results: cfg.exec(file.cases), filename: file.filename}
	}
	reports := seq.Map(cfg.report, seq.Map(exec, slices.Values(parsed)))
	errs = slices.Collect(seq.Filter(fun.Not(fun.IsZero[error]), reports))
	return errors.Join(errs...)
}

//////////////
// testCase //

type errBehavior int

const (
	noErr errBehavior = iota
	wantErr
	wantLocErr
)

type testCase struct {
	source   *core.Source
	expected string
	errBehavior
	assertLine int
}

func newCase(filename string, lines []string, line int) (testCase, error) {
	if len(lines) < 2 {
		msg := "invalid test case, expected at least two lines, got %d (%v)"
		return testCase{}, fmt.Errorf(msg, len(lines), lines)
	}

	mksource := func() *core.Source {
		return core.NewSource(filename, strings.Join(lines[:len(lines)-1], "\n"))
	}

	last := lines[len(lines)-1]
	if expected, found := assertErrPrf.CutLeft(last); found {
		return testCase{mksource(), expected, wantErr, line}, nil
	}

	if expected, found := assertLocErrPrf.CutLeft(last); found {
		return testCase{mksource(), expected, wantLocErr, line}, nil
	}

	expected, wasAssert := assertPrf.CutLeft(last)
	if !wasAssert {
		msg := "invalid test case, last line is not an assertion starting with %#q, %#q or %#q"
		return testCase{}, fmt.Errorf(msg, assertPrf, assertErrPrf, assertLocErrPrf)
	}

	return testCase{mksource(), expected, noErr, line}, nil
}

func parseTests(source *core.Source) ([]testCase, error) {
	isAssert := fun.Or(assertPrf.IsPrefix, assertErrPrf.IsPrefix, assertLocErrPrf.IsPrefix)
	groups := seq.SplitAfter(isAssert, strings.SplitSeq(source.Content, "\n"))
	finalLine := func(s []string) bool { return len(s) == 1 && len(s[0]) == 0 }
	groups = seq.Filter(fun.Not(finalLine), groups) // The final empty line must be ignored.
	line := 0
	mkcase := func(group []string) (testCase, error) {
		line += len(group)
		res, err := newCase(source.Filename, group, line)
		return res, err
	}
	return lie.CollectE(seq.Map2(mkcase, groups))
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

func (tr testResult) errMsg() string {
	if tr.err == nil {
		return ""
	}
	//nolint:errorlint
	if err, isDiag := tr.err.(*core.Diag); isDiag {
		if tr.errBehavior == wantLocErr {
			return err.Loc.Position() + " " + err.Err.Error()
		}
		return err.Err.Error()
	}
	return tr.err.Error()
}

func (tr testResult) Passed() bool {
	switch tr.errBehavior {
	case noErr:
		return tr.err == nil && tr.got == tr.expected
	case wantErr, wantLocErr:
		return tr.errMsg() == tr.expected
	default:
		return false
	}
}

func (tr testResult) writeSummary(summary *strings.Builder, cfg testConfig, i int) {
	if tr.Passed() {
		if cfg.verbose {
			fmt.Fprintf(summary, "test %d: PASS\n", i+1)
		}
		return
	}

	fmt.Fprintf(summary, "test %d (line %d): FAIL\n", i+1, tr.assertLine)
	switch tr.errBehavior {
	case noErr:
		if tr.err != nil {
			fmt.Fprintf(summary, "  error: %s\n", tr.errMsg())
			return
		}
		fmt.Fprintf(summary, "  expected: %s\n  got:      %s\n", tr.expected, tr.got)
	case wantErr, wantLocErr:
		if tr.err == nil {
			msg := "  expected error: %s\n  got:            %s\n"
			fmt.Fprintf(summary, msg, tr.expected, tr.got)
			return
		}
		msg := "  expected error: %s\n  got      error: %s\n"
		fmt.Fprintf(summary, msg, tr.expected, tr.errMsg())
	default:
		fmt.Fprintf(summary, "UNKNOWN error behavior %d (implementation error)", tr.errBehavior)
	}
}

type testResults struct {
	results  []testResult
	filename string
}

func (trs testResults) Failed() int {
	return seq.Count(fun.Not(testResult.Passed), slices.Values(trs.results))
}

func (trs testResults) Summary(cfg testConfig) string {
	var summary strings.Builder
	fmt.Fprintf(&summary, "# Test summary for %s:", trs.filename)
	failed := trs.Failed()
	if cfg.verbose || failed > 0 {
		summary.WriteRune('\n')
	} else {
		summary.WriteRune(' ')
	}

	for i, result := range trs.results {
		result.writeSummary(&summary, cfg, i)
	}
	passed := len(trs.results) - failed
	fmt.Fprintf(&summary, "%d/%d tests passed.\n", passed, len(trs.results))
	if failed > 0 {
		summary.WriteRune('\n')
	}
	return summary.String()
}
