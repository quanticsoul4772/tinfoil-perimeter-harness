package sdktinfoil

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The Tinfoil SDK group must build against openai-go v3.42.0, the client tinfoil-go@v0.16.4 embeds; a
// workspace that also lists connector/tinfoil or cmd/perimeter would raise it to v3.80.0 (decisions.md D-AN-01).
func TestOpenAIGoVersionInTinfoilWorkspace(t *testing.T) {
	work, err := filepath.Abs(filepath.Join("..", ".scratch", "go.work.003-tinfoil"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(work); err != nil {
		t.Fatalf("%s: %v (run scripts/make-go-work-003.sh first)", work, err)
	}
	gobin := filepath.Join(runtime.GOROOT(), "bin", "go")
	cmd := exec.Command(gobin, "list", "-m", "github.com/openai/openai-go/v3")
	cmd.Env = append(os.Environ(), "GOWORK="+work)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go list -m: %v\n%s", err, out)
	}
	if got, want := strings.TrimSpace(string(out)), "github.com/openai/openai-go/v3 v3.42.0"; got != want {
		t.Fatalf("go list -m github.com/openai/openai-go/v3 = %q, want %q", got, want)
	}
}
