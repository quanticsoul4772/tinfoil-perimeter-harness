package matchcheck

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tinfoilsh/confidential-agent-monitor/cmd/perimeter/config"
	"github.com/tinfoilsh/confidential-agent-monitor/cmd/perimeter/connections"
	"github.com/tinfoilsh/confidential-agent-monitor/connector/catalog"
	"github.com/tinfoilsh/confidential-agent-monitor/connector/slots"
	"github.com/tinfoilsh/confidential-agent-monitor/connector/web"

	"perimeter-failclosed/harness/report"
)

type malformedCase struct {
	Finding     string                     `json:"finding"`
	Check       string                     `json:"check"` // web, catalog or connection
	Description string                     `json:"description"`
	// ErrorContains is the error text the research file quotes for this class, when it quotes one
	// (F-G1-18: "invalid operation"). A rejection without it is a failure: rejected for another reason.
	ErrorContains string `json:"error_contains"`
	Preset      json.RawMessage            `json:"preset"`
	Presets     map[string]json.RawMessage `json:"presets"`
}

// RunMalformed loads each malformed definition in dir and records whether it is rejected (T031; FR-006,
// SC-010): at preset load through web.Parse, at catalog composition through catalog.Compose, or at
// connection setup through connections.Parse (research.md R-09).
func RunMalformed(dir, commit string, emit Emit) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		var c malformedCase
		if err := json.Unmarshal(raw, &c); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		r := report.Record{Preset: "-", OperationID: filepath.Base(f), FindingID: c.Finding, Expected: "rejected",
			Group: "default", PerimeterCommit: commit}
		if q := map[string]string{"F-G1-03": "Q-G1-2", "F-G1-13": "Q-G1-4", "F-G1-18": "Q-G1-5"}[c.Finding]; q != "" {
			r.OpenQuestion = q
		}
		stage, loadErr := loadMalformed(c)
		if loadErr != nil {
			r.Observed, r.Reason = "rejected", loadErr.Error()
		} else {
			r.Observed, r.Reason = "forwarded", "the definition loaded without error"
		}
		r.Outcome = report.Outcome("malformed", r.Expected, r.Observed, r.OpenQuestion)
		if loadErr != nil && c.ErrorContains != "" && !strings.Contains(loadErr.Error(), c.ErrorContains) {
			r.Outcome, r.Reason = report.Fail, fmt.Sprintf("rejected, but the error does not contain %q: %s", c.ErrorContains, loadErr)
		}
		// The rejection must come from the stage the class names (FR-006), not from decoding the JSON.
		if loadErr != nil && stage != c.Check {
			r.Outcome, r.Reason = report.Fail, fmt.Sprintf("rejected at %s, not at %s: %s", stage, c.Check, loadErr)
		}
		if err := emit(r); err != nil {
			return err
		}
	}
	return nil
}

// loadMalformed loads a definition and returns the stage that rejected it: "decode" for catalog.Decode,
// else the check's own stage (web, connection or catalog).
func loadMalformed(c malformedCase) (string, error) {
	switch c.Check {
	case "web":
		p, err := catalog.Decode(c.Preset)
		if err != nil {
			return "decode", err
		}
		_, err = web.Parse(httpConfig(p), c.Preset, nil, func(r json.RawMessage) (web.Slots, error) {
			return slots.Parse(r, slots.Options{Prefix: "tfm_", MaxSignedBody: 16 << 20})
		})
		return "web", err
	case "connection":
		p, err := catalog.Decode(c.Preset)
		if err != nil {
			return "decode", err
		}
		_, err = connections.Parse(config.ConnectionSpec{Name: "harness", Protocol: "http", Config: httpConfig(p), Definition: c.Preset})
		return "connection", err
	case "catalog":
		presets := map[string]*catalog.Preset{}
		for name, raw := range c.Presets {
			p, err := catalog.Decode(raw)
			if err != nil {
				return "decode", err
			}
			presets[name] = p
		}
		return "catalog", catalog.Compose(presets)
	}
	return "", fmt.Errorf("unknown check %q", c.Check)
}

func httpConfig(p *catalog.Preset) json.RawMessage {
	if c := p.Catalog.Connection["http"]; len(c) > 0 {
		return c
	}
	return json.RawMessage(`{}`)
}
