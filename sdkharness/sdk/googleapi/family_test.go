package googleapicalls

import (
	"testing"

	"perimeter-failclosed/sdkcore/calltable"
)

// Each of the 20 google family presets with a Google API package has at least one row with arguments of each effect
// class its one-operation endpoints have, read-only and change-effect (spec FR-018, FR-015, FR-004). The table holds
// the sample; its classes field gives each preset's classes before sampling (decisions.md D-IM-19).
func TestFamilyEffectClasses(t *testing.T) {
	tab, err := Table()
	if err != nil {
		t.Fatal(err)
	}
	if len(tab.Classes) != 20 {
		t.Fatalf("%d google presets with classes, want 20: %v", len(tab.Classes), tab.Classes)
	}
	for preset, want := range tab.Classes {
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
