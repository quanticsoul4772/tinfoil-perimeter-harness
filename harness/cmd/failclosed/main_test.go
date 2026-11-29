package main

import (
	"bytes"
	"testing"
)

// Usage errors mean the run could not start: exit status 2 (contracts/cli.md).
func TestRunUsageErrors(t *testing.T) {
	cases := map[string][]string{
		"no command":             {},
		"unknown command":        {"frobnicate"},
		"run without perimeter":  {"run"},
		"inventory no perimeter": {"inventory"},
		"fetch no perimeter":     {"fetch-vendor-specs"},
	}
	for name, args := range cases {
		var out, errOut bytes.Buffer
		if got := run(args, &out, &errOut); got != 2 {
			t.Errorf("%s: run(%q) = %d, want 2 (stderr %q)", name, args, got, errOut.String())
		}
	}
}
