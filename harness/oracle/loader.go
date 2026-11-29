package oracle

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"strings"
)

// Expectation is one oracle row (data-model.md Expectation).
type Expectation struct {
	ID              string          `json:"id"`
	FindingID       string          `json:"finding_id"`
	Preset          string          `json:"preset"`
	OperationID     string          `json:"operation_id"`
	Case            string          `json:"case"`
	Request         json.RawMessage `json:"request,omitempty"`
	ExpectedVerdict string          `json:"expected_verdict"`
	ExpectedBody    string          `json:"expected_body,omitempty"`
	BodySource      string          `json:"body_source,omitempty"`
	Citation        string          `json:"citation,omitempty"`
	OpenQuestion    string          `json:"open_question,omitempty"`
	Group           string          `json:"group"`
	// ConnectionConfig, when set, is the HTTP connection config the request is sent through instead of
	// the preset's shipped one (F-G1-10 configured address ranges, F-G1-13 a claimed unmatched host).
	ConnectionConfig json.RawMessage `json:"connection_config,omitempty"`
	// ConnectionOrigin, when set, is the origin option an {origin} operation is served under, possibly
	// with a base path (F-G1-13), instead of the shipped config's first slot origin.
	ConnectionOrigin string `json:"connection_origin,omitempty"`
	// NotRun, when set, is the reason no request could be built for this row; the run records it not_run.
	NotRun string `json:"not_run,omitempty"`
}

// Cases, Groups and Verdicts are the closed lists in data-model.md.
var (
	Cases = set("conforming", "violating", "malformed", "refusal_path", "policy_default", "approval",
		"match_only", "allowed_control", "gate_state", "inventory", "effects", "pin")
	Groups   = set("default", "slow")
	Verdicts = set("matched_self", "matched_other", "unknown", "refused", "not_matched", "rejected",
		"forwarded", "denied", "approval_required", "custom_request", "upstream_failed_502", "listed",
		"mismatch_reported", "fingerprint_only", "raw_value_seen", "no_egress", "egress_seen",
		"no_upstream_response", "not_run")
	openQuestion = regexp.MustCompile(`\A(Q-G1-[1-6]|Q-G3-1)\z`)
)

func set(items ...string) map[string]bool {
	m := make(map[string]bool, len(items))
	for _, s := range items {
		m[s] = true
	}
	return m
}

var (
	bulletFinding = regexp.MustCompile(`^- \*\*(F-G[1-7]-[0-9]{2})\*\*:`)
	tableFinding  = regexp.MustCompile(`^\| (F-G[1-7]-[0-9]{2}) \|`)
)

// ResearchFindingIDs returns the finding IDs the research file defines, either as a bullet
// "- **F-Gx-nn**:" or as the first cell of a rule-table row. A definition marked
// "retired by audit" does not count.
func ResearchFindingIDs(r io.Reader) (map[string]bool, error) {
	ids := map[string]bool{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := sc.Text()
		m := bulletFinding.FindStringSubmatch(line)
		if m == nil {
			m = tableFinding.FindStringSubmatch(line)
		}
		if m == nil || strings.Contains(line, "retired by audit") {
			continue
		}
		ids[m[1]] = true
	}
	return ids, sc.Err()
}

// LoadExpectations decodes a JSON array of expectation rows and refuses any row that breaks
// data-model.md: a finding ID not in the research file, or a case, group, open question or
// verdict outside its closed list, or a repeated row ID. Rows are written from findings and
// the source at f3cbf08; nothing here is derived from observed output.
func LoadExpectations(r io.Reader, findings map[string]bool) ([]Expectation, error) {
	var rows []Expectation
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rows); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for i, e := range rows {
		where := fmt.Sprintf("row %d (%s)", i, e.ID)
		switch {
		case e.ID == "":
			return nil, fmt.Errorf("%s: id is empty", where)
		case seen[e.ID]:
			return nil, fmt.Errorf("%s: id repeated", where)
		case !findings[e.FindingID]:
			return nil, fmt.Errorf("%s: finding %q is not in the research file", where, e.FindingID)
		case !Cases[e.Case]:
			return nil, fmt.Errorf("%s: case %q is not in data-model.md", where, e.Case)
		case !Groups[e.Group]:
			return nil, fmt.Errorf("%s: group %q is not default or slow", where, e.Group)
		case e.OpenQuestion != "" && !openQuestion.MatchString(e.OpenQuestion):
			return nil, fmt.Errorf("%s: open question %q is not Q-G1-1..6 or Q-G3-1", where, e.OpenQuestion)
		case !Verdicts[e.ExpectedVerdict]:
			return nil, fmt.Errorf("%s: verdict %q is not in data-model.md", where, e.ExpectedVerdict)
		case e.Preset == "" || e.OperationID == "":
			return nil, fmt.Errorf("%s: preset and operation_id must be set (use - when not applicable)", where)
		}
		seen[e.ID] = true
	}
	return rows, nil
}
