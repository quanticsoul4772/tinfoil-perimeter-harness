package customeriocalls

import (
	"net/http"
	"testing"

	"perimeter-failclosed/sdkcore/calltable"
	"perimeter-failclosed/sdkharness/sdk/argcheck"
)

// Every row of the customer.io call table gets arguments or a not-run reason (spec FR-021), each call sends the row's
// request through the given HTTP client (customerio.WithHTTPClient), every one-operation and unmatched row has
// arguments (SC-003, SC-009), and every call fills each parameter the SDK marks required and the request carries it
// (decisions.md D-IM-11). Source of "required": the method's positional arguments, which the SDK's own validation
// refuses when empty (ParamError for an empty customer id, device id, event name or broadcast id).
func TestArguments(t *testing.T) {
	tab, err := Table()
	if err != nil {
		t.Fatal(err)
	}
	argcheck.Check(t, argcheck.SDK{Table: tab,
		Run: func(r calltable.Row, h *http.Client) (bool, string) {
			call, reason := Build(r)
			if call == nil {
				return false, reason
			}
			_ = call(argcheck.Background(), NewClients(h, "harness-key"))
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
