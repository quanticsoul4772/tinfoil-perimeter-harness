// Package googleapicalls holds the Google API SDK group's call table and argument builder (tasks.md T024, T031).
// calls_gen.go is written by scripts/gen-args.py googleapi (decisions.md D-IM-16) and fills every positional argument
// of each call's constructor with a fixed placeholder value (research R-08; decisions.md D-IM-11). Each call builds its
// package's service on the HTTP client the caller gives (option.WithHTTPClient), which sends to the package's base path.
package googleapicalls

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http"

	"perimeter-failclosed/sdkcore/calltable"
)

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

// Call makes one SDK call through h.
type Call func(ctx context.Context, h *http.Client) error

// Arg is a required parameter of a call: where the request carries it ("path", "root" for the request body, or
// "filled" for a request body with no field to set) and the fixed placeholder value the call passes.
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
