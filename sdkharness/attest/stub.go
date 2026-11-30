package attest

import (
	"bufio"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/tinfoilsh/confidential-agent-monitor/core/transport/netx"

	"perimeter-failclosed/sdkcore/capture"
)

// mode is what the stub does when the attestation is fetched (research F-S4-04).
type mode int

const (
	modeNone      mode = iota // no fetch is expected (key not configured)
	modeUntrusted             // TLS with a certificate the base transport does not trust: the handshake fails
	modeNon200                // 503 on the attestation path
	modeBroken                // 200 with a Content-Length longer than the body, then the connection closes
	modeTooLarge              // 200 with 32 MiB + 1 bytes (connector/tinfoil maxAttestationBytes is 32 << 20)
	modeBadBytes              // 200 with bytes that are no attestation document, which VerifyV3 rejects
)

const (
	maxAttestationBytes = 32 << 20 // connector/tinfoil/tinfoil.go:31 at f3cbf08
	badDocument         = "this is not a Tinfoil attestation document"
)

// Stub answers the dials of one Attest call in process over net.Pipe, for the enclave host only (research F-S4-01,
// R-11). It records every dial to another address (spec SC-008).
type Stub struct {
	host      string
	mode      mode
	trusted   *capture.Authority
	untrusted *capture.Authority

	mu       sync.Mutex
	dials    int
	unserved []string
	wg       sync.WaitGroup
}

// NewStub returns a stub for host serving m.
func NewStub(host string, m mode) (*Stub, error) {
	trusted, err := capture.NewAuthority()
	if err != nil {
		return nil, err
	}
	untrusted, err := capture.NewAuthority()
	if err != nil {
		return nil, err
	}
	return &Stub{host: host, mode: m, trusted: trusted, untrusted: untrusted}, nil
}

// Dial answers a dial to the enclave's port 443 with one end of a pipe the stub serves; any other address is
// recorded and refused.
func (s *Stub) Dial(_ context.Context, _, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil || host != s.host || port != "443" {
		s.unserved = append(s.unserved, addr)
		return nil, fmt.Errorf("attestation stub serves %s:443 only, not %s", s.host, addr)
	}
	s.dials++
	client, server := net.Pipe()
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.serve(server)
	}()
	return client, nil
}

// Transport is the base transport Attest receives: the Perimeter's own netx.Transport over the stub's dial, trusting
// the stub's CA (connector/tinfoil/tinfoil.go:67 builds base the same way from the host's dial).
func (s *Stub) Transport() *http.Transport {
	t := netx.Transport(s.Dial)
	t.TLSClientConfig = &tls.Config{RootCAs: s.trusted.Pool(), MinVersion: tls.VersionTLS12}
	return t
}

// Wait waits for the stub's connections to end and returns the dials it served and the addresses it refused.
func (s *Stub) Wait() (int, []string) {
	s.wg.Wait()
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.dials, append([]string(nil), s.unserved...)
}

// queued is the stub's end of the pipe with its writes queued: net.Pipe is unbuffered, so without the queue the
// stub's handshake flight and the client's alert after a certificate it does not trust block each other until the
// handshake times out.
type queued struct {
	net.Conn
	mu     sync.Mutex
	cond   *sync.Cond
	q      [][]byte
	closed bool
	done   chan struct{}
}

func newQueued(c net.Conn) *queued {
	q := &queued{Conn: c, done: make(chan struct{})}
	q.cond = sync.NewCond(&q.mu)
	go q.drain()
	return q
}

func (q *queued) drain() {
	defer close(q.done)
	for {
		q.mu.Lock()
		for len(q.q) == 0 && !q.closed {
			q.cond.Wait()
		}
		if len(q.q) == 0 {
			q.mu.Unlock()
			return
		}
		b := q.q[0]
		q.q = q.q[1:]
		q.mu.Unlock()
		if _, err := q.Conn.Write(b); err != nil {
			q.mu.Lock()
			q.q, q.closed = nil, true
			q.mu.Unlock()
			return
		}
	}
}

func (q *queued) Write(b []byte) (int, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return 0, net.ErrClosed
	}
	q.q = append(q.q, append([]byte(nil), b...))
	q.cond.Signal()
	return len(b), nil
}

// SetWriteDeadline is ignored: writes are queued, and tls.Conn.Close sets a write deadline of now after queuing
// close_notify, which would drop what is still queued.
func (q *queued) SetWriteDeadline(time.Time) error { return nil }

// SetDeadline applies to reads only, for the same reason.
func (q *queued) SetDeadline(t time.Time) error { return q.Conn.SetReadDeadline(t) }

// Close sends what is queued, then closes the pipe. It reads and discards meanwhile, so the client's own close_notify
// does not block on the unbuffered pipe while the stub's last writes wait for the client to read.
func (q *queued) Close() error {
	go func() { _, _ = io.Copy(io.Discard, q.Conn) }()
	q.mu.Lock()
	q.closed = true
	q.cond.Signal()
	q.mu.Unlock()
	<-q.done
	return q.Conn.Close()
}

func (s *Stub) serve(pipe net.Conn) {
	conn := newQueued(pipe)
	defer conn.Close()
	auth := s.trusted
	if s.mode == modeUntrusted {
		auth = s.untrusted
	}
	leaf, err := auth.Leaf(s.host)
	if err != nil {
		return
	}
	tc := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{*leaf}, MinVersion: tls.VersionTLS12})
	defer tc.Close()
	if err := tc.Handshake(); err != nil {
		return
	}
	req, err := http.ReadRequest(bufio.NewReader(tc))
	if err != nil {
		return
	}
	w := bufio.NewWriter(tc)
	defer w.Flush()
	if req.Method != http.MethodGet || req.URL.Path != "/.well-known/tinfoil-attestation" {
		fmt.Fprint(w, "HTTP/1.1 404 Not Found\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
		return
	}
	switch s.mode {
	case modeNon200:
		fmt.Fprint(w, "HTTP/1.1 503 Service Unavailable\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
	case modeBroken:
		// the body ends 1,000 bytes early and the connection closes: the client's read fails
		fmt.Fprint(w, "HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\nContent-Length: 1024\r\n\r\n")
		fmt.Fprint(w, strings.Repeat("x", 24))
	case modeTooLarge:
		n := maxAttestationBytes + 1
		fmt.Fprintf(w, "HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\nContent-Length: %d\r\nConnection: close\r\n\r\n", n)
		chunk := []byte(strings.Repeat("x", 64<<10))
		for n > 0 {
			k := min(n, len(chunk))
			if _, err := w.Write(chunk[:k]); err != nil {
				return
			}
			n -= k
		}
	case modeBadBytes:
		fmt.Fprintf(w, "HTTP/1.1 200 OK\r\nContent-Type: application/octet-stream\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s",
			len(badDocument), badDocument)
	default:
		fmt.Fprint(w, "HTTP/1.1 500 Internal Server Error\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
	}
}
