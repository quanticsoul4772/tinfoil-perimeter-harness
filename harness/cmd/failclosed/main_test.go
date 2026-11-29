package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"strings"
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

// contracts/cli.md: run builds the Perimeter binary from the checkout into --out; a build failure means the
// run could not start (exit 2).
func TestRunExitsTwoWhenBuildFails(t *testing.T) {
	repo := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=h", "-c", "user.email=h@h", "commit", "-q", "--allow-empty", "-m", "x"}} {
		cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	var out, errOut bytes.Buffer
	code := run([]string{"run", "--perimeter", repo, "--out", filepath.Join(t.TempDir(), "out")}, &out, &errOut)
	if code != 2 || !strings.Contains(errOut.String(), "building the Perimeter binary") {
		t.Errorf("exit %d, stderr %q; want 2 and a build error", code, errOut.String())
	}
}
