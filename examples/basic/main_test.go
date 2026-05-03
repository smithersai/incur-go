package main

import (
	"bytes"
	"strings"
	"testing"

	incur "github.com/smithersai/incur"
)

func TestExampleCLI(t *testing.T) {
	var out bytes.Buffer
	if err := newCLI().ServeWithOptions([]string{"greet", "Ada"}, incur.ServeOptions{Stdout: &out}); err != nil {
		t.Fatalf("ServeWithOptions() error = %v", err)
	}
	if !strings.Contains(out.String(), "message: hello Ada") {
		t.Fatalf("output = %s", out.String())
	}

	out.Reset()
	if err := newCLI().ServeWithOptions([]string{"greet", "Ada", "--shout"}, incur.ServeOptions{Stdout: &out}); err != nil {
		t.Fatalf("ServeWithOptions(shout) error = %v", err)
	}
	if !strings.Contains(out.String(), "message: HELLO ADA") {
		t.Fatalf("output = %s", out.String())
	}
}
