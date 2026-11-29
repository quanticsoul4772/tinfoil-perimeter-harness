package awscalls

import (
	"context"
	"net/http"
	"testing"
	"time"

	"perimeter-failclosed/sdkcore/calltable"
	"perimeter-failclosed/sdkharness/sdk/argcheck"
)

// Every row of the AWS call table (16 service modules, s3 for presets aws_s3 and s3; all 1,309 rows are built and
// sent, decisions.md D-IM-17) gets arguments or a not-run reason (spec FR-021), each call sends a request through the
// given HTTP client (aws.Config.HTTPClient), every one-operation and unmatched row has arguments (SC-003, SC-009), and
// every call fills each member the SDK marks required and the request carries it (decisions.md D-IM-11). Source of
// "required": the Input members the SDK documents "This member is required.", which its own validation enforces
// before it sends (a call it refuses sends no request, which the check reports).
func TestArguments(t *testing.T) {
	tab, err := Table()
	if err != nil {
		t.Fatal(err)
	}
	errs := map[string]error{}
	argcheck.Check(t, argcheck.SDK{Table: tab, Errors: errs,
		Run: func(r calltable.Row, h *http.Client) (bool, string) {
			call, reason := Build(r)
			if call == nil {
				return false, reason
			}
			ctx, cancel := context.WithTimeout(argcheck.Background(), 20*time.Second)
			defer cancel()
			errs[r.Source+" "+r.Preset] = call(ctx, Config(h))
			return true, ""
		},
		Required: func(r calltable.Row) []argcheck.Field {
			var out []argcheck.Field
			for _, a := range Required(r) {
				out = append(out, argcheck.MemberField(a.Name, a.Value))
			}
			return out
		}})
}
