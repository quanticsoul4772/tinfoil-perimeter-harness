package openaicalls

import (
	"net/http"
	"testing"

	"perimeter-failclosed/sdkharness/sdk/argcheck"
)

// No call sends the JSON value null as its request body. A params type whose body is an untagged field that
// MarshalJSON writes as the root object (BetaAgentAutomationNewParams.CreateAutomationParams, a union of the
// periodic and once schedules, each with required members) needs that field filled; left empty, the SDK sends null,
// and the GOAL 13 run recorded the Perimeter's refusal "the request has no request of the expected type"
// (decisions.md D-IM-31).
func TestNoNullBody(t *testing.T) {
	tab, err := Table()
	if err != nil {
		t.Fatal(err)
	}
	sent := 0
	for _, r := range tab.Rows {
		call, _ := Build(r)
		if call == nil {
			continue
		}
		rec := &argcheck.Recorder{}
		_ = call(argcheck.Background(), NewClient(&http.Client{Transport: rec}, "harness-key"))
		if len(rec.Reqs) == 0 {
			continue
		}
		sent++
		if string(rec.Body[0]) == "null" {
			t.Errorf("%s: request body is null", r.SDKMethod)
		}
	}
	if sent == 0 {
		t.Fatal("no request sent")
	}
}
