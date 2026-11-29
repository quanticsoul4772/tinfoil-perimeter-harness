package main

import (
	"reflect"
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
