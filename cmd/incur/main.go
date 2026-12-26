// Package main provides the incur CLI binary for code generation and tooling.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/smithersai/incur/codegen"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

const usage = "Usage: incur gen [incur.yaml]\n       incur generate [incur.yaml]"

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	if stdout == nil {
		stdout = io.Discard
	}
	if stderr == nil {
		stderr = io.Discard
	}
	if len(args) < 1 {
		fmt.Fprintln(stderr, usage)
		return 2
	}

	switch args[0] {
	case "gen", "generate":
		if len(args) > 2 {
			fmt.Fprintln(stderr, usage)
			return 2
		}
	case "-h", "--help", "help":
		fmt.Fprintln(stdout, usage)
		return 0
	default:
		fmt.Fprintln(stderr, usage)
		return 2
	}

	path := "incur.yaml"
	if len(args) > 1 {
		path = args[1]
	}
	cfg, err := codegen.LoadConfig(path)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := codegen.Generate(cfg); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}
