package oracle

import (
	"testing"

	"github.com/tinfoilsh/confidential-agent-monitor/connector/catalog"
)

// The stored catalog must hold the shipped presets with HTTP operations at f3cbf08
// (F-G4-02: 192 presets; F-G4-05: 63,073 HTTP + 1,717 GraphQL + 11 WebSocket operations).
func TestExtractShippedCounts(t *testing.T) {
	c, err := ExtractShipped(catalog.Shipped)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Presets) != 192 {
		t.Errorf("presets = %d, want 192", len(c.Presets))
	}
	kinds := map[string]int{}
	for _, p := range c.Presets {
		for _, op := range p.Operations {
			kinds[op.Kind]++
			if op.ID == "" || op.Method == "" || len(op.Def) == 0 {
				t.Fatalf("operation with missing fields in %s: %+v", p.Name, op)
			}
		}
	}
	if kinds["http"] != 63073 || kinds["graphql"] != 1717 || kinds["websocket"] != 11 {
		t.Errorf("kinds = %v, want http 63073, graphql 1717, websocket 11", kinds)
	}
	if got := c.CountKinds("http", "graphql"); got != 64790 {
		t.Errorf("HTTP+GraphQL = %d, want 64790", got)
	}
}
