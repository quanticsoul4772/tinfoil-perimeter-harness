package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"perimeter-failclosed/harness/inventory"
	"perimeter-failclosed/harness/oracle"
	"perimeter-failclosed/harness/report"
)

const specsDirDefault = "harness/testdata/vendor-specs"

// The vendor spec copies are not committed (decisions.md D-I-04); this .gitignore keeps only itself and
// the manifest under version control.
const specsGitignore = "*\n!.gitignore\n!manifest.json\n"

func readLock(perimeter string) ([]byte, []byte, error) {
	sources, err := os.ReadFile(filepath.Join(perimeter, "dev/presets/sources.json"))
	if err != nil {
		return nil, nil, err
	}
	lock, err := os.ReadFile(filepath.Join(perimeter, "dev/presets/sources.lock.json"))
	return sources, lock, err
}

// cmdFetch stores every locked vendor spec with its sha256 and writes the manifest (T038).
func cmdFetch(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("fetch-vendor-specs", flag.ContinueOnError)
	fs.SetOutput(stderr)
	perimeter := fs.String("perimeter", "", "Perimeter checkout whose dev/presets lock lists the specs")
	dir := fs.String("dir", specsDirDefault, "directory for the stored copies and manifest.json")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *perimeter == "" {
		fmt.Fprintln(stderr, "fetch-vendor-specs: --perimeter is required")
		return 2
	}
	_, lockJSON, err := readLock(*perimeter)
	if err != nil {
		fmt.Fprintln(stderr, "fetch-vendor-specs:", err)
		return 2
	}
	var lock map[string][]inventory.LockEntry
	if err := json.Unmarshal(lockJSON, &lock); err != nil {
		fmt.Fprintln(stderr, "fetch-vendor-specs:", err)
		return 2
	}
	var entries []inventory.LockEntry
	presets := map[string][]string{} // locked URL -> the preset sources that lock it
	for name, list := range lock {
		entries = append(entries, list...)
		for _, e := range list {
			presets[e.URL] = append(presets[e.URL], name)
		}
	}
	names := func(url string) string {
		sort.Strings(presets[url])
		return strings.Join(presets[url], ",")
	}
	m, err := inventory.Fetch(entries, *dir, &http.Client{Timeout: 3 * time.Minute}, 8)
	if err != nil {
		fmt.Fprintln(stderr, "fetch-vendor-specs:", err)
		return 2
	}
	if err := os.WriteFile(filepath.Join(*dir, ".gitignore"), []byte(specsGitignore), 0o644); err != nil {
		fmt.Fprintln(stderr, "fetch-vendor-specs:", err)
		return 2
	}
	raw, _ := json.MarshalIndent(m, "", " ")
	if err := os.WriteFile(filepath.Join(*dir, "manifest.json"), append(raw, '\n'), 0o644); err != nil {
		fmt.Fprintln(stderr, "fetch-vendor-specs:", err)
		return 2
	}
	counts := map[string]int{}
	for _, e := range m.Entries {
		counts[e.Status]++
	}
	fmt.Fprintf(stdout, "stored %d specs in %s: matches_lock %d, differs_from_lock %d, fetch_failed %d\n",
		len(m.Entries), *dir, counts["matches_lock"], counts["differs_from_lock"], counts["fetch_failed"])
	for _, e := range m.Entries {
		if e.Status == "fetch_failed" {
			fmt.Fprintf(stdout, "fetch failed: %s (%s): %s\n", names(e.URL), e.URL, e.Error)
		}
		if e.Status == "differs_from_lock" {
			fmt.Fprintf(stdout, "differs from the lock: %s (%s): locked %s, stored %s\n", names(e.URL), e.URL, e.LockedSHA256, e.StoredSHA256)
		}
	}
	return 0
}

type presetHTTPFlags struct {
	HTTP *struct {
		FormatSuffixes []string `json:"format_suffixes"`
		TrailingSlash  bool     `json:"trailing_slash"`
	} `json:"http"`
}

// cmdInventory compares vendor specs with preset operations and writes inventory.md (T040, T041).
func cmdInventory(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("inventory", flag.ContinueOnError)
	fs.SetOutput(stderr)
	perimeter := fs.String("perimeter", "", "Perimeter checkout to compare")
	specsDir := fs.String("specs", specsDirDefault, "stored vendor spec copies and manifest.json")
	out := fs.String("out", "", "output directory (default out/<timestamp>)")
	noCommit := fs.Bool("no-commit-check", false, "do not read the checkout's commit (for test fixtures)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *perimeter == "" {
		fmt.Fprintln(stderr, "inventory: --perimeter is required")
		return 2
	}
	if *out == "" {
		*out = filepath.Join("out", time.Now().Format("20060102-150405"))
	}
	fail := func(err error) int { fmt.Fprintln(stderr, "inventory:", err); return 2 }
	commit := "not checked"
	if !*noCommit {
		c, err := report.CheckoutCommit(*perimeter)
		if err != nil {
			return fail(err)
		}
		commit = c
	}
	// The preset operations come from the checkout under test, the same source as each preset's
	// format_suffixes and trailing_slash (FR-014; tasks.md T047).
	cat, err := checkoutCatalog(*perimeter)
	if err != nil {
		return fail(err)
	}
	sourcesJSON, lockJSON, err := readLock(*perimeter)
	if err != nil {
		return fail(err)
	}
	httpPresets := map[string]bool{}
	ops := map[string][]oracle.Op{}
	for _, p := range cat.Presets {
		httpPresets[p.Name] = true
		for _, op := range p.Operations {
			if op.Kind != "websocket" {
				ops[p.Name] = append(ops[p.Name], op)
			}
		}
	}
	set, err := inventory.PresetSet(sourcesJSON, lockJSON, httpPresets)
	if err != nil {
		return fail(err)
	}
	var manifest inventory.Manifest
	if raw, err := os.ReadFile(filepath.Join(*specsDir, "manifest.json")); err == nil {
		if err := json.Unmarshal(raw, &manifest); err != nil {
			return fail(err)
		}
	}
	stored := map[string]inventory.ManifestEntry{}
	for _, e := range manifest.Entries {
		stored[e.URL] = e
	}
	names := make([]string, 0, len(set))
	for n := range set {
		names = append(names, n)
	}
	sort.Strings(names)
	type result struct {
		preset, status, note string
		vendor                int
		missing               []string
	}
	var results []result
	notRun := 0
	for _, name := range names {
		var flags presetHTTPFlags
		if raw, err := os.ReadFile(filepath.Join(*perimeter, "connector/catalog/presets", name+".json")); err == nil {
			json.Unmarshal(raw, &flags)
		}
		var suffixes []string
		slash := false
		if flags.HTTP != nil {
			suffixes, slash = flags.HTTP.FormatSuffixes, flags.HTTP.TrailingSlash
		}
		var vendor []inventory.SpecOp
		var notes []string
		parsed := 0
		for _, ls := range set[name] {
			e, ok := stored[ls.Lock.URL]
			if !ok || e.Status == "fetch_failed" {
				notes = append(notes, "no stored copy of "+ls.Spec.LockKey())
				continue
			}
			data, err := os.ReadFile(filepath.Join(*specsDir, e.StoredSHA256))
			if err != nil {
				notes = append(notes, "stored copy unreadable: "+ls.Spec.URL)
				continue
			}
			if e.Status == "differs_from_lock" {
				notes = append(notes, fmt.Sprintf("stored copy differs from the lock: %s (locked %s, stored %s)", ls.Lock.URL, e.LockedSHA256, e.StoredSHA256))
			}
			specOps, err := inventory.ParseSpec(ls.Spec.Format, data, ls.Spec)
			if errors.Is(err, inventory.ErrNotComparable) {
				notes = append(notes, ls.Spec.Format+" spec not comparable by method and path: "+ls.Spec.URL)
				continue
			}
			if err != nil {
				notes = append(notes, "parse error in "+ls.Spec.URL+": "+err.Error())
				continue
			}
			parsed++
			vendor = append(vendor, specOps...)
		}
		r := result{preset: name, note: strings.Join(notes, "; ")}
		if parsed == 0 {
			r.status = "not_run"
			notRun++
		} else {
			r.status = "compared"
			r.vendor = len(vendor)
			r.missing = inventory.Compare(vendor, ops[name], suffixes, slash)
		}
		results = append(results, r)
	}
	effects := inventory.ReadOnlyChangeOps(cat)
	direct := inventory.DirectCount(cat)
	var b strings.Builder
	fmt.Fprintf(&b, "# Vendor inventory\n\n")
	fmt.Fprintf(&b, "- Expectations commit: %s\n- Perimeter commit: %s\n", oracle.PinnedCommit, commit)
	if commit != "not checked" {
		fmt.Fprintf(&b, "- Commit mismatch: %v\n", report.CommitMismatch(commit))
	}
	fmt.Fprintf(&b, "- Presets with a locked source: %d (FR-014 set: HTTP operations and at least one locked source, comma-separated preset values split; F-G5-02 counted 180 without splitting)\n", len(results))
	fmt.Fprintf(&b, "- Compared: %d; not_run: %d\n", len(results)-notRun, notRun)
	statusCount := map[string]int{}
	for _, e := range manifest.Entries {
		statusCount[e.Status]++
	}
	fmt.Fprintf(&b, "- Stored copies (manifest): %d; matches_lock %d, differs_from_lock %d, fetch_failed %d\n\n",
		len(manifest.Entries), statusCount["matches_lock"], statusCount["differs_from_lock"], statusCount["fetch_failed"])
	fmt.Fprintf(&b, "| Preset | Status | Vendor operations | Without a preset operation | Notes |\n|---|---|---|---|---|\n")
	for _, r := range results {
		fmt.Fprintf(&b, "| %s | %s | %d | %d | %s |\n", r.preset, r.status, r.vendor, len(r.missing), strings.ReplaceAll(r.note, "|", "/"))
	}
	fmt.Fprintf(&b, "\n## Vendor operations with no preset operation (FR-014)\n")
	for _, r := range results {
		if len(r.missing) == 0 {
			continue
		}
		fmt.Fprintf(&b, "\n### %s (%d)\n\n", r.preset, len(r.missing))
		for _, m := range r.missing {
			fmt.Fprintf(&b, "- %s\n", m)
		}
	}
	fmt.Fprintf(&b, "\n## Read-only-method operations with a change effect (FR-015)\n\n")
	match := "pass"
	if direct != len(effects) {
		match = "fail"
	}
	fmt.Fprintf(&b, "- Listed: %d; direct count: %d; SC-016: %s\n\n", len(effects), direct, match)
	for _, e := range effects {
		fmt.Fprintf(&b, "- %s\n", e)
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return fail(err)
	}
	if err := os.WriteFile(filepath.Join(*out, "inventory.md"), []byte(b.String()), 0o644); err != nil {
		return fail(err)
	}
	fmt.Fprintf(stdout, "wrote %s: %d presets, %d compared, %d not_run\n", filepath.Join(*out, "inventory.md"), len(results), len(results)-notRun, notRun)
	if notRun > 0 || match == "fail" {
		return 1
	}
	return 0
}
