// Package record writes spec 003's results: a records file and a summary next to spec 002's in a run's output
// folder, with spec 003's own record schema (spec FR-007, FR-019, FR-021; decisions.md D-CL-03). Spec 002's
// results.jsonl and summary.md are never written.
package record

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// File prefixes: <prefix>-results.jsonl and <prefix>-summary.md (contracts/cli.md).
const (
	PrefixSDK        = "sdk"
	PrefixTinfoilSDK = "tinfoil-sdk"
)

// Record is one result (data-model.md; contracts/sdk-result-record.schema.json).
type Record struct {
	Group              string   `json:"group"`
	Outcome            string   `json:"outcome"`
	Reason             string   `json:"reason,omitempty"`
	PerimeterCommit    string   `json:"perimeter_commit"`
	Citation           string   `json:"citation"`
	Preset             string   `json:"preset,omitempty"`
	SDKModule          string   `json:"sdk_module,omitempty"`
	SDKVersion         string   `json:"sdk_version,omitempty"`
	SDKMethod          string   `json:"sdk_method,omitempty"`
	Source             string   `json:"source,omitempty"`
	CredentialVariant  string   `json:"credential_variant,omitempty"`
	ConnectionConfig   string   `json:"connection_config,omitempty"`
	ExpectedOperation  string   `json:"expected_operation,omitempty"`
	ExpectedEffects    []string `json:"expected_effects,omitempty"`
	Observed           string   `json:"observed,omitempty"`
	FurtherRequests    *int     `json:"further_requests,omitempty"`
	Refusal            string   `json:"refusal,omitempty"`
	ExpectedText       string   `json:"expected_text,omitempty"`
	ObservedText       string   `json:"observed_text,omitempty"`
	ConnectionInstance string   `json:"connection_instance,omitempty"`
	Check              string   `json:"check,omitempty"`
	Case               string   `json:"case,omitempty"`
	Expected           string   `json:"expected,omitempty"`
}

func (r Record) sdkCall() bool {
	return (r.Group == "sdk" || r.Group == "tinfoil-sdk") && r.Outcome != "not_covered"
}

// Writer writes one command's records and summary.
type Writer struct {
	prefix  string
	dir     string
	schema  *Schema
	pinned  map[string]string
	file    *os.File
	buf     *bufio.Writer
	records []Record
}

// Create opens <dir>/<prefix>-results.jsonl. pinned maps each SDK module to its pinned version (spec FR-020).
func Create(dir, prefix string, schema *Schema, pinned map[string]string) (*Writer, error) {
	if prefix != PrefixSDK && prefix != PrefixTinfoilSDK {
		return nil, fmt.Errorf("record: prefix %q is not %q or %q", prefix, PrefixSDK, PrefixTinfoilSDK)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	f, err := os.Create(filepath.Join(dir, prefix+"-results.jsonl"))
	if err != nil {
		return nil, err
	}
	return &Writer{prefix: prefix, dir: dir, schema: schema, pinned: pinned, file: f, buf: bufio.NewWriter(f)}, nil
}

// Check validates a record against the schema and the pinned versions.
func (w *Writer) Check(r Record) error {
	raw, err := json.Marshal(r)
	if err != nil {
		return err
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return err
	}
	if err := w.schema.Validate(v); err != nil {
		return fmt.Errorf("record does not validate: %w", err)
	}
	if r.sdkCall() {
		want, ok := w.pinned[r.SDKModule]
		if !ok {
			return fmt.Errorf("record: %s has no pinned version", r.SDKModule)
		}
		if r.SDKVersion != want {
			return fmt.Errorf("record: %s version %s is not the pinned %s (spec SC-015)", r.SDKModule, r.SDKVersion, want)
		}
	}
	return nil
}

// Write checks and appends one record.
func (w *Writer) Write(r Record) error {
	if err := w.Check(r); err != nil {
		return err
	}
	raw, _ := json.Marshal(r)
	if _, err := w.buf.Write(append(raw, '\n')); err != nil {
		return err
	}
	w.records = append(w.records, r)
	return nil
}

// Close flushes the records and writes <dir>/<prefix>-summary.md.
func (w *Writer) Close(s Summary) error {
	if err := w.buf.Flush(); err != nil {
		w.file.Close()
		return err
	}
	if err := w.file.Close(); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(w.dir, w.prefix+"-summary.md"), []byte(s.render(w.prefix, w.records)), 0o644)
}
