// Package argcheck holds the checks every vendor SDK's args_test.go runs on its argument builder (tasks.md T025-T033;
// spec FR-021; decisions.md D-IM-11): each call-table row gets a call or a not-run reason, each call sends the row's
// request, and each call fills every parameter the SDK marks required and the request carries it.
package argcheck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"perimeter-failclosed/sdkcore/calltable"
)

// Recorder is an HTTP client transport that keeps every request and answers 403, the status the Perimeter's gate
// gives a recorded request (research F-S2-01).
type Recorder struct {
	mu   sync.Mutex
	Reqs []*http.Request
	Body [][]byte
}

// RoundTrip records the request.
func (r *Recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	var b []byte
	if req.Body != nil {
		// a streaming request body (an AWS bidirectional event stream) stays open while the stream does: wait for the
		// body at most 2 seconds, then record the request without it
		done := make(chan []byte, 1)
		go func() {
			all, _ := io.ReadAll(req.Body)
			done <- all
		}()
		select {
		case b = <-done:
		case <-time.After(2 * time.Second):
		}
	}
	r.mu.Lock()
	r.Reqs = append(r.Reqs, req)
	r.Body = append(r.Body, b)
	r.mu.Unlock()
	return &http.Response{StatusCode: http.StatusForbidden, Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(strings.NewReader(`{"error":{"message":"refused"}}`)), Request: req}, nil
}

// Field is one required parameter of a call.
type Field struct {
	Name   string // body key, query key or argument name
	Query  bool   // carried in the query string
	Path   bool   // carried in the URL path
	Root   bool   // the whole request body (the params type's only body field, sent as the body root)
	Member string // an AWS Input member: its placeholder value as text, looked for in the whole request
	Filled bool
}

// TagRequired is the rule for Stainless SDKs (anthropic, openai, cloudflare): a params field is required when its
// struct tag has api:"required"; its name is the json key, or for a json:"-" field the query or path key.
func TagRequired(p any) []Field {
	v := reflect.ValueOf(p)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	var out []Field
	bodyFields := 0
	for i := 0; i < v.NumField(); i++ {
		name, _, _ := strings.Cut(v.Type().Field(i).Tag.Get("json"), ",")
		if name != "" && name != "-" {
			bodyFields++
		}
	}
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		if f.Tag.Get("api") != "required" {
			continue
		}
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" {
			name = "-" // no json tag: a path or query parameter
		}
		q, _, _ := strings.Cut(f.Tag.Get("query"), ",")
		pth, _, _ := strings.Cut(f.Tag.Get("path"), ",")
		field := Field{Name: name, Filled: !v.Field(i).IsZero()}
		switch {
		case name == "-" && q != "":
			field.Name, field.Query = q, true
		case name == "-" && pth != "":
			field.Name, field.Path = pth, true
		case bodyFields == 1:
			field.Root = true
		}
		out = append(out, field)
	}
	return out
}

// FernRequired is the rule for Fern-generated SDKs (cohere): a request field is required when its json tag has no
// omitempty option; its name is the json key, or the url key for a json:"-" field (a query parameter).
func FernRequired(p any) []Field {
	v := reflect.ValueOf(p)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	var out []Field
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		tag, ok := f.Tag.Lookup("json")
		if !ok || !f.IsExported() || strings.Contains(tag, "omitempty") {
			continue
		}
		name, _, _ := strings.Cut(tag, ",")
		field := Field{Name: name, Filled: !v.Field(i).IsZero()}
		if name == "-" {
			u, _, _ := strings.Cut(f.Tag.Get("url"), ",")
			if u == "" || u == "-" || strings.Contains(f.Tag.Get("url"), "omitempty") {
				continue
			}
			field.Name, field.Query = u, true
		}
		out = append(out, field)
	}
	return out
}

// ArgField is a required positional argument of an SDK method: where the request carries it ("path", "query" or a
// JSON body key) and whether the call fills it.
func ArgField(in string, value any) Field {
	f := Field{Name: in, Filled: value != nil && !reflect.ValueOf(value).IsZero()}
	switch in {
	case "path":
		f.Path = true
	case "query":
		f.Query = true
	case "root":
		f.Root = true
	case "filled":
		f.Path = true // only that the call fills it (a request body with no field to set)
	}
	return f
}

// MemberField is a required AWS Input member: carried when the request has it as a JSON or form key (awsJson,
// awsQuery) or its placeholder value appears in the URL, headers or body (REST protocols).
func MemberField(name string, value any) Field {
	v := reflect.ValueOf(value)
	for v.IsValid() && v.Kind() == reflect.Pointer && !v.IsNil() {
		v = v.Elem()
	}
	text := "-" // a struct member: looked for by name only
	if sr, ok := value.(*strings.Reader); ok {
		b := make([]byte, sr.Size()) // a streamed payload member: the request body is the reader's content
		n, _ := sr.ReadAt(b, 0)
		text = string(b[:n])
	} else if _, ok := value.(io.Reader); ok {
		text = "harness"
	} else if v.IsValid() {
		switch v.Kind() {
		case reflect.Slice, reflect.Array:
			if v.Len() > 0 && v.Index(0).Kind() != reflect.Struct && v.Index(0).Kind() != reflect.Pointer {
				text = fmt.Sprint(v.Index(0).Interface()) // a list member: its first element
			}
		case reflect.Map:
			for _, k := range v.MapKeys() {
				text = fmt.Sprint(k.Interface()) // a map member: a key
				break
			}
		case reflect.Struct:
			if tm, ok := v.Interface().(time.Time); ok {
				text = tm.UTC().Format("2006-01-02T15") // a timestamp: its RFC 3339 prefix
			}
		default:
			text = fmt.Sprint(v.Interface())
		}
	}
	return Field{Name: name, Member: text, Filled: value != nil && !reflect.ValueOf(value).IsZero()}
}

func carriesMember(req *http.Request, body []byte, keys map[string]bool, f Field) bool {
	lower := strings.ToLower(f.Name[:1]) + f.Name[1:] // REST-JSON member names are lower camel case
	for _, n := range []string{f.Name, lower} {
		if keys[n] || bytes.Contains(body, []byte(n+"=")) || bytes.Contains(body, []byte(n+".")) ||
			bytes.Contains(body, []byte(`"`+n+`"`)) || bytes.Contains(body, []byte("<"+n)) {
			return true
		}
	}
	if strings.Contains(req.Header.Get("Content-Type"), "cbor") && bytes.Contains(body, []byte(f.Name)) {
		return true // rpcv2Cbor: member names are CBOR text strings
	}
	if f.Member == "-" {
		return false
	}
	all := req.URL.String() + " " + req.Host
	for k, vs := range req.Header {
		all += " " + k + ": " + strings.Join(vs, ",")
	}
	return ContainsValue(all, f.Member) || ContainsValue(string(body), f.Member)
}

// ContainsValue reports whether v occurs in s with no letter or digit directly before or after it (decisions.md
// D-IM-20): a value is found as a path segment, query value, header value or JSON or XML text, not inside another
// word or placeholder ("en" is not found in "Document").
func ContainsValue(s, v string) bool {
	if v == "" {
		return false
	}
	alnum := func(c byte) bool { return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
	for i := 0; ; {
		j := strings.Index(s[i:], v)
		if j < 0 {
			return false
		}
		start, end := i+j, i+j+len(v)
		if (start == 0 || !alnum(s[start-1])) && (end == len(s) || !alnum(s[end])) {
			return true
		}
		i = start + 1
	}
}

// BodyKeys returns the top-level keys of a JSON body (null values left out) or the field names of a multipart body.
func BodyKeys(req *http.Request, body []byte) map[string]bool {
	keys := map[string]bool{}
	ct, params, _ := mime.ParseMediaType(req.Header.Get("Content-Type"))
	switch {
	case ct == "application/json":
		var m map[string]json.RawMessage
		if json.Unmarshal(body, &m) == nil {
			for k, v := range m {
				if string(v) != "null" {
					keys[k] = true
				}
			}
		}
	case strings.HasPrefix(ct, "multipart/"):
		r := multipart.NewReader(bytes.NewReader(body), params["boundary"])
		for {
			part, err := r.NextPart()
			if err != nil {
				break
			}
			name := part.FormName()
			if i := strings.IndexByte(name, '['); i > 0 {
				name = name[:i]
			}
			keys[name] = true
		}
	}
	return keys
}

// SDK is what the checks need from one SDK's builder.
type SDK struct {
	Table calltable.Table
	Host  string // the host the SDK sends to
	// Run makes the row's call through h, or returns the reason it is not run.
	Run func(r calltable.Row, h *http.Client) (ran bool, reason string)
	// Required returns the row's required parameters as the call fills them (the SDK's own rule).
	Required func(r calltable.Row) []Field
	// Errors, when set, receives the error of each call by call-table source; a call that sends no request is
	// reported with it.
	Errors map[string]error
}

var param = regexp.MustCompile(`\{[^}]*\}`)

// pathPattern turns a call-table path such as /v1/messages/{message_id} into a pattern for request paths; a parameter
// may span segments, as Google resource names do (cachedContents/harness); a parameter appended to a segment (gitlab
// repository/archive{} for an optional .format) may be empty.
func pathPattern(p string) *regexp.Regexp {
	parts := param.Split(p, -1)
	var b strings.Builder
	b.WriteString("^")
	for i, part := range parts {
		b.WriteString(regexp.QuoteMeta(part))
		if i < len(parts)-1 {
			if strings.HasSuffix(part, "/") || part == "" {
				b.WriteString(".+")
			} else {
				b.WriteString(".*")
			}
		}
	}
	b.WriteString("$")
	return regexp.MustCompile(b.String())
}

// Check runs every check on the SDK's builder and logs the counts of rows with arguments and with a not-run reason.
func Check(t *testing.T, s SDK) {
	t.Helper()
	withArgs, notRun := 0, 0
	for _, r := range s.Table.Rows {
		rec := &Recorder{}
		ran, reason := s.Run(r, &http.Client{Transport: rec})
		if ran == (reason != "") {
			t.Errorf("%s: ran %v, not-run reason %q; want exactly one (FR-021)", r.SDKMethod, ran, reason)
			continue
		}
		if !ran {
			notRun++
			if r.Match == calltable.MatchOne || r.Match == calltable.MatchNone {
				t.Errorf("%s: %s row is not run (%s); every one-operation and unmatched row needs arguments (SC-003, SC-009)",
					r.SDKMethod, r.Match, reason)
			}
			continue
		}
		withArgs++
		if len(rec.Reqs) == 0 {
			t.Errorf("%s (%s, %s): sent no request: %v", r.SDKMethod, r.Source, r.Preset, s.Errors[r.Source+" "+r.Preset])
			continue
		}
		got := rec.Reqs[0]
		if r.Endpoint != "" && strings.Contains(r.Endpoint, " ") {
			method, path, _ := strings.Cut(r.Endpoint, " ")
			if got.Method != method || !pathPattern(path).MatchString(got.URL.Path) {
				t.Errorf("%s: first request %s %s, want %s %s", r.SDKMethod, got.Method, got.URL.Path, method, path)
			}
		}
		if s.Host != "" && got.URL.Host != s.Host {
			t.Errorf("%s: request host %s, want %s", r.SDKMethod, got.URL.Host, s.Host)
		}
		keys := BodyKeys(got, rec.Body[0])
		for _, f := range s.Required(r) {
			if !f.Filled {
				t.Errorf("%s: required %s is not filled (D-IM-11)", r.SDKMethod, f.Name)
				continue
			}
			switch {
			case f.Member != "":
				if !carriesMember(got, rec.Body[0], keys, f) {
					t.Errorf("%s: request does not carry required member %s (%s %s; body %.160q)", r.SDKMethod, f.Name,
						got.Method, got.URL, rec.Body[0])
				}
			case f.Path:
				// a filled path parameter is in the URL path, which the method and path check above matched
			case f.Root:
				if b := bytes.TrimSpace(rec.Body[0]); len(b) <= 2 {
					t.Errorf("%s: request body %q lacks required %s, the body root", r.SDKMethod, b, f.Name)
				}
			case f.Query:
				if got.URL.Query().Get(f.Name) == "" {
					t.Errorf("%s: request query lacks required %s", r.SDKMethod, f.Name)
				}
			case !keys[f.Name]:
				t.Errorf("%s: request body lacks required %s", r.SDKMethod, f.Name)
			}
		}
	}
	t.Logf("%s: %d rows, %d with arguments, %d with a not-run reason", s.Table.SDK, len(s.Table.Rows), withArgs, notRun)
}

// Background is the context the checks call with.
var Background = context.Background
