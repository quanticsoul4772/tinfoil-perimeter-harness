// Package calltable holds the committed call table of one SDK: one row per SDK endpoint and preset, generated from
// the pinned SDK source (data-model.md Call table row; decisions.md D-PL-07).
package calltable

import (
	"encoding/json"
	"fmt"
	"os"
)

// Match values: how many preset operations the endpoint matches (research F-S6-02).
const (
	MatchOne     = "one"
	MatchSeveral = "several"
	MatchNone    = "none"
)

// Send values: why the row is sent (spec FR-005, FR-018).
const (
	SendFull      = "full"
	SendSample    = "sample"
	SendUnmatched = "unmatched"
)

// Row is one SDK endpoint matched against one preset.
type Row struct {
	SDKModule   string   `json:"sdk_module"`
	SDKVersion  string   `json:"sdk_version"`
	Endpoint    string   `json:"endpoint"` // "METHOD path", or the AWS operation name
	Source      string   `json:"source"`   // SDK source file:line
	SDKMethod   string   `json:"sdk_method"`
	Preset      string   `json:"preset"`
	Match       string   `json:"match"`
	Send        string   `json:"send"`
	OperationID string   `json:"operation_id,omitempty"` // when match is one
	Effects     []string `json:"effects,omitempty"`      // when match is one
	Candidates  []string `json:"candidates,omitempty"`   // when match is several
}

// Validate checks the required fields and the enums.
func (r Row) Validate() error {
	for name, v := range map[string]string{"sdk_module": r.SDKModule, "sdk_version": r.SDKVersion,
		"endpoint": r.Endpoint, "source": r.Source, "sdk_method": r.SDKMethod, "preset": r.Preset} {
		if v == "" {
			return fmt.Errorf("call-table row %q: %s is empty", r.Endpoint, name)
		}
	}
	switch r.Match {
	case MatchOne, MatchSeveral, MatchNone:
	default:
		return fmt.Errorf("call-table row %q: match %q is not one, several or none", r.Endpoint, r.Match)
	}
	switch r.Send {
	case SendFull, SendSample, SendUnmatched:
	default:
		return fmt.Errorf("call-table row %q: send %q is not full, sample or unmatched", r.Endpoint, r.Send)
	}
	if r.Match == MatchOne && r.OperationID == "" {
		return fmt.Errorf("call-table row %q: match one without operation_id", r.Endpoint)
	}
	return nil
}

// Table is one SDK's call table.
type Table struct {
	SDK          string `json:"sdk"`
	Endpoints    int    `json:"endpoints,omitempty"`     // endpoints the generator found
	OneOperation int    `json:"one_operation,omitempty"` // endpoint and preset pairs matching exactly one operation
	// Classes, for a sampled table, gives per preset the effect classes of its one-operation endpoints before
	// sampling, which the sample covers (spec FR-004, FR-015; decisions.md D-IM-19).
	Classes map[string][]string `json:"classes,omitempty"`
	Rows    []Row               `json:"rows"`
}

// Load reads a call table.
func Load(path string) (Table, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Table{}, err
	}
	var t Table
	if err := json.Unmarshal(raw, &t); err != nil {
		return Table{}, fmt.Errorf("%s: %w", path, err)
	}
	for _, r := range t.Rows {
		if err := r.Validate(); err != nil {
			return Table{}, fmt.Errorf("%s: %w", path, err)
		}
	}
	return t, nil
}

// Save writes a call table.
func (t Table) Save(path string) error {
	for _, r := range t.Rows {
		if err := r.Validate(); err != nil {
			return err
		}
	}
	raw, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}
