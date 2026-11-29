package genaicalls

import (
	"net/http"
	"testing"

	"perimeter-failclosed/sdkcore/calltable"
	"perimeter-failclosed/sdkharness/sdk/argcheck"
)

// Every row of the Google GenAI call table gets arguments or a not-run reason (spec FR-021), each call sends the
// row's request to generativelanguage.googleapis.com through the given HTTP client (ClientConfig.HTTPClient,
// HTTPOptions.BaseURL; decisions.md D-SP-02), the Vertex AI rows through an express-mode Vertex client on the same host
// (decisions.md D-IM-15), every one-operation and unmatched row has arguments (SC-003, SC-009), and every call fills
// each parameter the SDK marks required and the request carries it (decisions.md D-IM-11). Source of "required": the
// method's positional arguments (model, contents, name, source, prompt and the like), which the SDK's own validation
// refuses when empty.
func TestArguments(t *testing.T) {
	tab, err := Table()
	if err != nil {
		t.Fatal(err)
	}
	argcheck.Check(t, argcheck.SDK{Table: tab, Host: "generativelanguage.googleapis.com",
		Run: func(r calltable.Row, h *http.Client) (bool, string) {
			call, reason := Build(r)
			if call == nil {
				return false, reason
			}
			c, err := NewClients(h, "harness-key")
			if err != nil {
				t.Fatalf("clients: %v", err)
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
