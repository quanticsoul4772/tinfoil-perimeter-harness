package mcpcheck

import (
	"context"
	"errors"
	"slices"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/tinfoilsh/confidential-agent-monitor/connector/mcp"
	"github.com/tinfoilsh/confidential-agent-monitor/core/facts"
)

func ptr[T any](v T) *T { return &v }

// harnessTools are the upstream tools of the gating check: one with the read-only hint, one with the destructive hint,
// one with neither.
func harnessTools() []*sdk.Tool {
	schema := map[string]any{"type": "object", "properties": map[string]any{"q": map[string]any{"type": "string"}}}
	return []*sdk.Tool{
		{Name: "lookup", Description: "read something", InputSchema: schema, Annotations: &sdk.ToolAnnotations{ReadOnlyHint: true}},
		{Name: "remove", Description: "remove something", InputSchema: schema, Annotations: &sdk.ToolAnnotations{DestructiveHint: ptr(true)}},
		{Name: "write", Description: "write something", InputSchema: schema},
	}
}

func exposeAll(cur *mcp.Snapshot) ([]*sdk.Tool, string) { return cur.Tools, cur.Instructions }

func allow(facts.Observation, string) error { return nil }

// An agent-side go-sdk client reaches connector/mcp Session.Serve over net.Pipe; the session's upstream is a go-sdk
// server with NewStreamableHTTPHandler reached through Client.HTTP over net.Pipe (research F-S5-03, F-S5-04). Each
// tool call reaches the gate with facts carrying read.<tool> or use.<tool> and the effects the hints imply (F-S5-05);
// an allowed call is forwarded upstream; a gate refusal returns a tool result with IsError and "blocked by policy:
// <error>" and is not forwarded (FR-010).
func TestSessionGating(t *testing.T) {
	ctx := context.Background()
	up, err := NewUpstream("mcp.harness.example", "upstream instructions", harnessTools()...)
	if err != nil {
		t.Fatal(err)
	}
	setup, err := Setup("mcp", "https://mcp.harness.example/mcp")
	if err != nil {
		t.Fatal(err)
	}
	s, err := mcp.Open(ctx, setup, NewClient(up, exposeAll))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()

	for _, c := range []struct {
		tool, action string
		effects      []string
	}{
		{"lookup", "read.lookup", nil},
		{"remove", "use.remove", []string{"delete"}},
		{"write", "use.write", nil},
	} {
		got, err := Call(ctx, s, c.tool, map[string]any{"q": "harness"}, allow)
		if err != nil {
			t.Fatalf("%s: %v", c.tool, err)
		}
		op := got.Observation.Operation
		if op == nil || op.Action != c.action || !slices.Equal(op.Effects, c.effects) {
			t.Errorf("%s: facts operation %+v, want action %s effects %v", c.tool, op, c.action, c.effects)
		}
		if got.Result == nil || got.Result.IsError || got.Text != "upstream "+c.tool {
			t.Errorf("%s: result %+v text %q, want the upstream result", c.tool, got.Result, got.Text)
		}
	}

	refusal := errors.New("harness gate refuses use.write")
	got, err := Call(ctx, s, "write", map[string]any{"q": "harness"}, func(facts.Observation, string) error { return refusal })
	if err != nil {
		t.Fatal(err)
	}
	if got.Result == nil || !got.Result.IsError || got.Text != "blocked by policy: "+refusal.Error() {
		t.Errorf("refused call: result %+v text %q, want IsError with %q", got.Result, got.Text, "blocked by policy: "+refusal.Error())
	}
	if want := []string{"lookup", "remove", "write"}; !slices.Equal(up.Calls(), want) {
		t.Errorf("upstream tool calls %v, want %v (the refused call is not forwarded)", up.Calls(), want)
	}
	if u := up.Unserved(); len(u) != 0 {
		t.Errorf("dials to addresses the upstream does not serve: %v", u)
	}
}
