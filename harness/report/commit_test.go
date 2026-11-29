package report

import (
	"testing"

	"perimeter-failclosed/harness/oracle"
)

func TestCommitMismatch(t *testing.T) {
	if CommitMismatch(PinnedCommit) {
		t.Error("pinned commit reported as a mismatch")
	}
	if !CommitMismatch("3faf0c56940a4e3cc1bde75fc89d49e24e65a6d3") {
		t.Error("other commit not reported as a mismatch")
	}
}

func TestCompareCatalog(t *testing.T) {
	stored := oracle.Catalog{Presets: []oracle.PresetOps{
		{Name: "a", Operations: []oracle.Op{{ID: "a1", Method: "GET", Path: "/x", Kind: "http"}, {ID: "a2", Method: "POST", Path: "/y", Kind: "http"}}},
		{Name: "b", Operations: []oracle.Op{{ID: "b1", Method: "GET", Path: "/z", Kind: "http"}}},
	}}
	actual := oracle.Catalog{Presets: []oracle.PresetOps{
		{Name: "a", Operations: []oracle.Op{{ID: "a1", Method: "GET", Path: "/x", Kind: "http"}, {ID: "a3", Method: "GET", Path: "/w", Kind: "http"}}},
		{Name: "c", Operations: []oracle.Op{{ID: "c1", Method: "GET", Path: "/q", Kind: "http"}}},
	}}
	d := CompareCatalog(stored, actual)
	if len(d.MissingPresets) != 1 || d.MissingPresets[0] != "b" {
		t.Errorf("missing presets = %v, want [b]", d.MissingPresets)
	}
	if len(d.ExtraPresets) != 1 || d.ExtraPresets[0] != "c" {
		t.Errorf("extra presets = %v, want [c]", d.ExtraPresets)
	}
	if len(d.MissingOperations) != 1 || d.MissingOperations[0] != "a/a2" {
		t.Errorf("missing operations = %v, want [a/a2]", d.MissingOperations)
	}
	if len(d.ExtraOperations) != 1 || d.ExtraOperations[0] != "a/a3" {
		t.Errorf("extra operations = %v, want [a/a3]", d.ExtraOperations)
	}
	if d.Empty() {
		t.Error("differences reported as empty")
	}
	if !CompareCatalog(stored, stored).Empty() {
		t.Error("identical catalogs reported as different")
	}
	// An operation whose method or path changed is reported as changed (FR-001).
	changed := oracle.Catalog{Presets: []oracle.PresetOps{
		{Name: "a", Operations: []oracle.Op{{ID: "a1", Method: "GET", Path: "/x", Kind: "http"}, {ID: "a2", Method: "PUT", Path: "/y", Kind: "http"}}},
		{Name: "b", Operations: []oracle.Op{{ID: "b1", Method: "GET", Path: "/z2", Kind: "http"}}},
	}}
	dc := CompareCatalog(stored, changed)
	if len(dc.ChangedOperations) != 2 || dc.ChangedOperations[0] != "a/a2" || dc.ChangedOperations[1] != "b/b1" {
		t.Errorf("changed operations = %v, want [a/a2 b/b1]", dc.ChangedOperations)
	}
}
