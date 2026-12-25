// Command incur-answers puts bounded, exact result queries in front of any
// unmodified MCP stdio server: incur-answers [-budget N] -- my-cli --mcp
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"

	"github.com/smithersai/incur/experiments/PORT-4039/answers"
)

func main() {
	budget := flag.Int("budget", 8192, "largest reply in bytes, and the size above which results are captured")
	flag.Parse()
	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: incur-answers [-budget N] -- <command> --mcp")
		os.Exit(2)
	}
	if err := run(*budget, flag.Args()); err != nil {
		fmt.Fprintln(os.Stderr, "incur-answers:", err)
		os.Exit(1)
	}
}

func run(budget int, argv []string) error {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	perr := answers.Proxy(os.Stdin, os.Stdout, in, out, answers.Options{Budget: budget})
	if perr != nil {
		_ = in.Close()
		_ = out.Close()
	}
	if err := cmd.Wait(); err != nil && perr == nil {
		return err
	}
	return perr
}
