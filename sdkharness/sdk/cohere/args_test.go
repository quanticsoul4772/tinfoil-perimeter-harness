package coherecalls

import (
	"net/http"
	"testing"

	"perimeter-failclosed/sdkcore/calltable"
	"perimeter-failclosed/sdkharness/sdk/argcheck"
)

// Every row of the cohere call table gets arguments or a not-run reason (spec FR-021), each call sends the row's
// request to api.cohere.com through the given HTTP client (option.WithHTTPClient), every one-operation row has
// arguments (SC-003), and every call fills each parameter the SDK marks required and the request carries it
// (decisions.md D-IM-11). Source of "required" (Fern-generated SDK): the method's positional arguments (the resource
// ids) and the request struct fields whose json tag has no omitempty, read by argcheck.FernRequired.
func TestArguments(t *testing.T) {
	tab, err := Table()
	if err != nil {
		t.Fatal(err)
	}
	argcheck.Check(t, argcheck.SDK{Table: tab, Host: "api.cohere.com",
		Run: func(r calltable.Row, h *http.Client) (bool, string) {
			call, reason := Build(r)
			if call == nil {
				return false, reason
			}
			_ = call(argcheck.Background(), NewClient(h, "harness-key"))
			return true, ""
		},
		Required: func(r calltable.Row) []argcheck.Field {
			var out []argcheck.Field
			for _, a := range Required(r) {
				if a.In == "request" {
					out = append(out, argcheck.FernRequired(a.Value)...)
				} else {
					out = append(out, argcheck.ArgField(a.In, a.Value))
				}
			}
			return out
		}})
}
