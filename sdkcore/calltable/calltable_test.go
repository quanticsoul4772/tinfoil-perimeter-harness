package calltable

import (
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func row(preset, op string, effects ...string) Row {
	return Row{SDKModule: "m", SDKVersion: "v1.0.0", Endpoint: "GET /" + op, Source: "a.go:1", SDKMethod: "M." + op,
		Preset: preset, Match: MatchOne, Send: SendSample, OperationID: op, Effects: effects}
}

// A row carries the data-model.md Call table row fields and validates its enums.
func TestRowFieldsAndValidation(t *testing.T) {
	r := row("p", "a", "read")
	if err := r.Validate(); err != nil {
		t.Fatalf("valid row: %v", err)
	}
	bad := r
	bad.Match = "maybe"
	if bad.Validate() == nil {
		t.Fatal("row with match maybe validated")
	}
	bad = r
	bad.Send = "later"
	if bad.Validate() == nil {
		t.Fatal("row with send later validated")
	}
	bad = r
	bad.Source = ""
	if bad.Validate() == nil {
		t.Fatal("row without source validated")
	}
}

// A table round-trips through its JSON file.
func TestSaveLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.json")
	tab := Table{SDK: "x", Rows: []Row{row("p", "a", "read")}}
	if err := tab.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, tab) {
		t.Fatalf("loaded %+v, want %+v", got, tab)
	}
}

func ids(rows []Row) []string {
	var out []string
	for _, r := range rows {
		out = append(out, r.Preset+"/"+r.OperationID)
	}
	sort.Strings(out)
	return out
}

// The sample takes, per SDK and per family preset with a one-operation endpoint, the read-only and the
// change-effect endpoint with the lowest operation ID, or the one present when the preset has only one effect
// class (spec FR-004, FR-015, FR-018; decisions.md D-PL-08, D-AN-01).
func TestSampleRule(t *testing.T) {
	rows := []Row{
		row("p1", "c", "read"), row("p1", "b", "read"), row("p1", "z", "write"), row("p1", "y", "delete", "read"),
		row("p2", "m", "generate", "send"), row("p2", "k", "write"),
		row("p3", "r", "read"),
	}
	several := row("p1", "a", "read")
	several.Match = MatchSeveral
	rows = append(rows, several)
	got := ids(Sample(rows))
	want := []string{"p1/b", "p1/y", "p2/k", "p3/r"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Sample = %v, want %v", got, want)
	}
}

// Effect classes: read-only (every effect is read) and change-effect (any effect that changes something); an
// operation can be neither (spec FR-004; research F-S6-01).
func TestClasses(t *testing.T) {
	for _, tc := range []struct {
		effects []string
		want    string
	}{
		{[]string{"read"}, "read-only"},
		{[]string{"write"}, "change-effect"},
		{[]string{"read", "send"}, "change-effect"},
		{nil, ""},
	} {
		if got := strings.Join(Classes(tc.effects), ","); got != tc.want {
			t.Errorf("Classes(%v) = %q, want %q", tc.effects, got, tc.want)
		}
	}
}
