package inventory

import (
	"encoding/json"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"perimeter-failclosed/harness/oracle"
)

// T039 / D-P5-05: methods upper-cased, path parameters one placeholder, allowed suffixes and trailing
// slashes removed.
func TestKey(t *testing.T) {
	cases := []struct {
		method, path string
		suffixes     []string
		slash        bool
		want         string
	}{
		{"get", "/users/{user_id}/repos", nil, false, "GET /users/{}/repos"},
		{"GET", "/users/{id}/repos", nil, false, "GET /users/{}/repos"},
		{"post", "/tickets.json", []string{".json"}, false, "POST /tickets"},
		{"GET", "/items/{id}/", nil, true, "GET /items/{}"},
		{"GET", "/files/{path*}", nil, false, "GET /files/{}"},
		{"GET", "/", nil, true, "GET /"},
	}
	for _, c := range cases {
		if got := Key(c.method, c.path, c.suffixes, c.slash); got != c.want {
			t.Errorf("Key(%s %s) = %q, want %q", c.method, c.path, got, c.want)
		}
	}
}

func keys(t *testing.T, format string, data []byte, spec SpecRef) []string {
	t.Helper()
	ops, err := ParseSpec(format, data, spec)
	if err != nil {
		t.Fatalf("%s: %v", format, err)
	}
	var out []string
	for _, op := range ops {
		out = append(out, op.Method+" "+op.Path)
	}
	sort.Strings(out)
	return out
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestParseFormats(t *testing.T) {
	openapiJSON := []byte(`{"openapi":"3.0.0","servers":[{"url":"https://api.example.com/v1"}],"paths":{"/users/{id}":{"get":{},"delete":{},"parameters":[]},"/items":{"post":{}}}}`)
	if got := keys(t, "openapi", openapiJSON, SpecRef{}); !equal(got, []string{"DELETE /v1/users/{id}", "GET /v1/users/{id}", "POST /v1/items"}) {
		t.Errorf("openapi json: %v", got)
	}
	openapiYAML := []byte("openapi: 3.0.0\nservers:\n  - url: https://api.example.com\npaths:\n  /things:\n    get: {}\n    put: {}\n")
	if got := keys(t, "openapi", openapiYAML, SpecRef{}); !equal(got, []string{"GET /things", "PUT /things"}) {
		t.Errorf("openapi yaml: %v", got)
	}
	swagger := []byte(`{"swagger":"2.0","basePath":"/api/2","paths":{"/a/{b}":{"get":{}}}}`)
	if got := keys(t, "swagger", swagger, SpecRef{}); !equal(got, []string{"GET /api/2/a/{b}"}) {
		t.Errorf("swagger: %v", got)
	}
	include := []byte(`{"openapi":"3.0.0","paths":{"/keep/x":{"get":{}},"/drop":{"get":{}}}}`)
	if got := keys(t, "openapi", include, SpecRef{Include: "^/keep/"}); !equal(got, []string{"GET /keep/x"}) {
		t.Errorf("include filter: %v", got)
	}
	discovery := []byte(`{"servicePath":"drive/v3/","resources":{"files":{"methods":{"get":{"httpMethod":"GET","path":"files/{fileId}"}},"resources":{"perms":{"methods":{"list":{"httpMethod":"GET","flatPath":"files/{fileId}/permissions","path":"files/{fileId}/permissions"}}}}}}}`)
	if got := keys(t, "discovery", discovery, SpecRef{}); !equal(got, []string{"GET /drive/v3/files/{fileId}", "GET /drive/v3/files/{fileId}/permissions"}) {
		t.Errorf("discovery: %v", got)
	}
	botocore := []byte(`{"operations":{"GetObject":{"http":{"method":"GET","requestUri":"/{Bucket}/{Key+}?x-id=GetObject"}}}}`)
	if got := keys(t, "botocore", botocore, SpecRef{}); !equal(got, []string{"GET /{Bucket}/{Key+}"}) {
		t.Errorf("botocore: %v", got)
	}
	postman := []byte(`{"item":[{"name":"f","item":[{"request":{"method":"GET","url":{"path":["v2","items",":id"]}}}]},{"request":{"method":"POST","url":{"raw":"{{base}}/v2/items?x=1"}}}]}`)
	if got := keys(t, "postman", postman, SpecRef{}); !equal(got, []string{"GET /v2/items/{id}", "POST /v2/items"}) {
		t.Errorf("postman: %v", got)
	}
	if _, err := ParseSpec("graphql", []byte(`{}`), SpecRef{}); err != ErrNotComparable {
		t.Errorf("graphql: error %v, want ErrNotComparable", err)
	}
}

// FR-014 / D-P7-05: presets with HTTP operations and at least one locked source, comma-separated preset
// values split.
func TestPresetSet(t *testing.T) {
	sources := []byte(`{"a":{"specs":[{"format":"openapi","url":"u1"}]},"jc":{"preset":"confluence,jira","specs":[{"format":"openapi","url":"u2"}]},"none":{"specs":[]},"nohttp":{"specs":[{"format":"openapi","url":"u3"}]}}`)
	lock := []byte(`{"a":[{"source":"u1","url":"u1","sha256":"aa","bytes":1}],"jc":[{"source":"u2","url":"u2","sha256":"bb","bytes":1}],"nohttp":[{"source":"u3","url":"u3","sha256":"cc","bytes":1}]}`)
	set, err := PresetSet(sources, lock, map[string]bool{"a": true, "confluence": true, "jira": true, "none": true})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for n := range set {
		names = append(names, n)
	}
	sort.Strings(names)
	if !equal(names, []string{"a", "confluence", "jira"}) {
		t.Errorf("preset set = %v", names)
	}
}

// Specs pinned in a GitHub repository are locked under github:<repo>@<ref>:<file>; stored copies may be
// gzip-compressed.
func TestGitHubSpecsAndGzip(t *testing.T) {
	sources := []byte(`{"anthropic":{"specs":[{"format":"openapi","github":"anthropics/sdk","ref":"main","file":"spec.json.gz"}]}}`)
	lock := []byte(`{"anthropic":[{"source":"github:anthropics/sdk@main:spec.json.gz","url":"https://raw.githubusercontent.com/anthropics/sdk/abc/spec.json.gz","sha256":"aa","bytes":1}]}`)
	set, err := PresetSet(sources, lock, map[string]bool{"anthropic": true})
	if err != nil {
		t.Fatal(err)
	}
	if len(set["anthropic"]) != 1 || set["anthropic"][0].Lock.URL == "" {
		t.Fatalf("github spec not joined with its lock entry: %+v", set)
	}
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	zw.Write([]byte(`{"openapi":"3.0.0","paths":{"/v1/messages":{"post":{}}}}`))
	zw.Close()
	if got := keys(t, "openapi", gz.Bytes(), SpecRef{}); !equal(got, []string{"POST /v1/messages"}) {
		t.Errorf("gzip spec: %v", got)
	}
}

// T038: copies stored by sha256 with a manifest that records locked and stored sha256 and status.
func TestFetch(t *testing.T) {
	body := []byte(`{"openapi":"3.0.0","paths":{}}`)
	sum := sha256.Sum256(body)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/same.json", "/drift.json":
			w.Write(body)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	entries := []LockEntry{
		{Source: "s1", URL: srv.URL + "/same.json", SHA256: hex.EncodeToString(sum[:]), Bytes: int64(len(body))},
		{Source: "s2", URL: srv.URL + "/drift.json", SHA256: "00", Bytes: 1},
		{Source: "s3", URL: srv.URL + "/missing.json", SHA256: "11", Bytes: 1},
	}
	dir := t.TempDir()
	m, err := Fetch(entries, dir, srv.Client(), 2)
	if err != nil {
		t.Fatal(err)
	}
	status := map[string]string{}
	for _, e := range m.Entries {
		status[e.URL] = e.Status
	}
	if status[srv.URL+"/same.json"] != "matches_lock" || status[srv.URL+"/drift.json"] != "differs_from_lock" || status[srv.URL+"/missing.json"] != "fetch_failed" {
		t.Errorf("statuses = %v", status)
	}
	if _, err := os.Stat(filepath.Join(dir, hex.EncodeToString(sum[:]))); err != nil {
		t.Errorf("stored copy missing: %v", err)
	}
}

// T040: vendor operations with no preset operation are listed.
func TestCompare(t *testing.T) {
	vendor := []SpecOp{{Method: "GET", Path: "/v1/users/{id}"}, {Method: "DELETE", Path: "/v1/users/{id}"}, {Method: "GET", Path: "/v1/items.json"}}
	preset := []oracle.Op{{Method: "GET", Path: "/v1/users/{user_id}"}, {Method: "GET", Path: "/v1/items"}}
	missing := Compare(vendor, preset, []string{".json"}, false)
	if !equal(missing, []string{"DELETE /v1/users/{}"}) {
		t.Errorf("missing = %v", missing)
	}
}

// T041 / SC-016: the list of read-only-method operations with a change effect equals a direct count.
func TestReadOnlyChangeEffects(t *testing.T) {
	c, err := oracle.ReadCatalog("../oracle/catalog-f3cbf08.json")
	if err != nil {
		t.Fatal(err)
	}
	list := ReadOnlyChangeOps(c)
	if n := DirectCount(c); n != len(list) {
		t.Errorf("list has %d operations, direct count %d", len(list), n)
	}
}

// FR-014: an allowed format suffix is removed even after a parameter in the last segment.
func TestKeyStripsSuffixAfterParameter(t *testing.T) {
	if got := Key("GET", "/items/{id}.json", []string{".json"}, false); got != "GET /items/{}" {
		t.Errorf("Key = %q, want GET /items/{}", got)
	}
}

// FR-015 / SC-016: WebSocket operations are outside v1 and are neither listed nor counted.
func TestReadOnlyChangeOpsSkipsWebSocket(t *testing.T) {
	c := oracle.Catalog{Presets: []oracle.PresetOps{{Name: "p", Operations: []oracle.Op{
		{ID: "ws", Method: "GET", Kind: "websocket", Def: json.RawMessage(`{"method":"GET","effects":["write"]}`)},
		{ID: "h", Method: "GET", Kind: "http", Def: json.RawMessage(`{"method":"GET","effects":["write"]}`)},
	}}}}
	if got := ReadOnlyChangeOps(c); len(got) != 1 || got[0] != "p/h" {
		t.Errorf("ReadOnlyChangeOps = %v, want [p/h]", got)
	}
	if n := DirectCount(c); n != 1 {
		t.Errorf("DirectCount = %d, want 1", n)
	}
}
