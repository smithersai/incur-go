// Package main provides the incur CLI binary for code generation and tooling.
package main

import (
	"fmt"
	"os"

	"github.com/smithersai/incur/codegen"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != "generate" {
		fmt.Fprintln(os.Stderr, "Usage: incur generate [incur.yaml]")
		os.Exit(2)
	}
	path := "incur.yaml"
	if len(os.Args) > 2 {
		path = os.Args[2]
	}
	cfg, err := codegen.LoadConfig(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := codegen.Generate(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
