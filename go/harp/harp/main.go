package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/mooss/bagend/go/cmd"
	"github.com/mooss/bagend/go/damn"
	"github.com/mooss/bagend/go/flag"
	"github.com/mooss/bagend/go/fun/eager/lie"
	"github.com/mooss/bagend/go/sysu"
	"github.com/mooss/harper/go/harp"
	"github.com/mooss/harper/go/harp/env"
	"github.com/mooss/harper/go/harp/typ"
)

var errStdinXorOneFile = errors.New("expected input from stdin xor a single filename")
var errStdinXorSeveralFiles = errors.New("expected input from stdin xor one or more filenames")

func main() {
	root := &cmd.Command{
		Name:    os.Args[0],
		Docline: "Harp interpreter.",
	}

	var args []string
	var verbose bool
	test := &cmd.Command{
		Name:    "test",
		Docline: "Run a Harp program (stdin or filename) as tests.",
		Description: `A test is Harp expressions followed by a test assertion.
A test assertion is a comment '; => VALUE', where VALUE is the expected value of
the last expression.
The test pass if the last expression was executed without errors and its value
was expected.`,
		Usage: "[filename]",
		Flags: flag.NewParser(),
		Runner: func() error {
			tests, err := getprog(args, true)
			if err != nil {
				return err
			}
			return testConfig{envr: env.MkEnv(), verbose: verbose}.run(tests)
		},
	}
	test.Flags.Positional(&args)
	test.Flags.Bool("verbose", &verbose, "show test details")

	run := &cmd.Command{
		Name:    "run",
		Docline: "Run a Harp program (stdin or filename).",
		Usage:   "[filename]",
		Flags:   flag.NewParser().Positional(&args),
		Runner: func() error {
			program, err := getprog(args, false)
			if err != nil {
				return err
			}

			output, err := rep(string(program[0].content), env.MkEnv())
			if err != nil {
				return err
			}

			fmt.Println(output)
			return nil
		},
	}

	root.RegisterSubs(run, test)
	damn.Must0(root.Execute(os.Args[1:]))
}

type fileContent struct {
	filename string
	content  []byte
}

// getprog gets the program source(s) from stdin or the arguments.
// stdin and the arguments are mutually exclusive, at least one is necessary and several arguments
// can be processed when multiFiles is true.
// Where there is no error, it's guaranteed that there is at least one result.
// When multiFiles is false, no error guarantees that there is exactly one result.
func getprog(args []string, multiFiles bool) ([]fileContent, error) {
	var stdin []byte
	var err error
	if !sysu.IsTerminal(os.Stdin) {
		stdin, err = io.ReadAll(os.Stdin)
		if err != nil {
			return nil, err
		}
	}

	mkerr := func() error {
		if multiFiles {
			return errStdinXorSeveralFiles
		}
		return errStdinXorOneFile
	}

	if len(args) == 0 {
		if stdin == nil {
			return nil, mkerr()
		}
		return []fileContent{{content: stdin, filename: "<stdin>"}}, nil
	}

	if stdin != nil {
		return nil, mkerr()
	}

	read := func(path string) (fileContent, error) {
		res, err := os.ReadFile(path)
		return fileContent{content: res, filename: path}, err
	}

	if multiFiles || len(args) == 1 {
		return lie.MapE(read, args)
	}

	return nil, mkerr()
}

// rep calls read, eval and print on its input.
func rep(input string, envr *typ.Env) (string, error) {
	prog, err := harp.ParseAll(input)
	if err != nil {
		return "", err
	}

	if len(prog) == 0 {
		return "", nil
	}

	for _, ast := range prog[:len(prog)-1] {
		_, err := harp.Eval(ast, envr)
		if err != nil {
			return "", err
		}
	}

	res, err := harp.Eval(prog[len(prog)-1], envr)
	if err != nil {
		return "", err
	}
	return harp.Repr(res)
}
