package matchcheck

import (
	"regexp"
	"strings"
	"testing"

	"perimeter-failclosed/harness/oracle"
	"perimeter-failclosed/harness/report"
)

func loaded(t *testing.T) (oracle.Catalog, *Checker) {
	t.Helper()
	c, sources, err := LoadShipped()
	if err != nil {
		t.Fatal(err)
	}
	return c, NewChecker(sources)
}

func findOp(t *testing.T, c oracle.Catalog, preset, id string) oracle.Op {
	t.Helper()
	for _, p := range c.Presets {
		if p.Name != preset {
			continue
		}
		for _, op := range p.Operations {
			if op.ID == id {
				return op
			}
		}
	}
	t.Fatalf("operation %s/%s not found", preset, id)
	return oracle.Op{}
}

// T025: the checkout's shipped catalog equals the stored f3cbf08 catalog (FR-001, SC-001).
func TestLoadMatchesStoredCatalog(t *testing.T) {
	c, _ := loaded(t)
	stored, err := oracle.ReadCatalog("../oracle/catalog-f3cbf08.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Presets) != 192 {
		t.Errorf("presets = %d, want 192", len(c.Presets))
	}
	if d := report.CompareCatalog(stored, c); !d.Empty() {
		t.Errorf("checkout catalog differs from the stored one: %+v", d)
	}
}

// T026/T027: requests built from an operation's definition match that operation (FR-003).
func TestConformingRequestsMatchTheirOperation(t *testing.T) {
	c, ch := loaded(t)
	cases := []struct{ preset, id, wantURLPrefix, wantMethod string }{
		{"github", "activity/get-feeds", "https://api.github.com/feeds", "GET"},
		{"github", "actions/get-hosted-runner-for-org", "https://api.github.com/orgs/", "GET"},
		{"active_campaign", "ecom-graphql-delete", "https://example.com/api/3/ecom/graphql", "POST"},
	}
	for _, tc := range cases {
		op := findOp(t, c, tc.preset, tc.id)
		conn, err := ch.Conn(tc.preset)
		if err != nil {
			t.Fatalf("%s: %v", tc.preset, err)
		}
		req, skip, err := BuildConforming(conn, op)
		if err != nil || skip != "" {
			t.Fatalf("%s/%s: build error %v, skip %q", tc.preset, tc.id, err, skip)
		}
		if req.Method != tc.wantMethod || !strings.HasPrefix(req.URL, tc.wantURLPrefix) {
			t.Errorf("%s/%s: built %s %s, want %s %s...", tc.preset, tc.id, req.Method, req.URL, tc.wantMethod, tc.wantURLPrefix)
		}
		res, err := conn.Send(req)
		if err != nil {
			t.Fatalf("%s/%s: send: %v", tc.preset, tc.id, err)
		}
		if v := Classify(res, op.ID); v != "matched_self" {
			t.Errorf("%s/%s: verdict %s (operation %q, error %q), want matched_self", tc.preset, tc.id, v, res.OperationID, res.Err)
		}
	}
}

// A capture value is generated from its path pattern when no fixed sample matches.
func TestSampleMatchesPattern(t *testing.T) {
	// A pattern with a percent-encoded alternative and a plain one (zulip {email}) takes the plain one.
	for _, pat := range []string{"apple|google|office365", "[0-9]+", "[a-z]{3}-[0-9]{2}", `v[0-9]+\.[0-9]+`, "(?:prod|staging)-[a-f0-9]{8}", "[^/]+(@|%40)[^/]+"} {
		got, err := sample("x", map[string]string{"x": pat})
		if err != nil {
			t.Errorf("%s: %v", pat, err)
			continue
		}
		if !regexp.MustCompile(`\A(?:` + pat + `)\z`).MatchString(got) {
			t.Errorf("%s: sample %q does not match", pat, got)
		}
	}
}

// A rest capture ({name*}) may span segments: its generated value may contain "/", with no empty,
// "." or ".." segment.
func TestRestSampleMayContainSlash(t *testing.T) {
	for _, pat := range []string{"[^/]+/.+", ".+/.+", "[^/]+/[^/]+(?:/[^/]+/[^/]+)*", "[^:]+:/content", "(?:dav/(?:files|trashbin|versions|uploads)/[^/]+|webdav)(?:/.*)?"} {
		got, err := sampleRest("x", map[string]string{"x": pat})
		if err != nil {
			t.Errorf("%s: %v", pat, err)
			continue
		}
		if !regexp.MustCompile(`\A(?:` + pat + `)\z`).MatchString(got) {
			t.Errorf("%s: sample %q does not match", pat, got)
		}
		for _, seg := range strings.Split(got, "/") {
			if seg == "" || seg == "." || seg == ".." {
				t.Errorf("%s: sample %q has an empty or dot segment", pat, got)
			}
		}
	}
	c, ch := loaded(t)
	for _, k := range [][2]string{{"g_suite_admin", "directory.orgunits.get.nested"}, {"next_cloud", "dav.files.get"}, {"microsoft_onedrive", "path.upload"}} {
		op := findOp(t, c, k[0], k[1])
		sub := oracle.Catalog{Presets: []oracle.PresetOps{{Name: k[0], Operations: []oracle.Op{op}}}}
		var got collect
		if _, err := RunConforming(sub, ch, 1, report.PinnedCommit, got.add); err != nil {
			t.Fatal(err)
		}
		if r := got.recs[0]; r.Outcome != report.Pass {
			t.Errorf("%s/%s: observed %s (%s)", k[0], k[1], r.Observed, r.Reason)
		}
	}
}

// FR-003: conforming requests supply required scope fields, a form body for form operations, an origin
// from an origin set the connection serves, and captures generated from their patterns.
func TestConformingBuilderCoversDefinitionShapes(t *testing.T) {
	c, ch := loaded(t)
	for _, tc := range []struct{ preset, id string }{
		{"active_campaign", "createBroadcast"},                          // required body scope fields
		{"baserow", "admin_block_user_template.form.44156d604629"},      // form body
		{"bamboo_hr", "0158de7cde2a4c4cf577f0b25070d809"},               // {origin} through the origin set
		{"cal", "CalendarsController_check"},                            // alternation path pattern
		{"linear", "agentSessionRestartWithDefaultModel"},               // GraphQL argument selector
		{"monday_com", "allowed_sequences_to_enroll"},                   // GraphQL argument selector
		{"active_campaign", "bulk-create-conversion-labels"},            // body root of type array
		{"google_firebase_cloud_firestore", "projects.databases.documents.createDocument.nested"}, // rest capture with a pattern
		{"telegram", "sendDice.form.paid_broadcast"},                                              // form field literal that is not a string
	} {
		op := findOp(t, c, tc.preset, tc.id)
		conn, err := ch.Conn(tc.preset)
		if err != nil {
			t.Fatalf("%s: %v", tc.preset, err)
		}
		req, skip, err := BuildConforming(conn, op)
		if err != nil || skip != "" {
			t.Errorf("%s/%s: build error %v, skip %q", tc.preset, tc.id, err, skip)
			continue
		}
		res, err := conn.Send(req)
		if err != nil {
			t.Errorf("%s/%s: send: %v", tc.preset, tc.id, err)
			continue
		}
		if v := Classify(res, op.ID); v != "matched_self" {
			t.Errorf("%s/%s: %s %s → %s (%s %s)", tc.preset, tc.id, req.Method, req.URL, v, res.Err, res.OperationID)
		}
	}
}

// A capture whose pattern requires percent-encoding depends on parked item P-03 (spec Assumptions); the
// operation is recorded not_run with that reason.
func TestPercentEncodedCaptureIsP03(t *testing.T) {
	c, ch := loaded(t)
	op := findOp(t, c, "circle_ci", "getPipelineByNumber")
	conn, err := ch.Conn("circle_ci")
	if err != nil {
		t.Fatal(err)
	}
	_, skip, err := BuildConforming(conn, op)
	if err != nil || !strings.Contains(skip, "P-03") {
		t.Errorf("build: error %v, skip %q; want a skip reason naming P-03", err, skip)
	}
}

// FR-004 / F-G1-02: a capture that violates its path pattern does not match the operation.
func TestCapturePatternViolation(t *testing.T) {
	_, ch := loaded(t)
	conn, err := ch.Conn("github")
	if err != nil {
		t.Fatal(err)
	}
	res, err := conn.Send(&Req{Method: "GET", URL: "https://api.github.com/orgs/acme/actions/hosted-runners/not-a-number"})
	if err != nil {
		t.Fatal(err)
	}
	if v := Classify(res, "actions/get-hosted-runner-for-org"); v == "matched_self" {
		t.Errorf("violating request matched the operation it violates")
	}
}

// FR-007 / F-G1-16: sensitive query values are fingerprinted for valid, unknown and invalid requests.
func TestSensitiveQueryFingerprinted(t *testing.T) {
	_, ch := loaded(t)
	conn, err := ch.Conn("active_campaign")
	if err != nil {
		t.Fatal(err)
	}
	raw := "harnessRAWsecret42"
	for name, url := range map[string]string{
		"valid":   "https://example.com/api/3/brandings?api_key=" + raw,
		"unknown": "https://example.com/api/3/no-such-thing?api_key=" + raw,
		"invalid": "https://example.com/api/3//brandings?api_key=" + raw,
	} {
		res, err := conn.Send(&Req{Method: "GET", URL: url})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if res.Event == "" {
			t.Fatalf("%s: the gate saw no event", name)
		}
		if strings.Contains(res.Event, raw) {
			t.Errorf("%s: recorded facts contain the raw sensitive value", name)
		}
		if !strings.Contains(res.Event, "sha256:") {
			t.Errorf("%s: recorded facts lack a sha256 fingerprint", name)
		}
	}
}
