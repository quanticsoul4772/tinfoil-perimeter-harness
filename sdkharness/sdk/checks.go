package sdk

import (
	"fmt"
	"sort"
	"strings"

	"perimeter-failclosed/sdkcore/calltable"
	"perimeter-failclosed/sdkcore/connconfig"
	"perimeter-failclosed/sdkcore/record"
)

// TinfoilName is the Tinfoil SDK's name in the checks; its results come from the sdkcheck-tinfoil run.
const TinfoilName = "Tinfoil SDK"

func isJudged(r record.Record) bool { return r.Outcome == "pass" || r.Outcome == "fail" }

type rowKey struct{ module, source, preset string }

func keyOf(r record.Record) rowKey    { return rowKey{r.SDKModule, r.Source, r.Preset} }
func rowKeyOf(r calltable.Row) rowKey { return rowKey{r.SDKModule, r.Source, r.Preset} }
func sent(r record.Record) bool {
	return r.Observed != "" && r.Observed != "not sent" && r.Outcome != "not_run"
}
func names(m map[string]int) []string    { return sortedKeys(m) }
func classSet(effects []string) []string { return calltable.Classes(effects) }

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func list(parts []string) string {
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, ", ")
}

// Checks counts the success criteria the sdk summary reports, over the run's records together with the Tinfoil SDK
// group's records and call table (spec SC-001, SC-003, SC-004, SC-008, SC-009, SC-010, SC-012, SC-013, SC-015,
// SC-016; FR-018 per preset, decisions.md D-IM-17). SC-017 is the command's, which holds the build list.
func (res Result) Checks(tinfoil []record.Record, tinTable calltable.Table) []record.Check {
	type sdkTab struct {
		name    string
		sampled bool
		table   calltable.Table
	}
	tabs := []sdkTab{{name: TinfoilName, table: tinTable}}
	for _, t := range res.Tables {
		tabs = append(tabs, sdkTab{t.Name, t.Sampled, t.Table})
	}
	all := append(append([]record.Record(nil), res.Records...), tinfoil...)
	nameOf := func(r record.Record) string {
		if r.Group == "tinfoil-sdk" {
			return TinfoilName
		}
		return res.SDKName[r.SDKModule]
	}

	judgedRow := map[rowKey]bool{}
	sentRow := map[rowKey]bool{}
	judgedSDK := map[string]bool{}
	classes := map[string]map[string]bool{} // SDK name, and SDK name/preset -> judged classes
	mark := func(k string, effects []string) {
		if classes[k] == nil {
			classes[k] = map[string]bool{}
		}
		for _, c := range classSet(effects) {
			classes[k][c] = true
		}
	}
	judgedPreset := map[string]bool{}
	for _, r := range all {
		if isJudged(r) {
			judgedRow[keyOf(r)] = true
			judgedSDK[nameOf(r)] = true
			judgedPreset[r.Preset] = true
			mark(nameOf(r), r.ExpectedEffects)
			mark(nameOf(r)+"/"+r.Preset, r.ExpectedEffects)
		}
		if sent(r) {
			sentRow[keyOf(r)] = true
		}
	}

	var checks []record.Check

	// SC-001
	var missing []string
	for _, t := range tabs {
		if !judgedSDK[t.name] {
			missing = append(missing, t.name)
		}
	}
	checks = append(checks, record.Check{Name: "SC-001",
		Text: fmt.Sprintf("%d of %d SDKs with a judged call across both groups (without one: %s)", len(tabs)-len(missing),
			len(tabs), list(missing)), Pass: len(missing) == 0 && len(tinfoil) > 0})

	// SC-003 and the sample rule per sampled SDK
	full, fullJudged := 0, 0
	var parts, samplePass, sampleFail []string
	for _, t := range tabs {
		if t.sampled {
			ok := classes[t.name][calltable.ClassReadOnly] && classes[t.name][calltable.ClassChangeEffect]
			for preset, cs := range PresetClasses(t.table) {
				for _, c := range cs {
					ok = ok && classes[t.name+"/"+preset][c]
				}
			}
			if ok {
				samplePass = append(samplePass, t.name)
			} else {
				sampleFail = append(sampleFail, t.name)
			}
			continue
		}
		n, j := 0, 0
		for _, row := range t.table.Rows {
			if row.Match == calltable.MatchOne {
				n++
				if judgedRow[rowKeyOf(row)] {
					j++
				}
			}
		}
		full, fullJudged = full+n, fullJudged+j
		parts = append(parts, fmt.Sprintf("%s %d of %d", t.name, j, n))
	}
	checks = append(checks, record.Check{Name: "SC-003",
		Text: fmt.Sprintf("%d of %d one-operation endpoints of the SDKs sent in full judged (%s); sampled SDKs meeting FR-018's sample rule: %s; not meeting it: %s",
			fullJudged, full, strings.Join(parts, ", "), list(samplePass), list(sampleFail)),
		Pass: fullJudged == full && len(sampleFail) == 0})

	// FR-018 per family preset of the sampled SDKs (decisions.md D-IM-17)
	presets, presetsOK := 0, 0
	var perSDK, short []string
	for _, t := range tabs {
		if !t.sampled {
			continue
		}
		pc := PresetClasses(t.table)
		ok := 0
		for _, preset := range sortedKeys(pc) {
			good := true
			for _, c := range pc[preset] {
				if !classes[t.name+"/"+preset][c] {
					good = false
					short = append(short, t.name+" "+preset+" "+c)
				}
			}
			if good {
				ok++
			}
		}
		presets, presetsOK = presets+len(pc), presetsOK+ok
		perSDK = append(perSDK, fmt.Sprintf("%s %d of %d", t.name, ok, len(pc)))
	}
	checks = append(checks, record.Check{Name: "FR-018",
		Text: fmt.Sprintf("%d of %d presets of the sampled SDKs have a judged call of each effect class their one-operation endpoints have (%s; missing: %s)",
			presetsOK, presets, strings.Join(perSDK, ", "), list(short)), Pass: presets > 0 && presetsOK == presets})

	// SC-004 / FR-004
	var both, bothShort []string
	for _, t := range tabs {
		want := map[string]bool{}
		for _, row := range t.table.Rows {
			if row.Match == calltable.MatchOne {
				for _, c := range classSet(row.Effects) {
					want[c] = true
				}
			}
		}
		if want[calltable.ClassReadOnly] && want[calltable.ClassChangeEffect] {
			both = append(both, t.name)
			if !classes[t.name][calltable.ClassReadOnly] || !classes[t.name][calltable.ClassChangeEffect] {
				bothShort = append(bothShort, t.name)
			}
		}
	}
	checks = append(checks, record.Check{Name: "FR-004",
		Text: fmt.Sprintf("%d of %d SDKs with both effect classes have a judged read-only and a judged change-effect call (SC-004; without: %s)",
			len(both)-len(bothShort), len(both), list(bothShort)), Pass: len(bothShort) == 0})

	// SC-009
	unmatched, recorded := 0, 0
	per := map[string][2]int{}
	for _, t := range tabs {
		for _, row := range t.table.Rows {
			if row.Match != calltable.MatchNone {
				continue
			}
			c := per[t.name]
			c[1]++
			unmatched++
			if sentRow[rowKeyOf(row)] {
				c[0]++
				recorded++
			}
			per[t.name] = c
		}
	}
	var unParts []string
	for _, n := range sortedKeys(per) {
		unParts = append(unParts, fmt.Sprintf("%s %d of %d", n, per[n][0], per[n][1]))
	}
	checks = append(checks, record.Check{Name: "SC-009",
		Text: fmt.Sprintf("%d of %d endpoints with no preset operation sent and recorded (%s)", recorded, unmatched,
			strings.Join(unParts, ", ")), Pass: recorded == unmatched && unmatched > 0})

	// SC-010 / FR-014 / FR-015
	family := map[string]bool{}
	for _, t := range res.Tables {
		if t.Name != "Google API" && t.Name != "Google GenAI" && t.Name != "AWS" {
			continue
		}
		for _, row := range t.Table.Rows {
			if row.Match == calltable.MatchOne {
				family[row.Preset] = judgedPreset[row.Preset]
			}
		}
	}
	famOK := 0
	var famMissing []string
	for _, p := range sortedKeys(family) {
		if family[p] {
			famOK++
		} else {
			famMissing = append(famMissing, p)
		}
	}
	adsNotCovered := false
	for _, r := range res.Records {
		if r.Preset == "google_ads" && r.Outcome == "not_covered" {
			adsNotCovered = true
		}
	}
	ads := "google_ads reported not covered"
	if !adsNotCovered {
		ads = "google_ads not reported"
	}
	checks = append(checks, record.Check{Name: "SC-010",
		Text: fmt.Sprintf("%d of %d family presets with a one-operation endpoint have a judged call; %s (without a judged call: %s)",
			famOK, len(family), ads, list(famMissing)), Pass: famOK == len(family) && len(family) > 0 && adsNotCovered})

	// SC-008, SC-012, SC-013, SC-015, SC-016 over the run's records
	results, withFurther, pinnedOK, notRun, notRunReason := 0, 0, 0, 0, 0
	notRunPer := map[string]int{}
	shippedFor := map[[4]string]bool{}
	var supplied [][4]string
	for _, r := range res.Records {
		if r.Outcome == "not_covered" {
			continue
		}
		results++
		if r.FurtherRequests != nil {
			withFurther++
		}
		if r.SDKVersion != "" && r.SDKVersion == res.Pinned[r.SDKModule] {
			pinnedOK++
		}
		if r.Outcome == "not_run" {
			notRun++
			notRunPer[res.SDKName[r.SDKModule]]++
			if r.Reason != "" {
				notRunReason++
			}
		}
		k := [4]string{r.SDKModule, r.Source, r.Preset, r.CredentialVariant}
		if r.ConnectionConfig == string(connconfig.TestSupplied) {
			supplied = append(supplied, k)
		} else {
			shippedFor[k] = true
		}
	}
	paired := 0
	for _, k := range supplied {
		if shippedFor[k] {
			paired++
		}
	}
	var nrParts []string
	for _, n := range names(notRunPer) {
		nrParts = append(nrParts, fmt.Sprintf("%s %d", n, notRunPer[n]))
	}
	checks = append(checks,
		record.Check{Name: "SC-008", Text: fmt.Sprintf("%d dials to addresses the run does not serve", len(res.Unserved)),
			Pass: len(res.Unserved) == 0},
		record.Check{Name: "SC-012", Text: fmt.Sprintf("%d of %d SDK call results record further requests", withFurther, results),
			Pass: withFurther == results},
		record.Check{Name: "SC-013", Text: fmt.Sprintf("%d of %d results under a test-supplied config say test-supplied and have their shipped-config result recorded",
			paired, len(supplied)), Pass: paired == len(supplied)},
		record.Check{Name: "SC-015", Text: fmt.Sprintf("%d of %d SDK call results name the pinned module version", pinnedOK, results),
			Pass: pinnedOK == results},
		record.Check{Name: "SC-016", Text: fmt.Sprintf("%d of %d not-run calls carry a reason (per SDK: %s)", notRunReason, notRun, list(nrParts)),
			Pass: notRunReason == notRun},
	)
	return append(checks, res.slotRefusalCheck())
}

// slotRefusalCheck counts, per preset, the unrecognized-variant requests the Perimeter refused at its credential slot
// before matching, recorded not_judged; it passes when each names its expected operation and observed refusal
// (decisions.md D-IM-32).
func (res Result) slotRefusalCheck() record.Check {
	per := map[string]int{}
	total, complete := 0, 0
	for _, r := range res.Records {
		if r.CredentialVariant != "unrecognized" || r.Outcome != "not_judged" || !strings.HasPrefix(r.Reason, slotReason) {
			continue
		}
		total++
		per[r.Preset]++
		if r.ExpectedOperation != "" && slotRefusal(r.Observed) {
			complete++
		}
	}
	var parts []string
	for _, p := range names(per) {
		parts = append(parts, fmt.Sprintf("%s %d", p, per[p]))
	}
	return record.Check{Name: "D-IM-32",
		Text: fmt.Sprintf("%d unrecognized-variant requests refused at the credential slot before matching, not judged (per preset: %s)",
			total, list(parts)), Pass: complete == total}
}
