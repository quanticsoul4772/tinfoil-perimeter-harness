// Package expect derives the expected operation and effects of an SDK call from the stored f3cbf08 catalog
// (spec FR-003; research F-S6-03, F-S6-07, F-S6-09). Spec 002's harness/oracle reads the catalog.
package expect

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"perimeter-failclosed/harness/oracle"
)

// Match outcomes.
const (
	One       = "one"
	Several   = "several"
	None      = "none"
	NotJudged = "not_judged"
)

// Expectation is what the catalog says about one SDK call.
type Expectation struct {
	Match       string   // one, several, none or not_judged
	OperationID string   // when Match is one
	Effects     []string // the operation's declared effects, when Match is one
	Candidates  []string // operation IDs, when Match is several or not_judged
	Reason      string   // when Match is none or not_judged
}

type op struct {
	oracle.Op
	host    string
	path    string // normalized: parameters as \x00
	effects []string
	query   map[string]*string // nil value: the parameter must be absent
	headers map[string]*string // nil value: the header must be absent
	body    string
}

// Catalog indexes the stored catalog's HTTP and GraphQL operations by preset.
type Catalog struct {
	presets map[string][]op
}

// Load reads the stored catalog.
func Load(path string) (*Catalog, error) {
	c, err := oracle.ReadCatalog(path)
	if err != nil {
		return nil, err
	}
	out := &Catalog{presets: map[string][]op{}}
	for _, p := range c.Presets {
		for _, o := range p.Operations {
			if o.Kind != "http" && o.Kind != "graphql" {
				continue
			}
			var def struct {
				Effects []string        `json:"effects"`
				Query   map[string]any  `json:"query"`
				Headers map[string]any  `json:"headers"`
				Body    json.RawMessage `json:"body"`
			}
			if err := json.Unmarshal(o.Def, &def); err != nil {
				return nil, fmt.Errorf("%s %s: %w", p.Name, o.ID, err)
			}
			x := op{Op: o, path: concrete(o.Path), effects: def.Effects, query: flat(def.Query), headers: flat(def.Headers)}
			if u, err := url.Parse(o.Origin); err == nil && !strings.HasPrefix(o.Origin, "{") {
				x.host = strings.ToLower(u.Hostname())
			}
			if len(def.Body) > 0 {
				var kind string
				if json.Unmarshal(def.Body, &kind) == nil {
					x.body = kind
				} else {
					x.body = "structured"
				}
			}
			out.presets[p.Name] = append(out.presets[p.Name], x)
		}
	}
	return out, nil
}

// flat reads a query or header matcher map: a string value must be equal, null means absent, and any other value
// (for example true) means present with any value.
func flat(m map[string]any) map[string]*string {
	if len(m) == 0 {
		return nil
	}
	out := map[string]*string{}
	for k, v := range m {
		switch x := v.(type) {
		case string:
			out[k] = &x
		case nil:
			out[k] = nil
		default:
			any := ""
			out[k] = &any
		}
	}
	return out
}

var param = regexp.MustCompile(`\{[^}]*\}|%[sdvq]`)

// concrete replaces every path parameter of a catalog path with \x00, which no literal segment equals.
func concrete(path string) string {
	path = strings.SplitN(path, "?", 2)[0]
	path = param.ReplaceAllString(path, "\x00")
	return collapse("/" + strings.Trim(path, "/"))
}

func collapse(p string) string {
	for strings.Contains(p, "//") {
		p = strings.ReplaceAll(p, "//", "/")
	}
	return p
}

// pattern turns an SDK path template into a regular expression over concrete catalog paths: a parameter that
// spans segments ({+name}, {key*}, {Key+}) matches one or more segments; any other parameter matches one parameter.
func pattern(tpl string) *regexp.Regexp {
	tpl = collapse("/" + strings.Trim(strings.SplitN(tpl, "?", 2)[0], "/"))
	var b strings.Builder
	b.WriteString("^")
	last := 0
	for _, loc := range param.FindAllStringIndex(tpl, -1) {
		b.WriteString(regexp.QuoteMeta(tpl[last:loc[0]]))
		p := tpl[loc[0]:loc[1]]
		if strings.HasPrefix(p, "{+") || strings.HasSuffix(p, "*}") || strings.HasSuffix(p, "+}") {
			b.WriteString(".+")
		} else {
			b.WriteString("\x00")
		}
		last = loc[1]
	}
	b.WriteString(regexp.QuoteMeta(tpl[last:]))
	b.WriteString("$")
	return regexp.MustCompile(b.String())
}

// ByPath finds the preset's operations with the SDK call's method and path; host, when not empty, must equal the
// host of operations with a concrete origin.
func (c *Catalog) ByPath(preset, method, host, path string) Expectation {
	re := pattern(path)
	method = strings.ToUpper(method)
	host = strings.ToLower(host)
	var hits []op
	for _, o := range c.presets[preset] {
		if o.Method != method {
			continue
		}
		if host != "" && o.host != "" && o.host != host {
			continue
		}
		if re.MatchString(o.path) {
			hits = append(hits, o)
		}
	}
	return expectation(hits, fmt.Sprintf("no %s operation has %s %s", preset, method, path))
}

// ByName finds the preset's operation with an AWS operation name and the request's addressing variant (research
// F-S6-07). A virtual-hosted request whose <Name>.virtual_hosted operation does not exist falls back to method and
// path among the preset's virtual-hosted ({origin}) operations not named <X>.virtual_hosted, as the catalog names the
// core object operations' virtual-hosted forms object.get, object.put, object.delete and object.list (decisions.md
// D-IM-06).
func (c *Catalog) ByName(preset, name string, virtualHosted bool, method, path string) Expectation {
	id := name
	if virtualHosted {
		id = name + ".virtual_hosted"
	}
	var hits []op
	for _, o := range c.presets[preset] {
		if o.ID == id {
			hits = append(hits, o)
		}
	}
	if len(hits) > 0 || !virtualHosted {
		return expectation(hits, fmt.Sprintf("no %s operation is named %s", preset, id))
	}
	re := pattern(path)
	method = strings.ToUpper(method)
	for _, o := range c.presets[preset] {
		// Operations named <X>.virtual_hosted belong to SDK operation X and are found by name.
		if o.Origin == "{origin}" && !strings.HasSuffix(o.ID, ".virtual_hosted") && o.Method == method &&
			re.MatchString(o.path) {
			hits = append(hits, o)
		}
	}
	return expectation(hits, fmt.Sprintf("no %s operation is named %s, and no virtual-hosted operation has %s %s",
		preset, id, method, path))
}

// VirtualHostedPath returns the path template of an AWS operation's virtual-hosted request: the path of the preset's
// path-style operation with that name, without its leading /{Bucket} segment, since the request carries the bucket in
// its host (research F-S6-07; decisions.md D-IM-06). It is empty when the preset has no operation with that name.
func (c *Catalog) VirtualHostedPath(preset, name string) string {
	for _, o := range c.presets[preset] {
		if o.ID != name {
			continue
		}
		p := strings.SplitN(o.Path, "?", 2)[0]
		p = strings.TrimPrefix(p, "/{Bucket}")
		if p == "" {
			p = "/"
		}
		return p
	}
	return ""
}

func expectation(hits []op, reason string) Expectation {
	switch len(hits) {
	case 0:
		return Expectation{Match: None, Reason: reason}
	case 1:
		return Expectation{Match: One, OperationID: hits[0].ID, Effects: hits[0].effects}
	}
	e := Expectation{Match: Several}
	for _, h := range hits {
		e.Candidates = append(e.Candidates, h.ID)
	}
	sort.Strings(e.Candidates)
	return e
}

// Hosts returns the hosts of the preset's operation origins, and whether any operation uses the {origin} template.
func (c *Catalog) Hosts(preset string) (map[string]bool, bool) {
	hosts, templated := map[string]bool{}, false
	for _, o := range c.presets[preset] {
		if o.host != "" {
			hosts[o.host] = true
		} else if strings.HasPrefix(o.Origin, "{") {
			templated = true
		}
	}
	return hosts, templated
}

// Request is what the SDK sent, as far as the operations' other matchers look at it.
type Request struct {
	Query    url.Values
	Header   http.Header
	JSONBody bool
}

// Resolve picks the expected operation among several candidates by their other matchers (decisions.md D-IM-03):
// candidates whose query, header and body matchers the request satisfies are kept, and the one with strictly the
// most matchers is expected; a tie or no satisfied candidate is not judged, with the candidates as the reason.
func (c *Catalog) Resolve(preset string, e Expectation, r Request) Expectation {
	if e.Match != Several {
		return e
	}
	byID := map[string]op{}
	for _, o := range c.presets[preset] {
		byID[o.ID] = o
	}
	best, bestCount, tie := "", -1, false
	for _, id := range e.Candidates {
		o := byID[id]
		count, ok := satisfied(o, r)
		if !ok {
			continue
		}
		switch {
		case count > bestCount:
			best, bestCount, tie = id, count, false
		case count == bestCount:
			tie = true
		}
	}
	if best == "" || tie {
		return Expectation{Match: NotJudged, Candidates: e.Candidates,
			Reason: "several operations match and their other matchers do not single one out: " + strings.Join(e.Candidates, ", ")}
	}
	o := byID[best]
	return Expectation{Match: One, OperationID: o.ID, Effects: o.effects}
}

// satisfied reports whether the request meets an operation's query, header and body matchers, and how many
// matchers the operation has.
func satisfied(o op, r Request) (int, bool) {
	count := 0
	for k, v := range o.query {
		count++
		got, ok := r.Query[k]
		switch {
		case v == nil && ok:
			return 0, false
		case v != nil && (!ok || (*v != "" && (len(got) == 0 || got[0] != *v))):
			return 0, false
		}
	}
	for k, v := range o.headers {
		count++
		got := r.Header.Get(k)
		switch {
		case v == nil && got != "":
			return 0, false
		case v != nil && (got == "" || (*v != "" && got != *v)):
			return 0, false
		}
	}
	if o.body != "" {
		count++
		if o.body == "json" && !r.JSONBody {
			return 0, false
		}
	}
	return count, true
}

// Operations returns the preset's HTTP and GraphQL operation IDs, sorted.
func (c *Catalog) Operations(preset string) []string {
	var ids []string
	for _, o := range c.presets[preset] {
		ids = append(ids, o.ID)
	}
	sort.Strings(ids)
	return ids
}
