package awscalls

import (
	"testing"

	"perimeter-failclosed/sdkcore/calltable"
)

// Each of the 16 aws family presets has at least one row with arguments of each effect class its one-operation
// endpoints have, read-only and change-effect (spec FR-018, FR-015, FR-004). Every AWS row is in the table
// (decisions.md D-IM-17), so the classes come from its one-operation rows.
func TestFamilyEffectClasses(t *testing.T) {
	tab, err := Table()
	if err != nil {
		t.Fatal(err)
	}
	classes := calltable.PresetClasses(tab.Rows)
	if len(classes) != 16 {
		t.Fatalf("%d aws presets with a one-operation endpoint, want 16: %v", len(classes), classes)
	}
	for preset, want := range classes {
		for _, class := range want {
			found := false
			for _, r := range tab.Rows {
				if r.Preset != preset || r.Match != calltable.MatchOne {
					continue
				}
				for _, c := range calltable.Classes(r.Effects) {
					if call, _ := Build(r); c == class && call != nil {
						found = true
					}
				}
			}
			if !found {
				t.Errorf("%s: no %s row with arguments", preset, class)
			}
		}
		t.Logf("%s: %v, each with a row with arguments", preset, want)
	}
}
