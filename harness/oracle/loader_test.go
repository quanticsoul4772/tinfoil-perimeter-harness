package oracle

import (
	"strings"
	"testing"
)

const researchFixture = `
- **F-G2-01**: Every refusal that reaches the HTTP handler is HTTP 403.
- **F-G4-08**: retired by audit (rule 1): outside the question list.
| F-G1-01 | :27 IDs set candidate order | x | refused | y | Yes |
Mentions F-G9-99 only in prose, not as a definition.
`

func TestResearchFindingIDs(t *testing.T) {
	ids, err := ResearchFindingIDs(strings.NewReader(researchFixture))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"F-G2-01", "F-G1-01"} {
		if !ids[want] {
			t.Errorf("missing active finding %s", want)
		}
	}
	for _, not := range []string{"F-G4-08", "F-G9-99"} {
		if ids[not] {
			t.Errorf("%s must not count as an active finding", not)
		}
	}
}

func TestLoadExpectationsRefusesInvalidRows(t *testing.T) {
	ids := map[string]bool{"F-G2-01": true}
	good := `[{"id":"r1","finding_id":"F-G2-01","preset":"github","operation_id":"x","case":"refusal_path","expected_verdict":"refused","group":"default"}]`
	if _, err := LoadExpectations(strings.NewReader(good), ids); err != nil {
		t.Fatalf("valid row refused: %v", err)
	}
	bad := map[string]string{
		"unknown finding": `[{"id":"r1","finding_id":"F-G2-99","preset":"-","operation_id":"-","case":"refusal_path","expected_verdict":"refused","group":"default"}]`,
		"bad case":        `[{"id":"r1","finding_id":"F-G2-01","preset":"-","operation_id":"-","case":"made_up","expected_verdict":"refused","group":"default"}]`,
		"bad group":       `[{"id":"r1","finding_id":"F-G2-01","preset":"-","operation_id":"-","case":"refusal_path","expected_verdict":"refused","group":"nightly"}]`,
		"bad question":    `[{"id":"r1","finding_id":"F-G2-01","preset":"-","operation_id":"-","case":"refusal_path","expected_verdict":"refused","group":"default","open_question":"Q-G9-1"}]`,
		"bad verdict":     `[{"id":"r1","finding_id":"F-G2-01","preset":"-","operation_id":"-","case":"refusal_path","expected_verdict":"maybe","group":"default"}]`,
		"duplicate id":    `[{"id":"r1","finding_id":"F-G2-01","preset":"-","operation_id":"-","case":"refusal_path","expected_verdict":"refused","group":"default"},{"id":"r1","finding_id":"F-G2-01","preset":"-","operation_id":"-","case":"refusal_path","expected_verdict":"refused","group":"default"}]`,
	}
	for name, raw := range bad {
		if _, err := LoadExpectations(strings.NewReader(raw), ids); err == nil {
			t.Errorf("%s: row accepted, want refusal", name)
		}
	}
}
