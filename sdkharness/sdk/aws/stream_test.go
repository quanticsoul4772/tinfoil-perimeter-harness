package awscalls

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

// eofReader is a transport that reads the request body to its end before answering 403, as the Perimeter's handler
// does before it judges a request.
type eofReader struct{}

func (eofReader) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		_, _ = io.Copy(io.Discard, req.Body)
		req.Body.Close()
	}
	return &http.Response{StatusCode: http.StatusForbidden, Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(strings.NewReader(`{"message":"refused"}`)), Request: req}, nil
}

// TestBidirectionalStreamEndsSend: a bidirectional event-stream call closes its send side, so a server that reads the
// request body to its end answers and the call returns (decisions.md D-IM-21; the sdk run sends it through the
// Perimeter's handler).
func TestBidirectionalStreamEndsSend(t *testing.T) {
	tab, err := Table()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, r := range tab.Rows {
		if !strings.Contains(r.SDKMethod, "BidirectionalStream") {
			continue
		}
		n++
		call, reason := Build(r)
		if call == nil {
			t.Fatalf("%s: %s", r.SDKMethod, reason)
		}
		done := make(chan struct{})
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			_ = call(ctx, Config(&http.Client{Transport: eofReader{}}))
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(15 * time.Second):
			t.Errorf("%s: the call did not return within 15 s against a server that reads the body to its end", r.SDKMethod)
		}
	}
	if n == 0 {
		t.Fatal("no bidirectional stream row")
	}
}
