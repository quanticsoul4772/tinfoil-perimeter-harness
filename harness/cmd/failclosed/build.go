package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// buildPerimeter builds cmd/perimeter from the checkout into <out>/bin (contracts/cli.md; decisions.md D-I-10).
// The checkout embeds ui/dist, which a source checkout does not contain, so the build replaces
// ui/dist/index.html with a placeholder written under <out> through go build -overlay; the checkout is not
// written to.
func buildPerimeter(checkout, out string) (string, error) {
	checkout, err := filepath.Abs(checkout)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(checkout, "cmd", "perimeter")
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
		return "", fmt.Errorf("no cmd/perimeter module in %s: %w", checkout, err)
	}
	work, err := filepath.Abs(filepath.Join(out, "build"))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(work, 0o755); err != nil {
		return "", err
	}
	placeholder := filepath.Join(work, "index.html")
	if err := os.WriteFile(placeholder, []byte("<!doctype html><title>failclosed harness build</title>\n"), 0o644); err != nil {
		return "", err
	}
	overlay, _ := json.Marshal(map[string]map[string]string{"Replace": {filepath.Join(checkout, "ui", "dist", "index.html"): placeholder}})
	overlayPath := filepath.Join(work, "overlay.json")
	if err := os.WriteFile(overlayPath, overlay, 0o644); err != nil {
		return "", err
	}
	bin, err := filepath.Abs(filepath.Join(out, "bin", "perimeter"))
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-overlay", overlayPath, "-o", bin, ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	if output, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("go build in %s: %v: %s", dir, err, strings.TrimSpace(string(output)))
	}
	return bin, nil
}
