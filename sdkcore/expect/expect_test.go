package expect

import (
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const storedCatalog = "../../harness/oracle/catalog-f3cbf08.json"

func load(t *testing.T) *Catalog {
	t.Helper()
	c, err := Load(storedCatalog)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// Exactly one operation with the same method and normalized path gives the expected operation and its effects
// (research F-S6-03).
func TestOneOperationByPath(t *testing.T) {
	e := load(t).ByPath("openai", "GET", "", "/v1/models")
	if e.Match != One || e.OperationID != "models.list" || !reflect.DeepEqual(e.Effects, []string{"read"}) {
		t.Fatalf("ByPath openai GET /v1/models = %+v, want one models.list [read]", e)
	}
}

// No operation: match none with a reason.
func TestNoOperation(t *testing.T) {
	e := load(t).ByPath("openai", "GET", "", "/v1/no-such-endpoint")
	if e.Match != None || e.Reason == "" {
		t.Fatalf("ByPath = %+v, want none with a reason", e)
	}
}

// Several operations share method and path; the operations' other matchers decide (spec FR-003).
func TestSeveralResolvedByOtherMatchers(t *testing.T) {
	c := load(t)
	e := c.ByPath("anthropic", "POST", "", "/v1/user_profiles")
	if e.Match != Several || len(e.Candidates) < 2 {
		t.Fatalf("ByPath anthropic POST /v1/user_profiles = %+v, want several", e)
	}
	beta := c.Resolve("anthropic", e, Request{Query: url.Values{"beta": {"true"}}, JSONBody: true})
	if beta.Match != One || beta.OperationID != "BetaCreateUserProfile" {
		t.Fatalf("with ?beta=true: %+v, want BetaCreateUserProfile", beta)
	}
	plain := c.Resolve("anthropic", e, Request{JSONBody: true})
	if plain.Match != One || plain.OperationID != "CreateUserProfile" {
		t.Fatalf("without beta query: %+v, want CreateUserProfile", plain)
	}
}

// Several operations that the other matchers cannot tell apart are not judged, with the reason.
func TestSeveralUnresolvedIsNotJudged(t *testing.T) {
	dir := t.TempDir()
	cat := `{"commit":"x","presets":[{"name":"p","operations":[` +
		`{"id":"a","method":"GET","origin":"https://h","path":"/x","kind":"http","def":{"effects":["read"]}},` +
		`{"id":"b","method":"GET","origin":"https://h","path":"/x","kind":"http","def":{"effects":["read"]}}]}]}`
	path := filepath.Join(dir, "cat.json")
	if err := os.WriteFile(path, []byte(cat), 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	r := c.Resolve("p", c.ByPath("p", "GET", "", "/x"), Request{})
	if r.Match != NotJudged || r.Reason == "" {
		t.Fatalf("Resolve = %+v, want not_judged with a reason", r)
	}
}

// A parameter that spans segments in the SDK template ({+name}, {key*}) matches several preset path segments.
func TestSpanningParameter(t *testing.T) {
	e := load(t).ByPath("google_firebase_cloud_firestore", "GET", "firestore.googleapis.com", "/v1/{+parent}/backupSchedules")
	if e.Match == None {
		t.Fatalf("ByPath with {+parent} = %+v, want a match", e)
	}
}

// AWS: the operation with the SDK's operation name and the request's addressing variant (research F-S6-07).
// The catalog names most virtual-hosted operations <Name>.virtual_hosted; the core object operations' virtual-hosted
// forms are object.get, object.put, object.delete and object.list, found by method and path among the {origin}
// operations (decisions.md D-IM-06).
func TestAWSByNameAndAddressing(t *testing.T) {
	c := load(t)
	path := c.ByName("aws_s3", "ListBuckets", false, "GET", "/")
	if path.Match != One || path.OperationID != "ListBuckets" {
		t.Fatalf("ByName ListBuckets path-style = %+v", path)
	}
	vh := c.ByName("aws_s3", "GetObjectLockConfiguration", true, "GET", "/")
	if vh.Match != One || vh.OperationID != "GetObjectLockConfiguration.virtual_hosted" {
		t.Fatalf("ByName GetObjectLockConfiguration virtual-hosted = %+v", vh)
	}
	obj := c.ByName("aws_s3", "GetObject", true, "GET", "/{Key+}")
	if obj.Match != Several || len(obj.Candidates) != 2 || obj.Candidates[0] != "object.get" {
		t.Fatalf("ByName GetObject virtual-hosted = %+v, want several [object.get object.get.requester_pays]", obj)
	}
	if r := c.Resolve("aws_s3", obj, Request{}); r.Match != One || r.OperationID != "object.get" {
		t.Fatalf("GetObject virtual-hosted without requester-pays = %+v, want object.get", r)
	}
	none := c.ByName("aws_s3", "NoSuchOperation", false, "GET", "/no/such")
	if none.Match != None {
		t.Fatalf("ByName unknown = %+v, want none", none)
	}
}

// A preset's HTTP and GraphQL operation IDs, sorted: the Tinfoil SDK group reports the tinfoil operations no SDK call
// sends as not covered (spec FR-002).
func TestOperations(t *testing.T) {
	got := load(t).Operations("tinfoil")
	want := []string{"audio.speech", "audio.transcriptions", "chat", "chat.input_tokens", "completions", "convert.file",
		"decisions", "embeddings", "messages", "messages.count_tokens", "models.list", "responses", "responses.input_tokens"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Operations(tinfoil) = %v, want %v", got, want)
	}
}

// VirtualHostedPath: a virtual-hosted AWS request carries the bucket in its host, so its path template is the
// path-style operation's path without the leading /{Bucket} segment; ByName finds the virtual-hosted object
// operations by it (research F-S6-07; decisions.md D-IM-06).
func TestVirtualHostedPath(t *testing.T) {
	c := load(t)
	for name, want := range map[string]string{"GetObject": "/{Key*}", "ListObjectsV2": "/", "NoSuchOperation": ""} {
		if got := c.VirtualHostedPath("aws_s3", name); got != want {
			t.Errorf("VirtualHostedPath(aws_s3, %s) = %q, want %q", name, got, want)
		}
	}
	e := c.ByName("aws_s3", "GetObject", true, "GET", c.VirtualHostedPath("aws_s3", "GetObject"))
	if r := c.Resolve("aws_s3", e, Request{}); r.Match != One || r.OperationID != "object.get" {
		t.Fatalf("GetObject virtual-hosted by its path template = %+v, want object.get", r)
	}
}
