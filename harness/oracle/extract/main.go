// Command extract writes the stored f3cbf08 catalog (harness/oracle/catalog-f3cbf08.json) from the
// Perimeter's shipped presets (decisions.md D-P5-03). Run it once against a checkout at the pin.
// Usage: go run ./harness/oracle/extract <output-file>
package main

import (
	"fmt"
	"os"

	"github.com/tinfoilsh/confidential-agent-monitor/connector/catalog"

	"perimeter-failclosed/harness/oracle"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: extract <output-file>")
		os.Exit(2)
	}
	c, err := oracle.ExtractShipped(catalog.Shipped)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := oracle.WriteCatalog(os.Args[1], c); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s: %d presets, %d HTTP and GraphQL operations, %d WebSocket operations\n",
		os.Args[1], len(c.Presets), c.CountKinds("http", "graphql"), c.CountKinds("websocket"))
}
