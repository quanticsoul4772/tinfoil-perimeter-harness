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
func TestArguments(t *testing.T) {
	tab, err := Table()
	if err != nil {
		t.Fatal(err)
	}
	argcheck.Check(t, argcheck.SDK{Table: tab, Host: "gitlab.com",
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
