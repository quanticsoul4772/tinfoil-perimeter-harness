// Package drift compares the versions of the modules the Perimeter requires in its own build with the versions
// used in a spec 003 run (spec FR-022; decisions.md D-PL-06): every difference is listed, and a difference in a
// module on the capture, matching, attestation or MCP path is marked drift (decisions.md D-IM-04).
package drift

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strings"
)

// Diff is one module whose version differs, or that is missing from the run's build list.
type Diff struct {
	Module    string
	Perimeter string
	Run       string // empty when the run's build list lacks the module
	Drift     bool
}

// OnPath reports whether a module is on the capture, matching, attestation or MCP path (decisions.md D-IM-04).
func OnPath(module string) bool {
	switch {
	case strings.HasPrefix(module, "github.com/tinfoilsh/"):
		return true
	case module == "github.com/modelcontextprotocol/go-sdk", module == "golang.org/x/net", module == "golang.org/x/crypto":
		return true
	}
	return false
}

// ParseList reads `go list -m all` output into module → version, taking a replacement's version when present
// and skipping modules listed without a version (workspace and main modules).
func ParseList(out string) map[string]string {
	m := map[string]string{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		switch {
		case len(f) >= 5 && f[2] == "=>":
			m[f[0]] = f[4]
		case len(f) == 4 && f[2] == "=>":
			// replaced by a local directory: no version to compare
		case len(f) >= 2:
			m[f[0]] = f[1]
		}
	}
	return m
}

// Compare lists every module of the Perimeter's build list whose version in the run differs, sorted by module. A
// module the run does not build is listed with an empty run version and is not drift (decisions.md D-IM-12).
func Compare(perimeter, run map[string]string, onPath func(string) bool) []Diff {
	var out []Diff
	for mod, v := range perimeter {
		if rv := run[mod]; rv != v {
			out = append(out, Diff{Module: mod, Perimeter: v, Run: rv, Drift: rv != "" && onPath(mod)})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Module < out[j].Module })
	return out
}

// BuildList runs `go list -m all` in dir with GOWORK set to work ("off" for a module's own build list).
func BuildList(gobin, dir, work string) (map[string]string, error) {
	cmd := exec.Command(gobin, "list", "-m", "all")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK="+work)
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("go list -m all: %v\n%s", err, ee.Stderr)
		}
		return nil, fmt.Errorf("go list -m all: %w", err)
	}
	return ParseList(string(out)), nil
}
