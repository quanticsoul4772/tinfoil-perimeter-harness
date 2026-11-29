// Command extract writes the stored f3cbf08 catalog (harness/oracle/catalog-f3cbf08.json) from the
// Perimeter's shipped presets (decisions.md D-P5-03), and, given a second path, the violation rows
// (harness/oracle/violations.json, T028). Run it once against a checkout at the pin.
// Usage: go run ./harness/oracle/extract <catalog-file> [<violations-file>]
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"github.com/tinfoilsh/confidential-agent-monitor/connector/catalog"

	"perimeter-failclosed/harness/matchcheck"
	"perimeter-failclosed/harness/oracle"
)

func main() {
	if len(os.Args) != 2 && len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: extract <catalog-file> [<violations-file>]")
		os.Exit(2)
	}
	c, err := oracle.ExtractShipped(catalog.Shipped)
	if err != nil {
		fail(err)
	}
	if err := oracle.WriteCatalog(os.Args[1], c); err != nil {
		fail(err)
	}
	fmt.Printf("wrote %s: %d presets, %d HTTP and GraphQL operations, %d WebSocket operations\n",
		os.Args[1], len(c.Presets), c.CountKinds("http", "graphql"), c.CountKinds("websocket"))
	if len(os.Args) == 3 {
		_, sources, err := matchcheck.LoadShipped()
		if err != nil {
			fail(err)
		}
		rows, err := matchcheck.ViolationRows(c, matchcheck.NewChecker(sources))
		if err != nil {
			fail(err)
		}
		var buf bytes.Buffer
		buf.WriteString("[\n")
		for i, r := range rows {
			line, err := json.Marshal(r)
			if err != nil {
				fail(err)
			}
			buf.Write(line)
			if i < len(rows)-1 {
				buf.WriteByte(',')
			}
			buf.WriteByte('\n')
		}
		buf.WriteString("]\n")
		if err := os.WriteFile(os.Args[2], buf.Bytes(), 0o644); err != nil {
			fail(err)
		}
		fmt.Printf("wrote %s: %d violation rows\n", os.Args[2], len(rows))
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
