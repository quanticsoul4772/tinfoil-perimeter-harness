package gitlabcalls

import (
	"net/http"
	"testing"

	"perimeter-failclosed/sdkcore/calltable"
	"perimeter-failclosed/sdkharness/sdk/argcheck"
)

// Every row of the gitlab call table gets arguments or a not-run reason (spec FR-021), each call sends the row's
// request to gitlab.com through the given HTTP client (gitlab.WithHTTPClient), every sample row and every unmatched
// row has arguments (FR-018, SC-009), and every call fills each parameter the SDK requires (decisions.md D-IM-11).
// Source of "required": the method's positional arguments (project, group, user and resource ids and names), from
// which the SDK builds the request path; options structs have no required field.
//
// The call table records GET for 18 integration methods that send PUT (Set*) or DELETE (Delete*): sdkcalls' gitlab
// extractor misses a withMethod after withPath (decisions.md D-IM-18, fixed under the next recount goal). For those
// rows the check expects the SDK's own method and the recorded path.
var sentMethod = map[string]string{
	"group_integrations.go:107": "PUT", "group_integrations.go:121": "DELETE",
	"group_integrations.go:171": "PUT", "group_integrations.go:185": "DELETE",
	"group_integrations.go:271": "PUT", "group_integrations.go:285": "DELETE",
	"integrations.go:580": "PUT", "integrations.go:590": "DELETE",
	"integrations.go:632": "PUT", "integrations.go:642": "DELETE",
	"integrations.go:684": "PUT", "integrations.go:694": "DELETE",
	"integrations.go:757": "PUT", "integrations.go:767": "DELETE",
	"integrations.go:831": "PUT", "integrations.go:841": "DELETE",
	"integrations.go:869": "PUT", "integrations.go:879": "DELETE",
}

func TestArguments(t *testing.T) {
	tab, err := Table()
	if err != nil {
		t.Fatal(err)
	}
	argcheck.Check(t, argcheck.SDK{Table: tab, Host: "gitlab.com", SentMethod: sentMethod,
		Run: func(r calltable.Row, h *http.Client) (bool, string) {
			call, reason := Build(r)
			if call == nil {
				return false, reason
			}
			c, err := NewClient(h, "harness-key")
			if err != nil {
				t.Fatalf("client: %v", err)
			}
			_ = call(argcheck.Background(), c)
			return true, ""
		},
		Required: func(r calltable.Row) []argcheck.Field {
			var out []argcheck.Field
			for _, a := range Required(r) {
				out = append(out, argcheck.ArgField(a.In, a.Value))
			}
			return out
		}})
}
