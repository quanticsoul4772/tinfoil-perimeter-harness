package report

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// RunInfo is the header information of a run (data-model.md Run).
type RunInfo struct {
	ExpectationsCommit string
	PerimeterCommit    string
	Groups             string
	Started            time.Time
	CPUCount           int
	Header             []string // extra header lines, for example the SC-002 counts
}

// Writer writes results.jsonl and summary.md into a run's output directory.
type Writer struct {
	dir     string
	schema  *Schema
	run     RunInfo
	secrets []string
	// Detect reports whether data contains secret. The default is a plain substring check;
	// the CLI sets the encoded-form detector from package e2e (FR-008).
	Detect func(secret string, data []byte) bool
	file   *os.File
	buf    *bufio.Writer
	Tally  Tally
}

// NewWriter creates results.jsonl in dir. secrets are the run's synthetic credential values; a
// record that contains one is refused (FR-019).
func NewWriter(dir string, schema *Schema, run RunInfo, secrets []string) (*Writer, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	f, err := os.Create(filepath.Join(dir, "results.jsonl"))
	if err != nil {
		return nil, err
	}
	return &Writer{dir: dir, schema: schema, run: run, secrets: secrets, file: f, buf: bufio.NewWriter(f),
		Detect: func(s string, d []byte) bool { return strings.Contains(string(d), s) }}, nil
}

// AddHeader adds a line to the summary header.
func (w *Writer) AddHeader(line string) { w.run.Header = append(w.run.Header, line) }

// Add validates one record and appends it.
func (w *Writer) Add(r Record) error {
	if err := r.Check(); err != nil {
		return fmt.Errorf("record %s/%s %s: %w", r.Preset, r.OperationID, r.FindingID, err)
	}
	line, err := json.Marshal(r)
	if err != nil {
		return err
	}
	for _, s := range w.secrets {
		if s != "" && w.Detect(s, line) {
			return fmt.Errorf("record %s/%s %s contains a credential value", r.Preset, r.OperationID, r.FindingID)
		}
	}
	var decoded map[string]any
	if err := json.Unmarshal(line, &decoded); err != nil {
		return err
	}
	if err := w.schema.Validate(decoded); err != nil {
		return fmt.Errorf("record %s/%s %s: %w", r.Preset, r.OperationID, r.FindingID, err)
	}
	if _, err := w.buf.Write(append(line, '\n')); err != nil {
		return err
	}
	w.Tally.Count(r)
	return nil
}

// Close flushes results.jsonl and writes summary.md.
func (w *Writer) Close() error {
	if err := w.buf.Flush(); err != nil {
		return err
	}
	if err := w.file.Close(); err != nil {
		return err
	}
	summary := w.summary(time.Now())
	for _, s := range w.secrets {
		if s != "" && w.Detect(s, []byte(summary)) {
			return fmt.Errorf("summary would contain a credential value")
		}
	}
	return os.WriteFile(filepath.Join(w.dir, "summary.md"), []byte(summary), 0o644)
}

func (w *Writer) summary(finished time.Time) string {
	var b strings.Builder
	mismatch := "no"
	if CommitMismatch(w.run.PerimeterCommit) {
		mismatch = "yes"
	}
	fmt.Fprintf(&b, "# Perimeter fail-closed harness: summary\n\n")
	fmt.Fprintf(&b, "- Expectations commit: %s\n", w.run.ExpectationsCommit)
	fmt.Fprintf(&b, "- Perimeter commit: %s\n", w.run.PerimeterCommit)
	fmt.Fprintf(&b, "- Commit mismatch: %s\n", mismatch)
	fmt.Fprintf(&b, "- Groups run: %s\n", w.run.Groups)
	if !w.run.Started.IsZero() {
		fmt.Fprintf(&b, "- Duration: %s (from run start to this summary)\n", finished.Sub(w.run.Started).Round(time.Millisecond))
	}
	if w.run.CPUCount > 0 {
		fmt.Fprintf(&b, "- CPU count: %d\n", w.run.CPUCount)
	}
	for _, h := range w.run.Header {
		fmt.Fprintf(&b, "- %s\n", h)
	}
	t := w.Tally
	fmt.Fprintf(&b, "- Totals: pass %d, fail %d, reported %d, not_run %d\n", t.Total[Pass], t.Total[Fail], t.Total[Reported], t.Total[NotRun])
	fmt.Fprintf(&b, "- Exit status: %d\n\n", t.ExitStatus())
	fmt.Fprintf(&b, "| Finding | Total | pass | fail | reported | not_run |\n|---|---|---|---|---|---|\n")
	ids := make([]string, 0, len(t.ByFinding))
	for id := range t.ByFinding {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		c := t.ByFinding[id]
		fmt.Fprintf(&b, "| %s | %d | %d | %d | %d | %d |\n", id, c[Pass]+c[Fail]+c[Reported]+c[NotRun], c[Pass], c[Fail], c[Reported], c[NotRun])
	}
	return b.String()
}
