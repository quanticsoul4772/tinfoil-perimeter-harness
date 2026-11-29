// Package gitlabcalls holds the gitlab SDK group's call table and argument builder (tasks.md T024, T029). calls_gen.go
// is written by scripts/gen-args.py gitlab (decisions.md D-IM-16) and fills every positional argument the SDK
// requires with a fixed placeholder value (research R-08; decisions.md D-IM-11). Requests go to
// https://gitlab.com/api/v4 through the HTTP client the caller gives (gitlab.WithHTTPClient).
package gitlabcalls

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http"

	gitlab "gitlab.com/gitlab-org/api/client-go/v2"

	"perimeter-failclosed/sdkcore/calltable"
)

// BaseURL is the gitlab API base URL.
const BaseURL = "https://gitlab.com/api/v4"

//go:embed calltable.json
var tableJSON []byte

// Table returns the committed call table.
func Table() (calltable.Table, error) {
	var t calltable.Table
	if err := json.Unmarshal(tableJSON, &t); err != nil {
		return calltable.Table{}, err
	}
	for _, r := range t.Rows {
		if err := r.Validate(); err != nil {
			return calltable.Table{}, err
		}
	}
	return t, nil
}

// NewClient returns a gitlab client sending to BaseURL through h with token.
func NewClient(h *http.Client, token string) (*gitlab.Client, error) {
	return gitlab.NewClient(token, gitlab.WithBaseURL(BaseURL), gitlab.WithHTTPClient(h))
}

// Call makes one SDK call.
type Call func(ctx context.Context, c *gitlab.Client) error

// Arg is a required parameter of a call: where the request carries it ("path" or "body") and the fixed placeholder
// value the call passes.
type Arg struct {
	In    string
	Value any
}

type entry struct {
	required []Arg
	call     Call
}

// Build returns the call for a call-table row, or the reason it is not run (spec FR-021).
func Build(r calltable.Row) (Call, string) {
	if e, ok := calls[r.Source]; ok {
		return e.call, ""
	}
	if reason, ok := skipped[r.Source]; ok {
		return nil, "the argument builder cannot fill " + r.SDKMethod + ": " + reason
	}
	return nil, "the argument builder has no call for " + r.SDKMethod + " (" + r.Source + ")"
}

// Required returns the row's required parameters as its call fills them, nil when the row has no call.
func Required(r calltable.Row) []Arg {
	if e, ok := calls[r.Source]; ok {
		return e.required
	}
	return nil
}
