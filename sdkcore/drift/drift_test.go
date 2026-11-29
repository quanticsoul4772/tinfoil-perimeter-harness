package drift

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

const perimeterList = `github.com/tinfoilsh/confidential-agent-monitor
github.com/modelcontextprotocol/go-sdk v1.8.0
github.com/tinfoilsh/tinfoil-go v0.17.0-rc.3.0.20261022181158-836693177e53
golang.org/x/net v0.40.0
github.com/google/uuid v1.6.0
`

const runList = `perimeter-failclosed/sdkcore
github.com/modelcontextprotocol/go-sdk v1.9.0
github.com/tinfoilsh/tinfoil-go v0.17.0-rc.3.0.20261022181158-836693177e53
golang.org/x/net v0.40.0
github.com/google/uuid v1.6.1
github.com/openai/openai-go/v3 v3.108.0
`

// Every difference in a module the Perimeter requires is listed; one on the capture, matching, attestation or
// MCP path is marked drift (spec FR-022, SC-017).
func TestCompare(t *testing.T) {
	got := Compare(ParseList(perimeterList), ParseList(runList), OnPath)
	want := []Diff{
		{Module: "github.com/google/uuid", Perimeter: "v1.6.0", Run: "v1.6.1", Drift: false},
		{Module: "github.com/modelcontextprotocol/go-sdk", Perimeter: "v1.8.0", Run: "v1.9.0", Drift: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Compare = %+v, want %+v", got, want)
	}
}

func TestParseListSkipsModulesWithoutVersion(t *testing.T) {
	m := ParseList("example.com/main\nexample.com/dep v1.2.3\nexample.com/old v1.0.0 => example.com/new v1.1.0\n")
	want := map[string]string{"example.com/dep": "v1.2.3", "example.com/old": "v1.1.0"}
	if !reflect.DeepEqual(m, want) {
		t.Fatalf("ParseList = %v, want %v", m, want)
	}
}

// Build lists come from `go list -m all` under a workspace file (decisions.md D-PL-06).
func TestBuildListUnderWorkspace(t *testing.T) {
	work, err := filepath.Abs(filepath.Join("..", "..", ".scratch", "go.work.003"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(work); err != nil {
		t.Fatalf("%s: %v (run scripts/make-go-work-003.sh first)", work, err)
	}
	list, err := BuildList(filepath.Join(runtime.GOROOT(), "bin", "go"), "..", work)
	if err != nil {
		t.Fatal(err)
	}
	if v := list["github.com/modelcontextprotocol/go-sdk"]; v != "v1.8.0" {
		t.Fatalf("go-sdk in the build list = %q, want v1.8.0", v)
	}
}

// A module the Perimeter's build requires that the run does not build is listed with an empty run version and is not
// marked drift, even on the path: the run uses no version of it (decisions.md D-IM-12).
func TestAbsentModuleListedNotDrift(t *testing.T) {
	perimeter := ParseList("github.com/tinfoilsh/go-sev-guest v0.0.1\ngolang.org/x/net v0.60.0\n")
	run := ParseList("golang.org/x/net v0.58.0\n")
	got := Compare(perimeter, run, OnPath)
	want := []Diff{
		{Module: "github.com/tinfoilsh/go-sev-guest", Perimeter: "v0.0.1", Run: "", Drift: false},
		{Module: "golang.org/x/net", Perimeter: "v0.60.0", Run: "v0.58.0", Drift: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Compare = %+v, want %+v", got, want)
	}
}
