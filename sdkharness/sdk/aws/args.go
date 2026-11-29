// Package awscalls holds the AWS SDK group's call table and argument builder (tasks.md T024, T033; decisions.md
// D-IM-13, D-IM-17). calls_gen.go is written by scripts/gen-args.py aws (decisions.md D-IM-16) and fills every Input
// member the SDK documents as required with a fixed placeholder value (research R-08; decisions.md D-IM-11). Clients
// are built from an aws.Config whose HTTPClient is the one the caller gives; rows for the s3 preset use a path-style
// client on the s3 preset's shipped origin (BaseEndpoint), the others the service's default endpoint (virtual-hosted
// for aws_s3).
package awscalls

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"

	"perimeter-failclosed/sdkcore/calltable"
)

// Region is the fixed region; S3PathStyleEndpoint the s3 preset's shipped origin.
const (
	Region              = "us-east-1"
	S3PathStyleEndpoint = "https://example.com"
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

// Config returns an aws.Config sending through h with fixed placeholder credentials.
func Config(h *http.Client) aws.Config {
	return aws.Config{Region: Region, HTTPClient: h,
		Credentials: aws.CredentialsProviderFunc(func(context.Context) (aws.Credentials, error) {
			return aws.Credentials{AccessKeyID: "AKIAHARNESS", SecretAccessKey: "harness", Source: "harness"}, nil
		})}
}

// Call makes one SDK call with cfg.
type Call func(ctx context.Context, cfg aws.Config) error

// Arg is a required Input member of a call and the fixed placeholder value the call passes.
type Arg struct {
	Name  string
	Value any
}

type entry struct {
	required []Arg
	call     Call
}

func key(r calltable.Row) string { return r.SDKModule + " " + r.Source + " " + r.Preset }

// Build returns the call for a call-table row, or the reason it is not run (spec FR-021).
func Build(r calltable.Row) (Call, string) {
	if e, ok := calls[key(r)]; ok {
		return e.call, ""
	}
	if reason, ok := skipped[key(r)]; ok {
		return nil, "the argument builder cannot fill " + r.SDKMethod + ": " + reason
	}
	return nil, "the argument builder has no call for " + r.SDKMethod + " (" + key(r) + ")"
}

// Required returns the row's required Input members as its call fills them, nil when the row has no call.
func Required(r calltable.Row) []Arg {
	if e, ok := calls[key(r)]; ok {
		return e.required
	}
	return nil
}
