package report

import (
	"fmt"
	"os/exec"
	"sort"
	"strings"

	"perimeter-failclosed/harness/oracle"
)

// CheckoutCommit reads the commit of the Perimeter checkout under test (contracts/cli.md).
func CheckoutCommit(dir string) (string, error) {
	out, err := exec.Command("git", "-C", dir, "rev-parse", "HEAD").Output()
	if err != nil {
		return "", fmt.Errorf("git -C %s rev-parse HEAD: %w", dir, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// CommitMismatch reports whether commit differs from the pinned commit (FR-001).
func CommitMismatch(commit string) bool {
	return commit != PinnedCommit
}

// Differences lists presets and operations that differ between the stored f3cbf08 catalog and a
// checkout's catalog (FR-001). Operations are named preset/operation-id.
type Differences struct {
	MissingPresets    []string `json:"missing_presets"`
	ExtraPresets      []string `json:"extra_presets"`
	MissingOperations []string `json:"missing_operations"`
	ExtraOperations   []string `json:"extra_operations"`
}

// Empty reports whether there are no differences.
func (d Differences) Empty() bool {
	return len(d.MissingPresets)+len(d.ExtraPresets)+len(d.MissingOperations)+len(d.ExtraOperations) == 0
}

// CompareCatalog compares preset names and operation IDs.
func CompareCatalog(stored, actual oracle.Catalog) Differences {
	index := func(c oracle.Catalog) map[string]map[string]bool {
		m := map[string]map[string]bool{}
		for _, p := range c.Presets {
			ops := map[string]bool{}
			for _, op := range p.Operations {
				ops[op.ID] = true
			}
			m[p.Name] = ops
		}
		return m
	}
	s, a := index(stored), index(actual)
	var d Differences
	for name, ops := range s {
		aops, ok := a[name]
		if !ok {
			d.MissingPresets = append(d.MissingPresets, name)
			continue
		}
		for id := range ops {
			if !aops[id] {
				d.MissingOperations = append(d.MissingOperations, name+"/"+id)
			}
		}
		for id := range aops {
			if !ops[id] {
				d.ExtraOperations = append(d.ExtraOperations, name+"/"+id)
			}
		}
	}
	for name := range a {
		if _, ok := s[name]; !ok {
			d.ExtraPresets = append(d.ExtraPresets, name)
		}
	}
	for _, l := range [][]string{d.MissingPresets, d.ExtraPresets, d.MissingOperations, d.ExtraOperations} {
		sort.Strings(l)
	}
	return d
}
