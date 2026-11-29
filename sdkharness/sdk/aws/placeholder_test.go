package awscalls

import (
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"perimeter-failclosed/sdkharness/sdk/argcheck"
)

// placeholderText is the text a required member's value is found by when its name is not in the request: a string,
// the first element of a string list, a map key, or the content of a strings.Reader.
func placeholderText(v any) (string, bool) {
	if r, ok := v.(*strings.Reader); ok {
		b := make([]byte, r.Size())
		n, _ := r.ReadAt(b, 0)
		return string(b[:n]), true
	}
	rv := reflect.ValueOf(v)
	for rv.IsValid() && rv.Kind() == reflect.Pointer && !rv.IsNil() {
		rv = rv.Elem()
	}
	switch {
	case !rv.IsValid():
		return "", false
	case rv.Kind() == reflect.String:
		return rv.String(), true
	case rv.Kind() == reflect.Slice && rv.Len() > 0 && rv.Index(0).Kind() == reflect.String:
		return rv.Index(0).String(), true
	case rv.Kind() == reflect.Map && rv.Type().Key().Kind() == reflect.String:
		keys := rv.MapKeys()
		sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
		if len(keys) > 0 {
			return keys[0].String(), true
		}
	}
	return "", false
}

// TestStringPlaceholdersDistinct: within one call, no required member's string placeholder is found (argcheck.ContainsValue) in another's,
// so the value-text match in argcheck finds each member by its own value (decisions.md D-IM-20).
func TestStringPlaceholdersDistinct(t *testing.T) {
	var bad []string
	for k, e := range calls {
		type m struct{ name, text string }
		var ms []m
		for _, a := range e.required {
			if s, ok := placeholderText(a.Value); ok {
				ms = append(ms, m{a.Name, s})
			}
		}
		for i := range ms {
			for j := range ms {
				if i != j && argcheck.ContainsValue(ms[j].text, ms[i].text) {
					bad = append(bad, fmt.Sprintf("%s: %s %q is contained in %s %q", k, ms[i].name, ms[i].text, ms[j].name, ms[j].text))
				}
			}
		}
	}
	sort.Strings(bad)
	if len(bad) > 0 {
		t.Errorf("%d member pairs share placeholder text:\n%s", len(bad), strings.Join(bad, "\n"))
	}
}
