package record

import (
	"fmt"
	"sort"
	"strings"

	"perimeter-failclosed/sdkcore/drift"
)

// Summary is the run-level information the summary reports besides the records (data-model.md Summary).
type Summary struct {
	ExpectationsCommit string
	PerimeterCommit    string
	Duration           string
	Unserved           []string     // dials no connection served (spec SC-008)
	BuildList          []drift.Diff // build-list differences (spec FR-022)
	Checks             []Check      // the command's success-criterion checks (data-model.md Summary)
	Sections           []Section    // further lists a command adds, such as labelled rows (decisions.md D-IM-22)
}

// Section is a titled list the summary prints after the fail records.
type Section struct {
	Title string
	Lines []string
}

// Check is one success-criterion check of a run.
type Check struct {
	Name string // the criterion, for example SC-002
	Text string // what was counted
	Pass bool
}

var outcomes = []string{"pass", "fail", "not_judged", "not_run", "not_covered"}

type counts map[string]int

func (c counts) row(name string) string {
	var b strings.Builder
	b.WriteString("| " + name + " |")
	for _, o := range outcomes {
		fmt.Fprintf(&b, " %d |", c[o])
	}
	return b.String()
}

func table(title, key string, groups map[string]counts) string {
	var b strings.Builder
	fmt.Fprintf(&b, "\n## %s\n\n| %s | pass | fail | not_judged | not_run | not_covered |\n|---|---|---|---|---|---|\n", title, key)
	names := make([]string, 0, len(groups))
	for n := range groups {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		b.WriteString(groups[n].row(n) + "\n")
	}
	return b.String()
}

func (s Summary) render(prefix string, records []Record) string {
	byGroup := map[string]counts{}
	bySubject := map[string]counts{}
	byConfig := map[string]counts{}
	notRun := map[string]int{}
	for _, r := range records {
		if byGroup[r.Group] == nil {
			byGroup[r.Group] = counts{}
		}
		byGroup[r.Group][r.Outcome]++
		subject := r.SDKModule
		if subject == "" {
			subject = r.Preset
		}
		if subject == "" {
			subject = r.Group
		}
		if bySubject[subject] == nil {
			bySubject[subject] = counts{}
		}
		bySubject[subject][r.Outcome]++
		if r.ConnectionConfig != "" {
			if byConfig[r.ConnectionConfig] == nil {
				byConfig[r.ConnectionConfig] = counts{}
			}
			byConfig[r.ConnectionConfig][r.Outcome]++
		}
		if r.sdkCall() && r.Outcome == "not_run" {
			notRun[r.SDKModule]++
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Spec 003 results: %s\n\n", prefix)
	fmt.Fprintf(&b, "- Expectations commit: %s\n", s.ExpectationsCommit)
	fmt.Fprintf(&b, "- Perimeter commit: %s\n", s.PerimeterCommit)
	mismatch := "no"
	if s.PerimeterCommit != s.ExpectationsCommit {
		mismatch = "yes"
	}
	fmt.Fprintf(&b, "- Commit mismatch: %s\n", mismatch)
	if s.Duration != "" {
		fmt.Fprintf(&b, "- Duration: %s\n", s.Duration)
	}
	fmt.Fprintf(&b, "- Records: %d\n", len(records))
	modules := make([]string, 0, len(notRun))
	for m := range notRun {
		modules = append(modules, m)
	}
	sort.Strings(modules)
	parts := make([]string, 0, len(modules))
	for _, m := range modules {
		parts = append(parts, fmt.Sprintf("%s %d", m, notRun[m]))
	}
	fmt.Fprintf(&b, "- FR-021 not-run calls: %s\n", orNone(strings.Join(parts, ", ")))
	fmt.Fprintf(&b, "- Unserved dials: %s\n", orNone(strings.Join(s.Unserved, ", ")))
	b.WriteString(table("By group", "Group", byGroup))
	b.WriteString(table("By SDK or preset", "SDK or preset", bySubject))
	if len(byConfig) > 0 {
		b.WriteString(table("By connection config", "Connection config", byConfig))
	}
	if len(s.Checks) > 0 {
		b.WriteString("\n## Checks\n\n| Check | Counted | Result |\n|---|---|---|\n")
		for _, c := range s.Checks {
			result := "fail"
			if c.Pass {
				result = "pass"
			}
			fmt.Fprintf(&b, "| %s | %s | %s |\n", c.Name, c.Text, result)
		}
	}
	b.WriteString("\n## Fail records\n\n")
	failed := 0
	for _, r := range records {
		if r.Outcome != "fail" {
			continue
		}
		if failed == 0 {
			b.WriteString("| SDK | Method | Source | Preset | Credential variant | Connection config | Expected operation | Observed |\n" +
				"|---|---|---|---|---|---|---|---|\n")
		}
		failed++
		fmt.Fprintf(&b, "| %s %s | %s | %s | %s | %s | %s | %s | %s |\n", r.SDKModule, r.SDKVersion, r.SDKMethod, r.Source,
			r.Preset, r.CredentialVariant, r.ConnectionConfig, r.ExpectedOperation, cell(r.Observed))
	}
	if failed == 0 {
		b.WriteString("none\n")
	}
	for _, sec := range s.Sections {
		fmt.Fprintf(&b, "\n## %s\n\n", sec.Title)
		if len(sec.Lines) == 0 {
			b.WriteString("none\n")
		}
		for _, l := range sec.Lines {
			b.WriteString(l + "\n")
		}
	}
	b.WriteString("\n## Build-list differences\n\n")
	if len(s.BuildList) == 0 {
		b.WriteString("none\n")
	} else {
		b.WriteString("| Module | Perimeter | Run | Drift |\n|---|---|---|---|\n")
		for _, d := range s.BuildList {
			mark := "no"
			if d.Drift {
				mark = "yes"
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", d.Module, d.Perimeter, d.Run, mark)
		}
	}
	return b.String()
}

// cell keeps a value on one table row.
func cell(s string) string {
	return strings.NewReplacer("|", `\|`, "\n", " ", "\r", " ").Replace(s)
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}
