// Package customeriocalls holds the customer.io SDK group's call table and hand-written argument builder (tasks.md
// T024, T030). Each call fills every parameter the SDK requires (the positional arguments its own validation refuses
// when empty, and the request field without omitempty) with a fixed placeholder value (research R-08; decisions.md
// D-PL-07, D-IM-11). Requests go to https://track.customer.io (track API) and https://api.customer.io (app API) through
// the HTTP client the caller gives (customerio.WithHTTPClient).
package customeriocalls

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http"

	"github.com/customerio/go-customerio/v3"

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

// Clients are the track API and app API clients.
type Clients struct {
	Track *customerio.CustomerIO
	API   *customerio.APIClient
}

// NewClients returns both clients sending through h with apiKey (and a fixed site id for the track API).
func NewClients(h *http.Client, apiKey string) Clients {
	return Clients{Track: customerio.NewTrackClient(siteID, apiKey, customerio.WithHTTPClient(h)),
		API: customerio.NewAPIClient(apiKey, customerio.WithHTTPClient(h))}
}

// Call makes one SDK call.
type Call func(ctx context.Context, c Clients) error

// Arg is a required parameter of a call: where the request carries it ("path" or a JSON body key) and the fixed
// placeholder value the call passes.
type Arg struct {
	In    string
	Value any
}

type entry struct {
	required []Arg
	call     Call
}

// Fixed placeholder values (research R-08).
const (
	siteID      = "harness-site"
	customerID  = "harness-customer"
	eventName   = "harness_event"
	anonymousID = "harness-anonymous"
	deviceID    = "harness-device"
	platform    = "ios"
	broadcastID = 1
	messageID   = "1"
)

var (
	attributes  = map[string]any{"email": "harness@example.com"}
	data        = map[string]any{"harness": "harness"}
	primary     = customerio.Identifier{Type: customerio.IdentifierTypeID, Value: customerID}
	secondary   = customerio.Identifier{Type: customerio.IdentifierTypeEmail, Value: "harness@example.com"}
	identifiers = map[string]string{"id": customerID}
)

func ignore[T any](_ T, err error) error { return err }

// calls maps each call-table row's SDK source to its call.
var calls = map[string]entry{
	"customerio.go:92": {[]Arg{{"path", customerID}}, func(ctx context.Context, c Clients) error {
		return c.Track.IdentifyCtx(ctx, customerID, attributes)
	}},
	"customerio.go:108": {[]Arg{{"path", customerID}, {"name", eventName}}, func(ctx context.Context, c Clients) error {
		return c.Track.TrackCtx(ctx, customerID, eventName, data)
	}},
	"customerio.go:128": {[]Arg{{"anonymous_id", anonymousID}, {"name", eventName}},
		func(ctx context.Context, c Clients) error {
			return c.Track.TrackAnonymousCtx(ctx, anonymousID, eventName, data)
		}},
	"customerio.go:141": {[]Arg{{"path", customerID}}, func(ctx context.Context, c Clients) error {
		return c.Track.DeleteCtx(ctx, customerID)
	}},
	"customerio.go:149": {[]Arg{{"path", customerID}}, func(ctx context.Context, c Clients) error {
		return c.Track.SuppressCtx(ctx, customerID)
	}},
	"customerio.go:162": {[]Arg{{"path", customerID}}, func(ctx context.Context, c Clients) error {
		return c.Track.UnsuppressCtx(ctx, customerID)
	}},
	"customerio.go:235": {[]Arg{{"primary", primary}, {"secondary", secondary}}, func(ctx context.Context, c Clients) error {
		return c.Track.MergeCustomersCtx(ctx, primary, secondary)
	}},
	"device.go:84": {[]Arg{{"path", customerID}, {"device", deviceID}, {"device", platform}},
		func(ctx context.Context, c Clients) error {
			return c.Track.AddDeviceCtx(ctx, customerID, deviceID, platform, data)
		}},
	"device.go:100": {[]Arg{{"path", customerID}, {"path", deviceID}}, func(ctx context.Context, c Clients) error {
		return c.Track.DeleteDeviceCtx(ctx, customerID, deviceID)
	}},
	"trigger_broadcast.go:70": {[]Arg{{"path", broadcastID}}, func(ctx context.Context, c Clients) error {
		return ignore(c.API.TriggerBroadcast(ctx, broadcastID, data, customerio.BroadcastRecipients{Ids: []string{customerID}},
			customerio.BroadcastOptions{}))
	}},
	// sendTransactional is reached through SendEmail, which posts to /v1/send/email.
	"transactional.go:40": {[]Arg{{"identifiers", identifiers}}, func(ctx context.Context, c Clients) error {
		return ignore(c.API.SendEmail(ctx, &customerio.SendEmailRequest{TransactionalMessageID: messageID,
			Identifiers: identifiers}))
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
		return e.required
	}
	return nil
}
