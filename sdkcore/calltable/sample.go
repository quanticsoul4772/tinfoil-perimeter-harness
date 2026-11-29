package calltable

import "sort"

// change lists the effects that make an operation change-effect (research F-S6-01).
var change = map[string]bool{"write": true, "generate": true, "delete": true, "admin": true, "execute": true,
	"send": true, "share": true, "publish": true, "pay": true}

func readOnly(effects []string) bool {
	if len(effects) == 0 {
		return false
	}
	for _, e := range effects {
		if e != "read" {
			return false
		}
	}
	return true
}

func changeEffect(effects []string) bool {
	for _, e := range effects {
		if change[e] {
			return true
		}
	}
	return false
}

// Sample picks the rows sent for a sampled SDK (spec FR-004, FR-015, FR-018; decisions.md D-PL-08, D-AN-01):
// among rows matching exactly one operation, per SDK and per preset, the read-only and the change-effect row with
// the lowest operation ID, or the one present when only one effect class exists. Picked rows get send "sample".
func Sample(rows []Row) []Row {
	var one []Row
	for _, r := range rows {
		if r.Match == MatchOne {
			one = append(one, r)
		}
	}
	sort.SliceStable(one, func(i, j int) bool { return one[i].OperationID < one[j].OperationID })
	picked := map[int]bool{}
	pick := func(keep func(Row) bool) {
		for _, class := range []func([]string) bool{readOnly, changeEffect} {
			for i, r := range one {
				if keep(r) && class(r.Effects) {
					picked[i] = true
					break
				}
			}
		}
	}
	pick(func(Row) bool { return true })
	presets := map[string]bool{}
	for _, r := range one {
		presets[r.Preset] = true
	}
	for p := range presets {
		pick(func(r Row) bool { return r.Preset == p })
	}
	var out []Row
	for i, r := range one {
		if picked[i] {
			r.Send = SendSample
			out = append(out, r)
		}
	}
	return out
}

// Effect class names (spec FR-004).
const (
	ClassReadOnly     = "read-only"
	ClassChangeEffect = "change-effect"
)

// Classes returns the effect classes of an operation's effects: read-only, change-effect, or none.
func Classes(effects []string) []string {
	var out []string
	if readOnly(effects) {
		out = append(out, ClassReadOnly)
	}
	if changeEffect(effects) {
		out = append(out, ClassChangeEffect)
	}
	return out
}

// PresetClasses returns, per preset, the effect classes of the rows matching exactly one operation, read-only first.
func PresetClasses(rows []Row) map[string][]string {
	seen := map[string]map[string]bool{}
	for _, r := range rows {
		if r.Match != MatchOne {
			continue
		}
		if seen[r.Preset] == nil {
			seen[r.Preset] = map[string]bool{}
		}
		for _, c := range Classes(r.Effects) {
			seen[r.Preset][c] = true
		}
	}
	out := map[string][]string{}
	for p, s := range seen {
		for _, c := range []string{ClassReadOnly, ClassChangeEffect} {
			if s[c] {
				out[p] = append(out[p], c)
			}
		}
	}
	return out
}
