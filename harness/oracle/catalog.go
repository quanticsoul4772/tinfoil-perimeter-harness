// Package oracle holds the harness's expectations: the shipped catalog at f3cbf08 and the expectation
// rows, each tied to a finding in the research file (constitution I; data-model.md).
package oracle

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"sort"
	"strings"

	"github.com/tinfoilsh/confidential-agent-monitor/connector/catalog"
)

// PinnedCommit is the Perimeter commit the expectations were derived from (F-G7-01).
const PinnedCommit = "f3cbf08f2959782e496a37b97cda0b94497e4def"

// Op is one reviewed operation of a preset, with its definition as shipped.
type Op struct {
	ID     string          `json:"id"`
	Method string          `json:"method"`
	Origin string          `json:"origin"`
	Path   string          `json:"path"`
	Kind   string          `json:"kind"` // http, graphql or websocket
	Def    json.RawMessage `json:"def"`
}

// PresetOps is a preset that has HTTP operations.
type PresetOps struct {
	Name       string `json:"name"`
	Operations []Op   `json:"operations"`
}

// Catalog is the stored expected set of presets and operations (decisions.md D-P5-03).
type Catalog struct {
	Commit  string      `json:"commit"`
	Presets []PresetOps `json:"presets"`
}

// CountKinds counts operations whose kind is one of kinds.
func (c Catalog) CountKinds(kinds ...string) int {
	n := 0
	for _, p := range c.Presets {
		for _, op := range p.Operations {
			for _, k := range kinds {
				if op.Kind == k {
					n++
					break
				}
			}
		}
	}
	return n
}

type rawPreset struct {
	HTTP *struct {
		Operations map[string]json.RawMessage `json:"operations"`
	} `json:"http"`
}

type rawOp struct {
	Method    string          `json:"method"`
	Origin    string          `json:"origin"`
	Path      string          `json:"path"`
	GraphQL   json.RawMessage `json:"graphql"`
	WebSocket bool            `json:"websocket"`
}

// ExtractShipped reads every shipped preset and keeps those with HTTP operations.
func ExtractShipped(src fs.FS) (Catalog, error) {
	files, err := fs.Glob(src, "*.json")
	if err != nil {
		return Catalog{}, err
	}
	sort.Strings(files)
	c := Catalog{Commit: PinnedCommit}
	for _, file := range files {
		raw, err := fs.ReadFile(src, file)
		if err != nil {
			return Catalog{}, err
		}
		if _, err := catalog.Decode(raw); err != nil {
			return Catalog{}, fmt.Errorf("preset %s: %w", file, err)
		}
		var rp rawPreset
		if err := json.Unmarshal(raw, &rp); err != nil {
			return Catalog{}, fmt.Errorf("preset %s: %w", file, err)
		}
		if rp.HTTP == nil || len(rp.HTTP.Operations) == 0 {
			continue
		}
		ids := make([]string, 0, len(rp.HTTP.Operations))
		for id := range rp.HTTP.Operations {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		p := PresetOps{Name: strings.TrimSuffix(file, ".json")}
		for _, id := range ids {
			def := rp.HTTP.Operations[id]
			var ro rawOp
			if err := json.Unmarshal(def, &ro); err != nil {
				return Catalog{}, fmt.Errorf("preset %s operation %s: %w", file, id, err)
			}
			kind := "http"
			switch {
			case ro.WebSocket:
				kind = "websocket"
			case len(ro.GraphQL) > 0 && string(ro.GraphQL) != "null":
				kind = "graphql"
			}
			var compact bytes.Buffer
			if err := json.Compact(&compact, def); err != nil {
				return Catalog{}, err
			}
			p.Operations = append(p.Operations, Op{ID: id, Method: ro.Method, Origin: ro.Origin, Path: ro.Path, Kind: kind, Def: compact.Bytes()})
		}
		c.Presets = append(c.Presets, p)
	}
	return c, nil
}

// ReadCatalog loads a stored catalog file.
func ReadCatalog(path string) (Catalog, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Catalog{}, err
	}
	var c Catalog
	if err := json.Unmarshal(raw, &c); err != nil {
		return Catalog{}, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

// WriteCatalog stores a catalog as compact JSON with one preset per line.
func WriteCatalog(path string, c Catalog) error {
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "{\"commit\":%q,\"presets\":[\n", c.Commit)
	for i, p := range c.Presets {
		var line bytes.Buffer
		enc := json.NewEncoder(&line)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(p); err != nil {
			return err
		}
		buf.Write(bytes.TrimRight(line.Bytes(), "\n"))
		if i < len(c.Presets)-1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('\n')
	}
	buf.WriteString("]}\n")
	return os.WriteFile(path, buf.Bytes(), 0o644)
}
