package main

import (
	"fmt"
	"reflect"
	"strings"

	"testing"

	"perimeter-failclosed/sdkcore/calltable"
	"perimeter-failclosed/sdkcore/expect"
)

// On fixture snippets of each SDK's source pattern the generator emits the endpoint, file:line and method, and the
// enclosing SDK function for the sdk_method field (research.md R-08; F-S6-02, F-S6-05, F-S6-08, F-S6-09, D-SP-02).
func TestExtractPatterns(t *testing.T) {
	for _, tc := range []struct {
		kind   string
		prefix string
		want   []Endpoint
	}{
		{"stainless", "/v1", []Endpoint{
			{Method: "GET", Path: "/v1/models", Source: "model.go:5", Func: "ModelService.List"},
			{Method: "DELETE", Path: "/v1/models/{}", Source: "model.go:11", Func: "ModelService.Delete"},
		}},
		{"cohere", "", []Endpoint{
			{Method: "POST", Path: "/v2/chat", Source: "client.go:4", Func: "Client.Chat"},
		}},
		{"gitlab", "/api/v4", []Endpoint{
			{Method: "GET", Path: "/api/v4/projects/{}/repository/branches", Source: "branches.go:10", Func: "BranchesService.ListBranches"},
			{Method: "DELETE", Path: "/api/v4/projects/{}/repository/branches/{}", Source: "branches.go:18", Func: "BranchesService.DeleteBranch"},
			// withMethod after withPath (gitlab IntegrationsService.SetGroupMattermostIntegration and others)
			{Method: "PUT", Path: "/api/v4/projects/{}/repository/branches/{}", Source: "branches.go:27", Func: "BranchesService.ProtectBranch"},
		}},
		{"google", "", []Endpoint{
			{Method: "GET", Host: "www.googleapis.com", Path: "/drive/v3/about", Source: "drive-gen.go:7", Func: "AboutGetCall.doRequest"},
			{Method: "DELETE", Host: "www.googleapis.com", Path: "/drive/v3/files/{fileId}", Source: "drive-gen.go:14", Func: "FilesDeleteCall.doRequest"},
		}},
		{"genai", "/v1beta", []Endpoint{
			{Method: "POST", Path: "/v1beta/models/{model}:generateContent", Source: "models.go:5", Func: "Models.generateContent"},
			{Method: "GET", Path: "/v1beta/files/{file}", Source: "models.go:14", Func: "Files.get"},
		}},
		{"aws", "", []Endpoint{
			{Name: "GetObject", Source: "api_op_GetObject.go:1", Func: "Client.GetObject"},
			{Name: "ListBuckets", Source: "api_op_ListBuckets.go:1", Func: "Client.ListBuckets"},
		}},
		{"customerio", "", []Endpoint{
			{Method: "PUT", Path: "/api/v1/customers/{}", Source: "track.go:5", Func: "CustomerIO.Identify"},
			{Method: "POST", Path: "/v1/send/email", Source: "track.go:10", Func: "APIClient.SendEmail"},
		}},
	} {
		got, err := Extract(tc.kind, "testdata/"+tc.kind, tc.prefix)
		if err != nil {
			t.Fatalf("%s: %v", tc.kind, err)
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", tc.kind, got, tc.want)
		}
	}
}

func TestExtractUnknownKind(t *testing.T) {
	if _, err := Extract("nope", "testdata/aws", ""); err == nil {
		t.Fatal("unknown kind accepted")
	}
}

// Each row is classified one, several or none against the stored catalog, and the send value follows FR-018:
// SDKs with fewer than 200 one-operation endpoints send every one-operation endpoint (full), larger SDKs send the
// sample, and endpoints with no operation are sent as unmatched (spec FR-005, FR-018; D-PL-07).
func TestClassify(t *testing.T) {
	cat, err := expect.Load("../../../harness/oracle/catalog-f3cbf08.json")
	if err != nil {
		t.Fatal(err)
	}
	sdk := SDK{Name: "openai", Module: "github.com/openai/openai-go/v3", Version: "v3.108.0", Kind: "stainless",
		Presets: []string{"openai"}, Prefix: "/v1"}
	eps := []Endpoint{
		{Method: "GET", Path: "/v1/models", Source: "model.go:5", Func: "ModelService.List"},
		{Method: "GET", Path: "/v1/no-such-endpoint", Source: "x.go:1", Func: "X.Y"},
	}
	tab := Classify(sdk, eps, cat)
	if len(tab.Rows) != 2 {
		t.Fatalf("rows = %+v, want 2", tab.Rows)
	}
	one, none := tab.Rows[0], tab.Rows[1]
	if one.Match != calltable.MatchOne || one.Send != calltable.SendFull || one.OperationID != "models.list" ||
		one.Preset != "openai" || one.SDKModule != sdk.Module || one.SDKVersion != sdk.Version || one.Source != "model.go:5" {
		t.Fatalf("one-operation row = %+v", one)
	}
	if none.Match != calltable.MatchNone || none.Send != calltable.SendUnmatched {
		t.Fatalf("no-operation row = %+v", none)
	}
	for _, r := range tab.Rows {
		if err := r.Validate(); err != nil {
			t.Fatalf("row %+v: %v", r, err)
		}
	}
	if tab.OneOperation != 1 || tab.Endpoints != 2 {
		t.Fatalf("counts endpoints=%d one=%d, want 2 and 1", tab.Endpoints, tab.OneOperation)
	}
}

// AWS endpoints are classified by operation name; both addressing variants of an s3 operation are listed.
func TestClassifyAWSByName(t *testing.T) {
	cat, err := expect.Load("../../../harness/oracle/catalog-f3cbf08.json")
	if err != nil {
		t.Fatal(err)
	}
	sdk := SDK{Name: "aws", Module: "github.com/aws/aws-sdk-go-v2/service/s3", Version: "v1.116.2", Kind: "aws",
		Presets: []string{"aws_s3"}}
	tab := Classify(sdk, []Endpoint{{Name: "ListBuckets", Source: "api_op_ListBuckets.go:1", Func: "Client.ListBuckets"}}, cat)
	if len(tab.Rows) == 0 || tab.Rows[0].OperationID != "ListBuckets" || tab.Rows[0].Match != calltable.MatchOne {
		t.Fatalf("rows = %+v, want ListBuckets one", tab.Rows)
	}
}

// The aws_ses preset holds SES v1 form-API operations (POST /) and SES v2 REST operations; where both share a name,
// the v1 operation keeps the plain name (CreateConfigurationSet) and the v2 one carries a suffix
// (CreateConfigurationSet.any.a256f0d0d1c1). A sesv2 row is expected as the aws_ses operation its request matches by
// method and path, from the module's schemas/schemas.go (decisions.md D-IM-28). ByPath ignores a trailing "/", so
// GetMessageInsights (preset path /v2/email/insights/{MessageId}/) keeps its operation (decisions.md D-IM-29).
func TestClassifySESv2ByRequest(t *testing.T) {
	cat, err := expect.Load("../../../harness/oracle/catalog-f3cbf08.json")
	if err != nil {
		t.Fatal(err)
	}
	var sdk SDK
	for _, s := range sdks() {
		if s.Name == "aws-sesv2" {
			sdk = s
		}
	}
	eps, err := Extract(sdk.Kind, "testdata/sesv2", sdk.Prefix)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, r := range Classify(sdk, eps, cat).Rows {
		got[r.Endpoint] = r.Match + " " + r.OperationID
	}
	want := map[string]string{
		"CreateConfigurationSet": "one CreateConfigurationSet.any.a256f0d0d1c1",
		"GetAccount":             "one GetAccount",
		"GetMessageInsights":     "one GetMessageInsights",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sesv2 rows:\n got %v\nwant %v", got, want)
	}
}

// A module matched against several presets gets one call table per preset, so each table has one row per endpoint:
// s3@v1.116.2 was classified against aws_s3 and s3 in one table, which counted two pairs per endpoint and was
// sampled down (decisions.md D-IM-07).
func TestOneRowPerEndpointPerTable(t *testing.T) {
	cat, err := expect.Load("../../../harness/oracle/catalog-f3cbf08.json")
	if err != nil {
		t.Fatal(err)
	}
	eps, err := Extract("aws", "testdata/aws", "")
	if err != nil {
		t.Fatal(err)
	}
	covered := map[string]bool{}
	for _, sdk := range sdks() {
		if sdk.Module != "github.com/aws/aws-sdk-go-v2/service/s3" {
			continue
		}
		tab := Classify(sdk, eps, cat)
		if len(tab.Rows) != len(eps) {
			t.Errorf("%s: %d rows for %d endpoints, want one row per endpoint", sdk.Name, len(tab.Rows), len(eps))
		}
		for _, p := range sdk.Presets {
			covered[p] = true
		}
	}
	if !covered["aws_s3"] || !covered["s3"] {
		t.Fatalf("presets with an s3 call table: %v, want aws_s3 and s3", covered)
	}
}

// The Google API table covers only packages on the host of one of its presets; a package on no preset host is
// excluded, endpoints and rows alike (decisions.md D-IM-08).
func TestGooglePackagesOnPresetHostsOnly(t *testing.T) {
	cat, err := expect.Load("../../../harness/oracle/catalog-f3cbf08.json")
	if err != nil {
		t.Fatal(err)
	}
	eps, err := Extract("google", "testdata/google-hosts", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(eps) != 3 {
		t.Fatalf("extracted %d endpoints, want 3 (2 on www.googleapis.com, 1 on unrelated.googleapis.com)", len(eps))
	}
	sdk := SDK{Name: "googleapi", Module: "google.golang.org/api", Version: "v0.317.0", Kind: "google",
		Presets: []string{"google_drive"}}
	tab, err := ClassifyChecked(sdk, eps, cat)
	if err != nil {
		t.Fatal(err)
	}
	if tab.Endpoints != 2 {
		t.Errorf("table counts %d endpoints, want 2 (unrelated.googleapis.com excluded)", tab.Endpoints)
	}
	for _, r := range tab.Rows {
		if strings.Contains(r.Source, "other-gen.go") {
			t.Errorf("row from a package on no preset host: %+v", r)
		}
	}
}

// Presets whose operations use the {origin} template take their hosts from the shipped connection config.
func TestTemplatedOriginPresetHosts(t *testing.T) {
	cat, err := expect.Load("../../../harness/oracle/catalog-f3cbf08.json")
	if err != nil {
		t.Fatal(err)
	}
	for preset, host := range map[string]string{"google_big_query": "bigquery.googleapis.com",
		"google_firebase_cloud_firestore": "firestore.googleapis.com", "google_drive": "www.googleapis.com"} {
		hosts, err := presetHosts(cat, preset)
		if err != nil {
			t.Fatal(err)
		}
		if !hosts[host] {
			t.Errorf("hosts of %s = %v, want %s", preset, hosts, host)
		}
	}
}

// The Google API table keeps only packages with at least one one-operation endpoint (decisions.md D-RC-02, D-RC-03):
// drive/v2 is on www.googleapis.com, a google_drive host, but none of its endpoints matches a google_drive
// operation, so it is excluded; drive/v3 has one-operation endpoints and is kept whole.
func TestGooglePackagesWithAOneOperationEndpointOnly(t *testing.T) {
	cat, err := expect.Load("../../../harness/oracle/catalog-f3cbf08.json")
	if err != nil {
		t.Fatal(err)
	}
	eps, err := Extract("google", "testdata/google-matched", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(eps) != 3 {
		t.Fatalf("extracted %d endpoints, want 3 (2 in drive/v3, 1 in drive/v2)", len(eps))
	}
	for _, e := range eps {
		if e.Host != "www.googleapis.com" {
			t.Fatalf("endpoint %+v is not on www.googleapis.com", e)
		}
	}
	sdk := SDK{Name: "googleapi", Module: "google.golang.org/api", Version: "v0.317.0", Kind: "google",
		Presets: []string{"google_drive"}}
	tab, err := ClassifyChecked(sdk, eps, cat)
	if err != nil {
		t.Fatal(err)
	}
	if tab.Endpoints != 2 || tab.OneOperation == 0 {
		t.Errorf("table counts %d endpoints and %d one-operation pairs, want 2 endpoints (drive/v2 excluded) and at least 1",
			tab.Endpoints, tab.OneOperation)
	}
	for _, r := range tab.Rows {
		if strings.HasPrefix(r.Source, "drive/v2/") {
			t.Errorf("row from drive/v2, a package with no one-operation endpoint: %+v", r)
		}
	}
}

// The harness layout has one table per vendor SDK at sdkharness/sdk/<name>/calltable.json; the AWS tables are merged
// into one aws table with endpoints and one-operation pairs summed and each row kept as generated (tasks.md T024;
// decisions.md D-IM-13); the tinfoil table belongs to sdktinfoil and is left out.
func TestHarnessTables(t *testing.T) {
	list := []SDK{{Name: "tinfoil", Kind: "stainless"}, {Name: "cohere", Kind: "cohere"},
		{Name: "aws-acm", Kind: "aws"}, {Name: "s3", Kind: "aws"}}
	row := func(module, send string) calltable.Row {
		return calltable.Row{SDKModule: module, SDKVersion: "v1.0.0", Endpoint: "E", Source: "f.go:1", SDKMethod: "M",
			Preset: "p", Match: calltable.MatchNone, Send: send}
	}
	tables := []calltable.Table{
		{SDK: "tinfoil", Endpoints: 1, Rows: []calltable.Row{row("t", calltable.SendUnmatched)}},
		{SDK: "cohere", Endpoints: 2, OneOperation: 2, Rows: []calltable.Row{row("c", calltable.SendFull)}},
		{SDK: "aws-acm", Endpoints: 3, OneOperation: 2, Rows: []calltable.Row{row("acm", calltable.SendFull)}},
		{SDK: "s3", Endpoints: 4, OneOperation: 1, Rows: []calltable.Row{row("s3", calltable.SendUnmatched)}},
	}
	got := HarnessTables(list, tables)
	if len(got) != 2 {
		t.Fatalf("harness tables %v, want cohere and aws", keys(got))
	}
	if got["cohere"].SDK != "cohere" || got["cohere"].Endpoints != 2 {
		t.Errorf("cohere = %+v", got["cohere"])
	}
	aws := got["aws"]
	if aws.SDK != "aws" || aws.Endpoints != 7 || aws.OneOperation != 3 || len(aws.Rows) != 2 ||
		aws.Rows[0].SDKModule != "acm" || aws.Rows[1].Send != calltable.SendUnmatched {
		t.Errorf("aws = %+v, want 7 endpoints, 3 one-operation pairs, the acm and s3 rows as generated", aws)
	}
}

func keys(m map[string]calltable.Table) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

// A sampled table records, per preset, the effect classes of its one-operation endpoints before sampling, so the
// family check (FR-015, FR-004) can see each class the sample has to cover (decisions.md D-IM-19).
func TestSampledTableRecordsClasses(t *testing.T) {
	cat, err := expect.Load("../../../harness/oracle/catalog-f3cbf08.json")
	if err != nil {
		t.Fatal(err)
	}
	var eps []Endpoint
	for i := 0; i < threshold; i++ {
		eps = append(eps, Endpoint{Method: "GET", Path: "/v1/models", Source: fmt.Sprintf("model.go:%d", i), Func: "M"})
	}
	eps = append(eps, Endpoint{Method: "POST", Path: "/v1/chat/completions", Source: "chat.go:1", Func: "C"})
	tab := Classify(SDK{Name: "openai", Module: "m", Version: "v1.0.0", Kind: "stainless", Presets: []string{"openai"}}, eps, cat)
	if tab.OneOperation < threshold {
		t.Fatalf("%d one-operation pairs, want a sampled table", tab.OneOperation)
	}
	if got := strings.Join(tab.Classes["openai"], ","); got != "read-only,change-effect" {
		t.Fatalf("classes of openai = %q, want read-only,change-effect", got)
	}
}
