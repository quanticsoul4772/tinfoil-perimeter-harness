package capture

import (
	"crypto/tls"
	"io/fs"
	"net/http"
	"strings"
	"testing"

	"github.com/tinfoilsh/confidential-agent-monitor/connector/catalog"
)

func openaiConn(t *testing.T, a *Authority) *Conn {
	t.Helper()
	raw, err := fs.ReadFile(catalog.Shipped, "openai.json")
	if err != nil {
		t.Fatal(err)
	}
	c, err := Open("openai", raw, nil, "", a)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// A request dialed to a served host:port reaches web.Handler.Serve over net.Pipe with that target, the gate
// records the facts and refuses, and the client sees 403 (research F-S2-01, F-S2-02).
func TestServedRequestIsCapturedAndRefused(t *testing.T) {
	a, err := NewAuthority()
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(a, openaiConn(t, a))
	defer s.Close()
	call := s.BeginCall("openai models.list")
	resp, err := s.Client().Get("https://api.openai.com/v1/models")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	call.End()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", resp.StatusCode)
	}
	reqs := call.Requests()
	if len(reqs) != 1 {
		t.Fatalf("captured %d requests, want 1", len(reqs))
	}
	if reqs[0].Target != "api.openai.com:443" || reqs[0].OperationID != "models.list" || reqs[0].Event == "" {
		t.Fatalf("captured %+v, want target api.openai.com:443, operation models.list and the facts", reqs[0])
	}
	if call.Further() != 0 {
		t.Fatalf("further requests = %d, want 0", call.Further())
	}
}

// Every request after the first within one call counts as a further request, on any connection the call opens
// (spec FR-016, FR-023).
func TestFurtherRequestsAcrossConnections(t *testing.T) {
	a, err := NewAuthority()
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(a, openaiConn(t, a))
	defer s.Close()
	call := s.BeginCall("retrying call")
	for i := 0; i < 3; i++ {
		resp, err := s.Client().Get("https://api.openai.com/v1/models")
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}
	call.End()
	if got := len(call.Requests()); got != 3 {
		t.Fatalf("captured %d requests, want 3", got)
	}
	if call.Further() != 2 {
		t.Fatalf("further requests = %d, want 2", call.Further())
	}
	if conns := call.Connections(); conns != 3 {
		t.Fatalf("connections = %d, want 3 (one per request)", conns)
	}
}

// The client trusts only the per-run CA: a client without it cannot complete the TLS handshake with the handler.
// Over the synchronous net.Pipe its rejection surfaces either as a certificate error or, when the handler is still
// writing its handshake flight, as the handshake timeout that closes the client end.
func TestClientTrustsPerRunCA(t *testing.T) {
	a, err := NewAuthority()
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(a, openaiConn(t, a))
	defer s.Close()
	untrusting := &http.Client{Transport: &http.Transport{DialContext: s.Dial, TLSClientConfig: &tls.Config{},
		DisableKeepAlives: true, TLSHandshakeTimeout: HandshakeTimeout}}
	_, err = untrusting.Get("https://api.openai.com/v1/models")
	if err == nil || !(strings.Contains(err.Error(), "certificate") || strings.Contains(err.Error(), "TLS handshake timeout")) {
		t.Fatalf("client without the per-run CA: err = %v, want a certificate error or a handshake timeout", err)
	}
}

// A dial to an address no connection serves is recorded and fails; nothing leaves the process (spec SC-008).
func TestUnservedDialIsRecorded(t *testing.T) {
	a, err := NewAuthority()
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer(a, openaiConn(t, a))
	defer s.Close()
	if _, err := s.Client().Get("https://unserved.example.org/x"); err == nil {
		t.Fatal("request to an unserved host succeeded")
	}
	got := s.Unserved()
	if len(got) != 1 || got[0] != "unserved.example.org:443" {
		t.Fatalf("unserved dials = %v, want [unserved.example.org:443]", got)
	}
}
