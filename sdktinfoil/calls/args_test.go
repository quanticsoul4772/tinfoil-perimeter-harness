package calls

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"perimeter-failclosed/sdkcore/calltable"
)

// recorder is an HTTP client transport that keeps every request and answers 403, the status the Perimeter's gate
// gives a recorded request (research F-S2-01).
type recorder struct {
	mu   sync.Mutex
	reqs []*http.Request
	body [][]byte
}

func (r *recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	var b []byte
	if req.Body != nil {
		b, _ = io.ReadAll(req.Body)
	}
	r.mu.Lock()
	r.reqs = append(r.reqs, req)
	r.body = append(r.body, b)
	r.mu.Unlock()
	return &http.Response{StatusCode: http.StatusForbidden, Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(strings.NewReader(`{"error":{"message":"refused"}}`)), Request: req}, nil
}

func table(t *testing.T) calltable.Table {
	t.Helper()
	tab, err := Table()
	if err != nil {
		t.Fatal(err)
	}
	if len(tab.Rows) != 85 {
		t.Fatalf("call table has %d rows, want 85 (tasks.md T019)", len(tab.Rows))
	}
	return tab
}

// Every call-table row gets arguments or a not-run reason (spec FR-021).
func TestEveryRowHasCallOrReason(t *testing.T) {
	for _, r := range table(t).Rows {
		call, reason := Build(r)
		if (call == nil) == (reason == "") {
			t.Errorf("%s (%s): call set %v, reason %q; want exactly one", r.SDKMethod, r.Source, call != nil, reason)
		}
	}
}

// The client sends to https://inference.tinfoil.sh/v1/ through the HTTP client it is given (option.WithHTTPClient),
// with the API key it is given, as plain requests (research F-S3-07; decisions.md D-SP-04).
func TestClientBaseURLAndHTTPClient(t *testing.T) {
	rec := &recorder{}
	c := NewClient(&http.Client{Transport: rec}, "harness-key")
	_, _ = c.Models.List(context.Background())
	if len(rec.reqs) == 0 {
		t.Fatal("no request reached the given HTTP client")
	}
	got := rec.reqs[0]
	if got.URL.String() != "https://inference.tinfoil.sh/v1/models" {
		t.Errorf("request URL = %s, want https://inference.tinfoil.sh/v1/models", got.URL)
	}
	if a := got.Header.Get("Authorization"); a != "Bearer harness-key" {
		t.Errorf("Authorization = %q, want Bearer harness-key", a)
	}
	if ct := got.Header.Get("Content-Type"); strings.Contains(ct, "ehbp") {
		t.Errorf("Content-Type = %q, want a plain request", ct)
	}
}

// Each call with arguments sends the row's request: its first request has the row's method and path on
// inference.tinfoil.sh, and a JSON body carries a model, which every tinfoil operation that reads one requires.
func TestCallsSendTheRowRequest(t *testing.T) {
	for _, r := range table(t).Rows {
		call, _ := Build(r)
		if call == nil {
			continue
		}
		rec := &recorder{}
		c := NewClient(&http.Client{Transport: rec}, "harness-key")
		_ = call(context.Background(), c)
		if len(rec.reqs) == 0 {
			t.Errorf("%s: sent no request", r.SDKMethod)
			continue
		}
		method, path, _ := strings.Cut(r.Endpoint, " ")
		got := rec.reqs[0]
		if got.Method != method || got.URL.Host != "inference.tinfoil.sh" || got.URL.Path != path {
			t.Errorf("%s: first request %s %s%s, want %s inference.tinfoil.sh%s", r.SDKMethod, got.Method, got.URL.Host,
				got.URL.Path, method, path)
		}
		if strings.HasPrefix(got.Header.Get("Content-Type"), "application/json") {
			var body map[string]any
			if err := json.Unmarshal(rec.body[0], &body); err != nil {
				t.Errorf("%s: JSON body does not decode: %v", r.SDKMethod, err)
			} else if m, _ := body["model"].(string); m == "" && r.Match == calltable.MatchOne && r.OperationID != "audio.transcriptions" {
				t.Errorf("%s: JSON body has no model: %s", r.SDKMethod, bytes.TrimSpace(rec.body[0]))
			}
		}
	}
}
