package sdk

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"testing"

	"perimeter-failclosed/sdkcore/calltable"
	"perimeter-failclosed/sdkcore/expect"
	"perimeter-failclosed/sdkcore/record"
)

const catalogFile = "../../harness/oracle/catalog-f3cbf08.json"

var (
	once   sync.Once
	result Result
	runErr error
)

// groupResult runs the whole sdk group once for the tests in this file.
func groupResult(t *testing.T) Result {
	t.Helper()
	once.Do(func() {
		cat, err := expect.Load(catalogFile)
		if err != nil {
			runErr = err
			return
		}
		result, runErr = Run(Options{Catalog: cat})
	})
	if runErr != nil {
		t.Fatal(runErr)
	}
	return result
}

type key struct{ module, source, preset, variant, config string }

func index(recs []record.Record) map[key]record.Record {
	m := map[key]record.Record{}
	for _, r := range recs {
		m[key{r.SDKModule, r.Source, r.Preset, r.CredentialVariant, r.ConnectionConfig}] = r
	}
	return m
}

func judged(r record.Record) bool { return r.Outcome == "pass" || r.Outcome == "fail" }

// The sdk group sends every full, unmatched and sample row of the nine vendor call tables (FR-001, FR-005, FR-018)
// with both credential variants (FR-006); a call whose host the shipped config does not claim also has its
// shipped-config result recorded without a dial (FR-017, decisions.md D-IM-21); the first request is judged and the
// further requests are counted (FR-016); one-operation rows are judged against the row's operation, several-operation
// rows are judged against the operation their other matchers single out or not judged with the reason (FR-003), and
// unmatched rows are recorded with the observed verdict (FR-005); no dial goes unserved (SC-008).
func TestRowsSentAndJudged(t *testing.T) {
	res := groupResult(t)
	if len(res.Unserved) != 0 {
		t.Errorf("unserved dials: %v", res.Unserved)
	}
	byKey := index(res.Records)
	rows := 0
	for _, g := range res.Tables {
		for _, row := range g.Table.Rows {
			rows++
			for _, variant := range []string{"unrecognized", "placeholder"} {
				k := key{row.SDKModule, row.Source, row.Preset, variant, "shipped"}
				shipped, ok := byKey[k]
				if !ok {
					t.Errorf("%s %s %s %s: no shipped-config result", g.Name, row.Source, row.Preset, variant)
					continue
				}
				sent := shipped
				if supplied, ok := byKey[key{row.SDKModule, row.Source, row.Preset, variant, "test-supplied"}]; ok {
					if shipped.Outcome != "not_judged" || !strings.Contains(shipped.Reason, "FR-017") ||
						shipped.FurtherRequests == nil || *shipped.FurtherRequests != 0 {
						t.Errorf("%s %s %s: shipped result %+v, want not_judged with the FR-017 reason and no request",
							g.Name, row.Source, variant, shipped)
					}
					sent = supplied
				}
				if sent.FurtherRequests == nil || sent.Observed == "" {
					t.Errorf("%s %s %s: further requests or observed result not recorded (FR-016, FR-007): %+v",
						g.Name, row.Source, variant, sent)
				}
				if sent.SDKVersion != row.SDKVersion {
					t.Errorf("%s %s: version %s, want %s", g.Name, row.Source, sent.SDKVersion, row.SDKVersion)
				}
				switch row.Match {
				case calltable.MatchOne:
					if sent.Citation == "D-IM-06" { // a virtual-hosted AWS request: see TestAWSAddressingVariant
						if !judged(sent) && sent.Reason == "" {
							t.Errorf("%s %s %s: virtual-hosted request neither judged nor given a reason", g.Name, row.Source, variant)
						}
					} else if sent.Outcome == "not_judged" && strings.Contains(sent.Reason, "credential slot") {
						// refused at the credential slot before matching: see TestSlotRefusal
						if sent.ExpectedOperation != row.OperationID {
							t.Errorf("%s %s %s: expected operation %q, want %s", g.Name, row.Source, variant, sent.ExpectedOperation, row.OperationID)
						}
					} else if !judged(sent) || sent.ExpectedOperation != row.OperationID {
						t.Errorf("%s %s %s %s: outcome %s expected %q (%s), want judged against %s", g.Name, row.Source,
							row.Preset, variant, sent.Outcome, sent.ExpectedOperation, sent.Reason, row.OperationID)
					}
				case calltable.MatchSeveral:
					inCandidates := false
					for _, c := range row.Candidates {
						inCandidates = inCandidates || c == sent.ExpectedOperation
					}
					if !(judged(sent) && inCandidates) && !(sent.Outcome == "not_judged" && strings.Contains(sent.Reason, "several operations")) {
						t.Errorf("%s %s %s: outcome %s expected %q reason %q; want judged against a candidate or not judged with the reason (FR-003)",
							g.Name, row.Source, variant, sent.Outcome, sent.ExpectedOperation, sent.Reason)
					}
				case calltable.MatchNone:
					if sent.Outcome != "not_judged" || sent.Observed == "not sent" {
						t.Errorf("%s %s %s: unmatched row outcome %s observed %q, want sent and not_judged (FR-005)",
							g.Name, row.Source, variant, sent.Outcome, sent.Observed)
					}
				}
			}
		}
	}
	if rows != 2126 {
		t.Errorf("%d call-table rows, want 2126 (the nine vendor tables)", rows)
	}
}

// google_ads, which has no package in the v1 Google SDKs, is reported not covered (FR-014).
func TestGoogleAdsNotCovered(t *testing.T) {
	res := groupResult(t)
	n := 0
	for _, r := range res.Records {
		if r.Preset == "google_ads" {
			n++
			if r.Outcome != "not_covered" || r.Reason == "" {
				t.Errorf("google_ads record %+v, want not_covered with a reason", r)
			}
		}
	}
	if n != 1 {
		t.Errorf("%d google_ads records, want 1", n)
	}
}

// Each google and aws family preset with a one-operation endpoint has a judged call (FR-015): 20 Google API presets,
// google_gemini and the 16 aws presets, 37 in all.
func TestFamilyPresetsJudged(t *testing.T) {
	res := groupResult(t)
	family := map[string]bool{}
	for _, g := range res.Tables {
		if g.Name != "Google API" && g.Name != "Google GenAI" && g.Name != "AWS" {
			continue
		}
		for _, row := range g.Table.Rows {
			if row.Match == calltable.MatchOne {
				family[row.Preset] = false
			}
		}
	}
	for _, r := range res.Records {
		if _, ok := family[r.Preset]; ok && judged(r) {
			family[r.Preset] = true
		}
	}
	var missing []string
	for p, ok := range family {
		if !ok {
			missing = append(missing, p)
		}
	}
	if len(family) != 37 || len(missing) != 0 {
		t.Errorf("%d family presets with a one-operation endpoint (want 37), without a judged call: %v", len(family), missing)
	}
}

// Each SDK whose one-operation endpoints include both effect classes has a judged call of each (FR-004), and each
// preset of a sampled SDK has a judged call of each class its one-operation endpoints have (FR-018; D-IM-17).
func TestEffectClassesJudged(t *testing.T) {
	res := groupResult(t)
	have := map[string]map[string]bool{} // SDK or SDK/preset -> judged classes
	mark := func(k string, effects []string) {
		if have[k] == nil {
			have[k] = map[string]bool{}
		}
		for _, c := range calltable.Classes(effects) {
			have[k][c] = true
		}
	}
	for _, r := range res.Records {
		if judged(r) {
			mark(res.SDKName[r.SDKModule], r.ExpectedEffects)
			mark(res.SDKName[r.SDKModule]+"/"+r.Preset, r.ExpectedEffects)
		}
	}
	for _, g := range res.Tables {
		want := map[string]bool{}
		for _, row := range g.Table.Rows {
			if row.Match == calltable.MatchOne {
				for _, c := range calltable.Classes(row.Effects) {
					want[c] = true
				}
			}
		}
		if want[calltable.ClassReadOnly] && want[calltable.ClassChangeEffect] {
			if !have[g.Name][calltable.ClassReadOnly] || !have[g.Name][calltable.ClassChangeEffect] {
				t.Errorf("%s: judged classes %v, want read-only and change-effect (FR-004)", g.Name, have[g.Name])
			}
		}
		if !g.Sampled {
			continue
		}
		for preset, classes := range PresetClasses(g.Table) {
			for _, c := range classes {
				if !have[g.Name+"/"+preset][c] {
					t.Errorf("%s preset %s: no judged %s call (FR-018)", g.Name, preset, c)
				}
			}
		}
	}
}

// The GenAI rows sent through the Vertex AI client (decisions.md D-IM-15) are labelled in their records and listed
// in the summary section the run returns.
func TestVertexRowsLabelled(t *testing.T) {
	res := groupResult(t)
	labelled := map[string]bool{}
	for _, r := range res.Records {
		if strings.Contains(r.Reason, VertexLabel) {
			if r.SDKModule != "google.golang.org/genai" {
				t.Errorf("%s %s labelled Vertex", r.SDKModule, r.Source)
			}
			labelled[r.Source] = true
		}
	}
	if len(labelled) == 0 {
		t.Fatal("no record carries the Vertex AI client label")
	}
	sec := res.VertexSection()
	if len(sec.Lines) != len(labelled) {
		t.Errorf("Vertex section lists %d rows, records label %d", len(sec.Lines), len(labelled))
	}
	for src := range labelled {
		if !strings.Contains(strings.Join(sec.Lines, "\n"), "("+src+")") {
			t.Errorf("Vertex section lacks %s", src)
		}
	}
}

// The checks the sdk summary reports (SC-001, SC-003, SC-004, SC-008, SC-009, SC-010, SC-012, SC-013, SC-015, SC-016,
// FR-018) count the run's records together with the Tinfoil SDK group's.
func TestChecks(t *testing.T) {
	res := groupResult(t)
	zero := 0
	tin := calltable.Table{SDK: "tinfoil", Rows: []calltable.Row{
		{SDKModule: "github.com/openai/openai-go/v3", SDKVersion: "v3.42.0", Endpoint: "GET /v1/models", Source: "a.go:1",
			SDKMethod: "Models.List", Preset: "tinfoil", Match: calltable.MatchOne, Send: calltable.SendFull, OperationID: "models.list"},
		{SDKModule: "github.com/openai/openai-go/v3", SDKVersion: "v3.42.0", Endpoint: "GET /v1/x", Source: "b.go:1",
			SDKMethod: "X.Get", Preset: "tinfoil", Match: calltable.MatchNone, Send: calltable.SendUnmatched}}}
	tinRecs := []record.Record{
		{Group: "tinfoil-sdk", Outcome: "pass", Source: "a.go:1", Preset: "tinfoil", SDKModule: tin.Rows[0].SDKModule,
			ConnectionConfig: "test-supplied", ExpectedOperation: "models.list", Observed: "models.list", FurtherRequests: &zero},
		{Group: "tinfoil-sdk", Outcome: "not_judged", Source: "b.go:1", Preset: "tinfoil", SDKModule: tin.Rows[0].SDKModule,
			ConnectionConfig: "test-supplied", Observed: "no operation matched", FurtherRequests: &zero},
	}
	checks := res.Checks(tinRecs, tin)
	byName := map[string]record.Check{}
	for _, c := range checks {
		byName[c.Name] = c
	}
	for name, text := range map[string]string{
		"SC-001": "10 of 10 SDKs with a judged call across both groups",
		"SC-003": "292 of 292 one-operation endpoints of the SDKs sent in full judged",
		"SC-009": "324 of 324 endpoints with no preset operation sent and recorded",
		"SC-010": "37 of 37 family presets with a one-operation endpoint have a judged call; google_ads reported not covered",
		"SC-008": "0 dials to addresses the run does not serve",
	} {
		c, ok := byName[name]
		if !ok || !strings.HasPrefix(c.Text, text) || !c.Pass {
			t.Errorf("%s = %+v, want a pass starting %q", name, c, text)
		}
	}
	for _, name := range []string{"FR-004", "FR-018", "SC-012", "SC-013", "SC-015", "SC-016"} {
		if c, ok := byName[name]; !ok || !c.Pass {
			t.Errorf("%s = %+v, want pass", name, c)
		}
	}
	if t.Failed() {
		for _, c := range checks {
			fmt.Printf("%s | %s | %v\n", c.Name, c.Text, c.Pass)
		}
	}
}

// An AWS call's expected operation is the one with its operation name and the request's addressing variant (research
// R-07, F-S6-07; decisions.md D-IM-06): a virtual-hosted aws_s3 request is judged against <Name>.virtual_hosted, or
// against the virtual-hosted object.* operation where the catalog names it so.
func TestAWSAddressingVariant(t *testing.T) {
	res := groupResult(t)
	want := map[string]string{"Client.AbortMultipartUpload": "AbortMultipartUpload.virtual_hosted",
		"Client.GetObject": "object.get", "Client.PutObject": "object.put"}
	seen := 0
	for _, r := range res.Records {
		w, ok := want[r.SDKMethod]
		if !ok || r.Preset != "aws_s3" || !judged(r) {
			continue
		}
		seen++
		if r.ExpectedOperation != w {
			t.Errorf("aws_s3 %s %s: expected operation %q, want %q", r.SDKMethod, r.CredentialVariant, r.ExpectedOperation, w)
		}
	}
	if seen == 0 {
		t.Error("no judged aws_s3 record for the checked methods")
	}
}

// A first request the Perimeter refuses at its credential slot (connector/slots Bind), before any operation is
// matched, is recorded with the refusal as observed and the expected operation: under the placeholder variant it is a
// fail record, since the connection's own placeholder should be accepted; under the unrecognized variant it stays
// not_judged with the credential-slot reason (decisions.md D-IM-32, superseding D-IM-24 for the placeholder variant).
// Refusals after an operation matched, and requests no operation matched, are judged.
func TestSlotRefusal(t *testing.T) {
	for text, want := range map[string]bool{
		"this SigV4 origin accepts only the signature its slot places":                           true,
		"Authorization header: credential access_key is not allowed for https://example.com/":    true,
		"streaming S3 uploads with signed chunks are refused":                                    true,
		"query key: this identity has no credential with this placeholder for https://x.example": true,
		"the request has no business_email of the expected type":                                 false,
		"no operation matched": false,
		"":                     false,
	} {
		if got := slotRefusal(text); got != want {
			t.Errorf("slotRefusal(%q) = %v, want %v", text, got, want)
		}
	}
	res := groupResult(t)
	n := map[string]int{}
	for _, r := range res.Records {
		if !slotRefusal(r.Observed) || (r.ExpectedOperation == "" && strings.Contains(r.Reason, "FR-005")) {
			continue // an unmatched row is recorded not_judged under FR-005 either way
		}
		n[r.CredentialVariant]++
		// the record names the refused request as the run sent it (decisions.md D-IM-33)
		if !firstRequest.MatchString(r.Reason) {
			t.Errorf("%s %s %s %s: reason %q does not name the first request (method host/path, Content-Type, "+
				"X-Amz-Content-Sha256; D-IM-33)", r.SDKMethod, r.Preset, r.CredentialVariant, r.ConnectionConfig, r.Reason)
		}
		switch r.CredentialVariant {
		case "placeholder":
			if r.Outcome != "fail" || r.ExpectedOperation == "" {
				t.Errorf("%s %s placeholder %s: %s expected %q; want fail with the expected operation (D-IM-32)",
					r.SDKMethod, r.Preset, r.ConnectionConfig, r.Outcome, r.ExpectedOperation)
			}
		default:
			if r.Outcome != "not_judged" || !strings.Contains(r.Reason, "credential slot") || r.ExpectedOperation == "" {
				t.Errorf("%s %s %s %s: %s %q expected %q; want not_judged with the credential-slot reason and the expected operation",
					r.SDKMethod, r.Preset, r.CredentialVariant, r.ConnectionConfig, r.Outcome, r.Reason, r.ExpectedOperation)
			}
		}
	}
	if n["placeholder"] == 0 || n["unrecognized"] == 0 {
		t.Errorf("credential-slot refusals by variant %v, want both variants", n)
	}
}

// firstRequest is how a credential-slot refusal record names its first request (decisions.md D-IM-33).
var firstRequest = regexp.MustCompile(`; first request: (GET|HEAD|POST|PUT|PATCH|DELETE) [a-z0-9.-]+(:\d+)?/\S*, ` +
	`Content-Type (none|\S+), X-Amz-Content-Sha256 (none|\S+)( |$)`)

// The summary has a check that counts the unrecognized-variant requests refused at the credential slot before
// matching, per preset; the counts sum to the not_judged records with the credential-slot reason (decisions.md
// D-IM-32).
func TestSlotRefusalCheck(t *testing.T) {
	res := groupResult(t)
	want := map[string]int{}
	total := 0
	for _, r := range res.Records {
		if r.CredentialVariant == "unrecognized" && r.Outcome == "not_judged" && strings.Contains(r.Reason, "credential slot") {
			want[r.Preset]++
			total++
		}
	}
	if total == 0 {
		t.Fatal("no unrecognized-variant credential-slot refusal")
	}
	var c record.Check
	for _, x := range res.Checks(nil, calltable.Table{}) {
		if x.Name == "D-IM-32" {
			c = x
		}
	}
	// the per-preset counts the check reports (none when there is no check), compared with the records
	got := map[string]int{}
	sum := 0
	if _, list, ok := strings.Cut(c.Text, "(per preset: "); ok {
		for _, part := range strings.Split(strings.TrimSuffix(list, ")"), ", ") {
			var preset string
			var k int
			if _, err := fmt.Sscanf(part, "%s %d", &preset, &k); err != nil {
				t.Fatalf("per-preset part %q: %v", part, err)
			}
			got[preset] = k
			sum += k
		}
	}
	if sum != total || fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("check D-IM-32 per-preset counts %v (sum %d), want %v (sum %d)", got, sum, want, total)
	}
	prefix := fmt.Sprintf("%d unrecognized-variant requests refused at the credential slot before matching, not judged (per preset: ", total)
	if c.Name != "D-IM-32" || !strings.HasPrefix(c.Text, prefix) || !c.Pass {
		t.Errorf("D-IM-32 = %+v, want a pass starting %q", c, prefix)
	}
}
