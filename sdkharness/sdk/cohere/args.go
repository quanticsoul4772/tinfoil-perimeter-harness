// Package coherecalls holds the cohere SDK group's call table and hand-written argument builder (tasks.md T024,
// T028). Each call fills every parameter the SDK requires (its resource-id arguments and the request fields without
// omitempty) with a fixed placeholder value (research R-08; decisions.md D-PL-07, D-IM-11). Requests go to
// https://api.cohere.com through the HTTP client the caller gives (option.WithHTTPClient).
package coherecalls

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http"

	cohere "github.com/cohere-ai/cohere-go/v2"
	"github.com/cohere-ai/cohere-go/v2/client"
	"github.com/cohere-ai/cohere-go/v2/finetuning"
	"github.com/cohere-ai/cohere-go/v2/option"

	"perimeter-failclosed/sdkcore/calltable"
)

// BaseURL is the cohere API base URL.
const BaseURL = "https://api.cohere.com"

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

// NewClient returns a cohere client sending to BaseURL through h with apiKey.
func NewClient(h *http.Client, apiKey string) *client.Client {
	return client.NewClient(option.WithBaseURL(BaseURL), option.WithHTTPClient(h), option.WithToken(apiKey))
}

// Call makes one SDK call.
type Call func(ctx context.Context, c *client.Client) error

// Arg is a required parameter of a call: where the request carries it ("path", "query", a JSON body key, or "request"
// for a request struct whose required fields are its own) and the fixed placeholder value the call passes.
type Arg struct {
	In    string
	Value any
}

type entry struct {
	required func() []Arg
	call     Call
}

// Fixed placeholder values (research R-08).
const (
	id    = "harness_id"
	model = "harness-model"
	name  = "harness"
)

func ids() []Arg { return []Arg{{In: "path", Value: id}} }

func updateFinetunedModel() *cohere.FinetuningUpdateFinetunedModelRequest {
	return &cohere.FinetuningUpdateFinetunedModelRequest{Name: name, Settings: &finetuning.Settings{
		BaseModel: &finetuning.BaseModel{BaseType: finetuning.BaseTypeBaseTypeGenerative}, DatasetId: id}}
}

func ignore[T any](_ T, err error) error { return err }

// calls maps each call-table row's SDK source to its call.
var calls = map[string]entry{
	"batches/raw_client.go:137": {ids, func(ctx context.Context, c *client.Client) error {
		return ignore(c.Batches.Retrieve(ctx, id))
	}},
	"batches/raw_client.go:182": {ids, func(ctx context.Context, c *client.Client) error {
		return ignore(c.Batches.Cancel(ctx, id))
	}},
	"connectors/raw_client.go:138": {ids, func(ctx context.Context, c *client.Client) error {
		return ignore(c.Connectors.Get(ctx, id))
	}},
	"connectors/raw_client.go:183": {ids, func(ctx context.Context, c *client.Client) error {
		return ignore(c.Connectors.Delete(ctx, id))
	}},
	"connectors/raw_client.go:229": {func() []Arg {
		return append(ids(), Arg{In: "request", Value: &cohere.UpdateConnectorRequest{}})
	}, func(ctx context.Context, c *client.Client) error {
		return ignore(c.Connectors.Update(ctx, id, &cohere.UpdateConnectorRequest{}))
	}},
	"connectors/raw_client.go:277": {func() []Arg {
		return append(ids(), Arg{In: "request", Value: &cohere.ConnectorsOAuthAuthorizeRequest{}})
	}, func(ctx context.Context, c *client.Client) error {
		return ignore(c.Connectors.OAuthAuthorize(ctx, id, &cohere.ConnectorsOAuthAuthorizeRequest{}))
	}},
	"datasets/raw_client.go:197": {ids, func(ctx context.Context, c *client.Client) error {
		return ignore(c.Datasets.Get(ctx, id))
	}},
	"datasets/raw_client.go:241": {ids, func(ctx context.Context, c *client.Client) error {
		return ignore(c.Datasets.Delete(ctx, id))
	}},
	"embedjobs/raw_client.go:130": {ids, func(ctx context.Context, c *client.Client) error {
		return ignore(c.EmbedJobs.Get(ctx, id))
	}},
	"embedjobs/raw_client.go:175": {ids, func(ctx context.Context, c *client.Client) error {
		return c.EmbedJobs.Cancel(ctx, id)
	}},
	"finetuning/client/raw_client.go:138": {ids, func(ctx context.Context, c *client.Client) error {
		return ignore(c.Finetuning.GetFinetunedModel(ctx, id))
	}},
	"finetuning/client/raw_client.go:183": {ids, func(ctx context.Context, c *client.Client) error {
		return ignore(c.Finetuning.DeleteFinetunedModel(ctx, id))
	}},
	"finetuning/client/raw_client.go:229": {func() []Arg {
		return append(ids(), Arg{In: "request", Value: updateFinetunedModel()})
	}, func(ctx context.Context, c *client.Client) error {
		return ignore(c.Finetuning.UpdateFinetunedModel(ctx, id, updateFinetunedModel()))
	}},
	"finetuning/client/raw_client.go:277": {func() []Arg {
		return append(ids(), Arg{In: "request", Value: &cohere.FinetuningListEventsRequest{}})
	}, func(ctx context.Context, c *client.Client) error {
		return ignore(c.Finetuning.ListEvents(ctx, id, &cohere.FinetuningListEventsRequest{}))
	}},
	"finetuning/client/raw_client.go:330": {func() []Arg {
		return append(ids(), Arg{In: "request", Value: &cohere.FinetuningListTrainingStepMetricsRequest{}})
	}, func(ctx context.Context, c *client.Client) error {
		return ignore(c.Finetuning.ListTrainingStepMetrics(ctx, id, &cohere.FinetuningListTrainingStepMetricsRequest{}))
	}},
	"models/raw_client.go:46": {func() []Arg { return []Arg{{In: "path", Value: model}} },
		func(ctx context.Context, c *client.Client) error {
			return ignore(c.Models.Get(ctx, model))
		}},
}

// Build returns the call for a call-table row, or the reason it is not run (spec FR-021).
func Build(r calltable.Row) (Call, string) {
	if e, ok := calls[r.Source]; ok {
		return e.call, ""
	}
	return nil, "the argument builder has no call for " + r.SDKMethod + " (" + r.Source + ")"
}

// Required returns the row's required parameters as its call fills them, nil when the row has no call.
func Required(r calltable.Row) []Arg {
	if e, ok := calls[r.Source]; ok {
		return e.required()
	}
	return nil
}
