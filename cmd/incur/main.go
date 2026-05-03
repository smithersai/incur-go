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

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	_ = stdout
	if len(args) < 1 || args[0] != "generate" {
		fmt.Fprintln(stderr, "Usage: incur generate [incur.yaml]")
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
