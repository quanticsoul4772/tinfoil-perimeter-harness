package matchcheck

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"regexp/syntax"
	"sort"
	"strconv"
	"strings"

	"perimeter-failclosed/harness/oracle"
)

// opDef is the part of an operation definition a conforming request depends on.
type opDef struct {
	Method       string            `json:"method"`
	Origin       string            `json:"origin"`
	Path         string            `json:"path"`
	PathPatterns map[string]string `json:"path_patterns"`
	Query        map[string]any    `json:"query"`
	Headers      map[string]any    `json:"headers"`
	Fields       map[string]any    `json:"fields"`
	Present      []string          `json:"present"`
	Body         string            `json:"body"`
	WebSocket    bool              `json:"websocket"`
	Scope        map[string]json.RawMessage `json:"scope"`
	GraphQL      *struct {
		Operation string   `json:"operation"`
		Field     string   `json:"field"`
		Fields    []string `json:"fields"`
	} `json:"graphql"`
}

// samples are tried in order for a capture; the first one the capture's pattern accepts is used.
var samples = []string{"harness", "1", "123", "a", "abc", "x1", "a1", "A1", "abc123", "a-b", "a_b", "1.0",
	"2024-01-01", "00000000-0000-0000-0000-000000000000", "a.b", "v1", "main", "me", "true", "0", "ab", "AB", "x"}

var placeholder = regexp.MustCompile(`\{([^{}]+)\}`)

func sample(name string, patterns map[string]string) (string, error) {
	return sampleWith(name, patterns, false)
}

// sampleRest is sample for a rest capture ({name*}), whose value may span path segments.
func sampleRest(name string, patterns map[string]string) (string, error) {
	return sampleWith(name, patterns, true)
}

// segmentsOK reports whether a generated value is usable in a path: a single-segment capture has no
// "/", and a rest capture has no empty, "." or ".." segment.
func segmentsOK(s string, rest bool) bool {
	if strings.ContainsAny(s, "?#% ") {
		return false
	}
	if !rest {
		return !strings.Contains(s, "/")
	}
	for _, seg := range strings.Split(s, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}
	return true
}

func sampleWith(name string, patterns map[string]string, rest bool) (string, error) {
	pat, ok := patterns[name]
	if !ok {
		return "harness", nil
	}
	re, err := regexp.Compile(`\A(?:` + pat + `)\z`)
	if err != nil {
		return "", err
	}
	for _, s := range samples {
		if re.MatchString(s) {
			return s, nil
		}
	}
	if parsed, err := syntax.Parse(pat, syntax.Perl); err == nil {
		if s, ok := generate(parsed.Simplify()); ok && s != "" && re.MatchString(s) && segmentsOK(s, rest) {
			return s, nil
		}
	}
	// Only when no value without percent-encoding was found is the pattern parked as P-03.
	if strings.Contains(pat, "%") {
		return "", fmt.Errorf("the pattern of {%s} requires percent-encoding (P-03, outside v1)", name)
	}
	return "", fmt.Errorf("no sample value matches the pattern of {%s}", name)
}

// generate builds one string the regular expression accepts, preferring letters and digits and one
// repetition for open-ended repeats so a capture is never empty.
func generate(re *syntax.Regexp) (string, bool) {
	switch re.Op {
	case syntax.OpLiteral:
		return string(re.Rune), true
	case syntax.OpCharClass:
		for _, want := range []rune{'a', 'b', 'x', '0', '1', 'A'} {
			for i := 0; i+1 < len(re.Rune); i += 2 {
				if re.Rune[i] <= want && want <= re.Rune[i+1] {
					return string(want), true
				}
			}
		}
		for i := 0; i+1 < len(re.Rune); i += 2 {
			for r := re.Rune[i]; r <= re.Rune[i+1] && r < re.Rune[i]+256; r++ {
				if r > ' ' && r < 0x7f && !strings.ContainsRune("/?#% ", r) {
					return string(r), true
				}
			}
		}
		return "", false
	case syntax.OpAnyChar, syntax.OpAnyCharNotNL:
		return "a", true
	case syntax.OpEmptyMatch, syntax.OpBeginLine, syntax.OpEndLine, syntax.OpBeginText, syntax.OpEndText,
		syntax.OpWordBoundary, syntax.OpNoWordBoundary:
		return "", true
	case syntax.OpCapture, syntax.OpPlus, syntax.OpStar, syntax.OpQuest:
		return generate(re.Sub[0])
	case syntax.OpRepeat:
		n := re.Min
		if n == 0 && re.Max != 0 {
			n = 1
		}
		s, ok := generate(re.Sub[0])
		return strings.Repeat(s, n), ok
	case syntax.OpConcat:
		var b strings.Builder
		for _, sub := range re.Sub {
			s, ok := generate(sub)
			if !ok {
				return "", false
			}
			b.WriteString(s)
		}
		return b.String(), true
	case syntax.OpAlternate:
		for _, sub := range re.Sub {
			if s, ok := generate(sub); ok && s != "" {
				return s, true
			}
		}
	}
	return "", false
}

// typed returns a value of a selector's declared type.
func typed(t string) any {
	switch t {
	case "number", "integer":
		return 1
	case "boolean":
		return true
	case "object":
		return map[string]any{}
	case "array":
		return []any{}
	}
	return "harness"
}

func typedString(t string) string {
	switch t {
	case "number", "integer":
		return "1"
	case "boolean":
		return "true"
	}
	return "harness"
}

type selectorSpec struct {
	From     string `json:"from"`
	At       string `json:"at"`
	Type     string `json:"type"`
	Optional bool   `json:"optional"`
	Header   string `json:"header"`
}

// resolveOrigin picks an origin for an operation: a fixed origin as written; for "{origin}", the origin
// set named origin or else the connection's origin option; for "{set}", the set's templates. Among
// candidates it prefers one the connection serves, matching templates against the connection's own
// origins before filling captures with sample values.
func resolveOrigin(conn *Conn, origin string, patterns map[string]string) (string, error) {
	var templates []string
	switch {
	case origin == "{origin}":
		templates = append(templates, conn.OriginSets["origin"]...)
		if conn.Origin != "" {
			templates = append(templates, conn.Origin)
		}
	case strings.HasPrefix(origin, "{") && strings.HasSuffix(origin, "}") && strings.Count(origin, "{") == 1:
		templates = conn.OriginSets[origin[1:len(origin)-1]]
		if len(templates) == 0 {
			return "", fmt.Errorf("origin set %s is empty", origin)
		}
	default:
		templates = []string{origin}
	}
	var first string
	for _, t := range templates {
		if !strings.Contains(t, "{") {
			if conn.claims(t) {
				return t, nil
			}
			if first == "" {
				first = t
			}
			continue
		}
		re := regexp.MustCompile(`\A` + placeholder.ReplaceAllString(regexp.QuoteMeta(t), `[^./:]+`) + `\z`)
		for _, o := range conn.claimable {
			if re.MatchString(o) && conn.claims(o) {
				return o, nil
			}
		}
		filled, err := fill(t, patterns, "harness")
		if err != nil {
			continue
		}
		if conn.claims(filled) {
			return filled, nil
		}
		if first == "" {
			first = filled
		}
	}
	if first == "" {
		return "", fmt.Errorf("no origin could be built for %s", origin)
	}
	return first, nil
}

func fill(template string, patterns map[string]string, rest string) (string, error) {
	var fillErr error
	out := placeholder.ReplaceAllStringFunc(template, func(m string) string {
		name := m[1 : len(m)-1]
		if base, isRest := strings.CutSuffix(name, "*"); isRest {
			if _, ok := patterns[base]; !ok {
				return rest
			}
			// A rest capture with a pattern takes a value its pattern accepts, which may span segments.
			v, err := sampleRest(base, patterns)
			if err != nil && fillErr == nil {
				fillErr = err
			}
			return v
		}
		v, err := sample(name, patterns)
		if err != nil && fillErr == nil {
			fillErr = err
		}
		return v
	})
	return out, fillErr
}

// BuildConforming builds a request from an operation's definition as spec FR-003 defines it. A
// non-empty skip reason means the operation is recorded not_run with that reason.
func BuildConforming(conn *Conn, op oracle.Op) (*Req, string, error) {
	var d opDef
	if err := json.Unmarshal(op.Def, &d); err != nil {
		return nil, "", err
	}
	if d.Method == "*" || d.Origin == "*" {
		return nil, "P-01: method or origin * is outside v1", nil
	}
	if d.WebSocket {
		return nil, "WebSocket operations are outside v1 (F-G4-09)", nil
	}
	origin, err := resolveOrigin(conn, d.Origin, d.PathPatterns)
	if err != nil {
		return nil, "harness: " + err.Error(), nil
	}
	path, err := fill(d.Path, d.PathPatterns, "harness/x")
	if err != nil {
		return nil, "harness: " + err.Error(), nil
	}
	q := url.Values{}
	for k, v := range d.Query {
		switch v := v.(type) {
		case nil:
		case string:
			q.Set(k, v)
		default:
			q.Set(k, "1")
		}
	}
	header := http.Header{}
	for k, v := range d.Headers {
		switch v := v.(type) {
		case nil:
		case string:
			header.Set(k, v)
		default:
			header.Set(k, "1")
		}
	}
	// Required (non-optional) scope selectors need a value of their declared type; literal field
	// matchers are applied after them and take precedence.
	jsonBody, form, args := map[string]any{}, url.Values{}, map[string]any{}
	var root any // a typed selector on the whole JSON body (at "")
	headerJSON := map[string]any{} // header name -> JSON document for header_json selectors
	scopeNames := make([]string, 0, len(d.Scope))
	for name := range d.Scope {
		scopeNames = append(scopeNames, name)
	}
	sort.Strings(scopeNames)
	for _, name := range scopeNames {
		var s selectorSpec
		if json.Unmarshal(d.Scope[name], &s) != nil || s.Optional {
			continue
		}
		switch s.From {
		case "body":
			if s.At != "" {
				setPointer(jsonBody, s.At, typed(s.Type))
			} else {
				root = typed(s.Type)
			}
		case "header_json":
			if s.Header == "" {
				break
			}
			if s.At == "" {
				if _, ok := headerJSON[s.Header]; !ok {
					headerJSON[s.Header] = typed(cmpOr(s.Type, "object"))
				}
			} else {
				doc, ok := headerJSON[s.Header].(map[string]any)
				if !ok {
					doc = map[string]any{}
					headerJSON[s.Header] = doc
				}
				setPointer(doc, s.At, typed(s.Type))
			}
		case "argument":
			if s.At != "" {
				setPointer(args, s.At, typed(s.Type))
			}
		case "query":
			if s.At != "" && q.Get(s.At) == "" {
				q.Set(s.At, typedString(s.Type))
			}
		case "form":
			if s.At != "" {
				form.Set(s.At, typedString(s.Type))
			}
		case "header":
			if h := cmpOr(s.Header, s.At); h != "" && header.Get(h) == "" {
				header.Set(h, typedString(s.Type))
			}
		}
	}
	for h, doc := range headerJSON {
		if header.Get(h) == "" {
			v, _ := json.Marshal(doc)
			header.Set(h, string(v))
		}
	}
	var body []byte
	switch d.Body {
	case "json":
		for _, at := range d.Present {
			setPointer(jsonBody, at, "harness")
		}
		for at, v := range d.Fields {
			if v != nil {
				setPointer(jsonBody, at, v)
			}
		}
		if root != nil && len(jsonBody) == 0 {
			body, _ = json.Marshal(root)
		} else {
			body, _ = json.Marshal(jsonBody)
		}
		header.Set("Content-Type", "application/json")
	case "form":
		keys := make([]string, 0, len(d.Fields))
		for k := range d.Fields {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			switch v := d.Fields[k].(type) {
			case string:
				form.Set(k, v)
			case bool:
				if v {
					form.Set(k, "true") // a true field matcher accepts any single value
				}
			case float64:
				form.Set(k, strconv.FormatFloat(v, 'f', -1, 64))
			}
		}
		if len(form) == 0 {
			form.Set("harness", "1") // an empty form body would read as no body
		}
		body = []byte(form.Encode())
		header.Set("Content-Type", "application/x-www-form-urlencoded")
	case "graphql":
		if d.GraphQL == nil {
			return nil, "", fmt.Errorf("graphql body without a graphql matcher")
		}
		field := d.GraphQL.Field
		if field == "" && len(d.GraphQL.Fields) > 0 {
			field = d.GraphQL.Fields[0]
		}
		if field == "*" || field == "" {
			field = "harness"
		}
		if len(args) > 0 {
			field += "(" + graphqlArgs(args) + ")"
		}
		body, _ = json.Marshal(map[string]string{"query": fmt.Sprintf("%s { %s }", d.GraphQL.Operation, field)})
		header.Set("Content-Type", "application/json")
	}
	u := origin + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	return &Req{Method: d.Method, URL: u, Header: header, Body: body}, "", nil
}

// graphqlArgs renders an argument list such as id: "harness", first: 1 in GraphQL syntax.
func graphqlArgs(args map[string]any) string {
	names := make([]string, 0, len(args))
	for n := range args {
		names = append(names, n)
	}
	sort.Strings(names)
	parts := make([]string, len(names))
	for i, n := range names {
		parts[i] = n + ": " + graphqlValue(args[n])
	}
	return strings.Join(parts, ", ")
}

func graphqlValue(v any) string {
	switch v := v.(type) {
	case map[string]any:
		return "{" + graphqlArgs(v) + "}"
	case []any:
		return "[]"
	case string:
		b, _ := json.Marshal(v)
		return string(b)
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// setPointer sets a JSON pointer (RFC 6901) in obj, creating objects along the way.
func setPointer(obj map[string]any, pointer string, value any) {
	if pointer == "" || pointer == "/" {
		return
	}
	parts := strings.Split(strings.TrimPrefix(pointer, "/"), "/")
	cur := obj
	for i, p := range parts {
		p = strings.ReplaceAll(strings.ReplaceAll(p, "~1", "/"), "~0", "~")
		if i == len(parts)-1 {
			cur[p] = value
			return
		}
		next, ok := cur[p].(map[string]any)
		if !ok {
			next = map[string]any{}
			cur[p] = next
		}
		cur = next
	}
}
