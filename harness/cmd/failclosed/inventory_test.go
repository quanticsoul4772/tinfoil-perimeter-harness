package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"perimeter-failclosed/harness/oracle"
)

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// T042 / FR-001: catalog differences are computed from the --perimeter checkout's own preset files.
func TestCheckoutCatalogReadsPerimeterDir(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "connector/catalog/presets/acme.json"), []byte(`{"title":"Acme","catalog":{},"http":{"operations":{"x":{"action":"a","effects":["read"],"method":"GET","origin":"https://acme.test","path":"/x","scope":{}}}}}`))
	write(t, filepath.Join(dir, "connector/catalog/presets/plain.json"), []byte(`{"title":"Plain","catalog":{}}`))
	c, err := checkoutCatalog(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Presets) != 1 || c.Presets[0].Name != "acme" || len(c.Presets[0].Operations) != 1 {
		t.Errorf("catalog = %+v, want one preset acme with one operation", c.Presets)
	}
}

// T040 / FR-014, SC-011: the inventory command writes inventory.md listing vendor operations with no
// preset operation, and the FR-015 list with its direct count (SC-016).
func TestInventoryCommand(t *testing.T) {
	root := t.TempDir()
	perimeter := filepath.Join(root, "perimeter")
	spec := []byte(`{"openapi":"3.0.0","paths":{"/v1/users/{id}":{"get":{},"delete":{}}}}`)
	sum := sha256.Sum256(spec)
	sha := hex.EncodeToString(sum[:])
	write(t, filepath.Join(perimeter, "dev/presets/sources.json"), []byte(`{"acme":{"specs":[{"format":"openapi","url":"https://acme.test/spec.json"}]}}`))
	write(t, filepath.Join(perimeter, "dev/presets/sources.lock.json"), []byte(`{"acme":[{"source":"https://acme.test/spec.json","url":"https://acme.test/spec.json","sha256":"`+sha+`","bytes":1}]}`))
	write(t, filepath.Join(perimeter, "connector/catalog/presets/acme.json"), []byte(`{"title":"Acme","catalog":{},"http":{"operations":{}}}`))
	specs := filepath.Join(root, "specs")
	write(t, filepath.Join(specs, sha), spec)
	manifest, _ := json.Marshal(map[string]any{"entries": []map[string]any{{"source": "https://acme.test/spec.json", "url": "https://acme.test/spec.json",
		"locked_sha256": sha, "stored_sha256": sha, "status": "matches_lock"}}})
	write(t, filepath.Join(specs, "manifest.json"), manifest)
	cat := oracle.Catalog{Commit: oracle.PinnedCommit, Presets: []oracle.PresetOps{{Name: "acme", Operations: []oracle.Op{
		{ID: "get-user", Method: "GET", Path: "/v1/users/{user_id}", Kind: "http", Def: json.RawMessage(`{"method":"GET","effects":["read"]}`)},
		{ID: "peek", Method: "GET", Path: "/v1/peek", Kind: "http", Def: json.RawMessage(`{"method":"GET","effects":["write"]}`)},
	}}}}
	catPath := filepath.Join(root, "catalog.json")
	if err := oracle.WriteCatalog(catPath, cat); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "out")
	var stdout, stderr bytes.Buffer
	code := run([]string{"inventory", "--perimeter", perimeter, "--specs", specs, "--catalog", catPath, "--out", out, "--no-commit-check"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d, stderr %s", code, stderr.String())
	}
	md, err := os.ReadFile(filepath.Join(out, "inventory.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"DELETE /v1/users/{}", "acme/peek", "Presets with a locked source: 1"} {
		if !strings.Contains(string(md), want) {
			t.Errorf("inventory.md lacks %q:\n%s", want, md)
		}
	}
	if strings.Contains(string(md), "GET /v1/users/{}") {
		t.Errorf("inventory.md lists an operation the preset has:\n%s", md)
	}
}
