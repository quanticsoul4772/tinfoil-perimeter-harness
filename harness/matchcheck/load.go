package matchcheck

import (
	"io/fs"

	"github.com/tinfoilsh/confidential-agent-monitor/connector/catalog"

	"perimeter-failclosed/harness/oracle"
)

// LoadShipped reads the shipped presets of the Perimeter checkout the go.work workspace builds against
// (T025). It returns the catalog in the stored-catalog shape and each preset's source.
func LoadShipped() (oracle.Catalog, map[string][]byte, error) {
	c, err := oracle.ExtractShipped(catalog.Shipped)
	if err != nil {
		return oracle.Catalog{}, nil, err
	}
	sources := make(map[string][]byte, len(c.Presets))
	for _, p := range c.Presets {
		raw, err := fs.ReadFile(catalog.Shipped, p.Name+".json")
		if err != nil {
			return oracle.Catalog{}, nil, err
		}
		sources[p.Name] = raw
	}
	return c, sources, nil
}
