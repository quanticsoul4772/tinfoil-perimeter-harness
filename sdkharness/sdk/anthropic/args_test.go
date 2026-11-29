package anthropiccalls

import (
	"net/http"
	"testing"

	"perimeter-failclosed/sdkcore/calltable"
	"perimeter-failclosed/sdkharness/sdk/argcheck"
)

// Every row of the anthropic call table gets arguments or a not-run reason (spec FR-021), each call sends the row's request
// to api.anthropic.com through the given HTTP client (option.WithHTTPClient, research F-S1-02), every one-operation and
// unmatched row has arguments (SC-003, SC-009), and every call fills each parameter the SDK marks required and the
// request carries it (decisions.md D-IM-11). Source of "required": the api:"required" struct tags of the SDK's
// params types (Stainless-generated SDK), read by argcheck.TagRequired.
func TestArguments(t *testing.T) {
	tab, err := Table()
	if err != nil {
		t.Fatal(err)
	}
	if len(tab.Rows) == 0 {
		t.Fatal("empty call table")
	}
	argcheck.Check(t, argcheck.SDK{Table: tab, Host: "api.anthropic.com",
		Run: func(r calltable.Row, h *http.Client) (bool, string) {
			call, reason := Build(r)
			if call == nil {
				return false, reason
			}
			_ = call(argcheck.Background(), NewClient(h, "harness-key"))
			return true, ""
		},
		Required: func(r calltable.Row) []argcheck.Field {
			p := Params(r)
			if p == nil {
				return nil
			}
			return argcheck.TagRequired(p)
		}})
}
