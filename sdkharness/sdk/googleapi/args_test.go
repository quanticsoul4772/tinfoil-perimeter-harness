package googleapicalls

import (
	"net/http"
	"testing"

	"perimeter-failclosed/sdkcore/calltable"
	"perimeter-failclosed/sdkharness/sdk/argcheck"
)

// Every row of the Google API call table gets arguments or a not-run reason (spec FR-021), each call sends the row's
// request through the given HTTP client (option.WithHTTPClient; the service's default endpoint, the package's base
// path), every sample row has arguments (FR-018), and every call fills each parameter the SDK requires and the request
// carries it (decisions.md D-IM-11). Source of "required": the positional arguments of the call's constructor (path
// parameters and the request body), from which the SDK builds the request path and body.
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
			_ = call(argcheck.Background(), h)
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
