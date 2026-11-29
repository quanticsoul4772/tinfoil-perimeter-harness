package argcheck

import (
	"strings"
	"testing"
)

// TestMemberFieldReaderText: a strings.Reader member is found by its own content, not a fixed word (decisions.md
// D-IM-20), and reading it for the check leaves the reader whole.
func TestMemberFieldReaderText(t *testing.T) {
	r := strings.NewReader("harness-Body-v")
	if got := MemberField("Body", r).Member; got != "harness-Body-v" {
		t.Errorf("Member = %q, want %q", got, "harness-Body-v")
	}
	if r.Len() != len("harness-Body-v") {
		t.Errorf("reader consumed: %d bytes left", r.Len())
	}
}

// TestContainsValue: a value counts only when the characters around it are not letters or digits (decisions.md
// D-IM-20), so "en" is not found inside "Document" while it is found as a path segment, query value or JSON string.
func TestContainsValue(t *testing.T) {
	for _, c := range []struct {
		in, v string
		want  bool
	}{
		{"harness-DocumentClassifierName-v", "en", false},
		{"harness-SSHPublicKeyId-v", "SSH", false},
		{"/v1/en/x", "en", true},
		{"a=1&LanguageCode=en", "en", true},
		{`{"LanguageCode":"en"}`, "en", true},
		{"en", "en", true},
		{"Content-Length: 104", "1", false},
		{"/b/harness-Key-v?x=harness-KeyId-v", "harness-Key-v", true},
		{"/b/harness-KeyId-v", "harness-Key-v", false},
		{"x", "", false},
	} {
		if got := ContainsValue(c.in, c.v); got != c.want {
			t.Errorf("ContainsValue(%q, %q) = %v, want %v", c.in, c.v, got, c.want)
		}
	}
}
