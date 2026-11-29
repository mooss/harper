package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/mooss/bagend/go/cmd"
	"github.com/mooss/bagend/go/damn"
	"github.com/mooss/bagend/go/flag"
	"github.com/mooss/bagend/go/sysu"
	"github.com/mooss/harper/go/harp"
	"github.com/mooss/harper/go/harp/env"
	"github.com/mooss/harper/go/harp/typ"
)

var errBadInput = errors.New("expected input from stdin xor a single filename")

func main() {
	root := &cmd.Command{
		Name:    os.Args[0],
		Docline: "Harp interpreter.",
	}

	var args []string
	flags := flag.NewParser().Positional(&args)

	test := &cmd.Command{
		Name:    "test",
		Docline: "Run a Harp program (stdin or filename) as tests.",
		Description: `A test is Harp expressions followed by a test assertion.
A test assertion is a comment '; => VALUE', where VALUE is the expected value of
the last expression.
The test pass if the last expression was executed without errors and its value
was expected.`,
		Usage: "[filename]",
		Flags: flags,
		Runner: func() error {
			progbytes, err := getprog(args)
			if err != nil {
				return err
			}
			return runTests(string(progbytes), env.MkEnv())
		},
	}

	run := &cmd.Command{
		Name:    "run",
		Docline: "Run a Harp program (stdin or filename).",
		Usage:   "[filename]",
		Flags:   flags,
		Runner: func() error {
			progbytes, err := getprog(args)
			if err != nil {
				return err
			}

			output, err := rep(string(progbytes), env.MkEnv())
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

// getprog gets the program source from stdin or the arguments.
func getprog(args []string) ([]byte, error) {
	var stdin []byte
	var err error
	if !sysu.IsTerminal(os.Stdin) {
		stdin, err = io.ReadAll(os.Stdin)
		if err != nil {
			return nil, err
		}
	}

	switch len(args) {
	case 0:
		if stdin == nil {
			return nil, errBadInput
		}
		return stdin, nil
	case 1:
		if stdin != nil {
			return nil, errBadInput
		}
		return os.ReadFile(args[0])
	default:
		return nil, errBadInput
	}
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
