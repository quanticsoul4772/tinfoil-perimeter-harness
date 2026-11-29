// Package inventory compares vendor specs with preset operations (spec FR-014, FR-015; research.md R-08).
package inventory

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"sigs.k8s.io/yaml"

	"perimeter-failclosed/harness/oracle"
)

// LockEntry is one locked vendor spec (dev/presets/sources.lock.json).
type LockEntry struct {
	Source    string `json:"source"`
	URL       string `json:"url"`
	SHA256    string `json:"sha256"`
	Bytes     int64  `json:"bytes"`
	CheckedAt string `json:"checked_at,omitempty"`
}

// SpecRef is one spec reference of a source (dev/presets/sources.json).
type SpecRef struct {
	Format  string `json:"format"`
	URL     string `json:"url"`
	GitHub  string `json:"github,omitempty"`
	Ref     string `json:"ref,omitempty"`
	File    string `json:"file,omitempty"`
	Include string `json:"include,omitempty"`
	Prefix  string `json:"prefix,omitempty"`
	Origin  string `json:"origin,omitempty"`
}

// LockKey is the key the lock uses for this spec: its URL, or github:<repo>@<ref>:<file>.
func (s SpecRef) LockKey() string {
	if s.GitHub != "" {
		return "github:" + s.GitHub + "@" + s.Ref + ":" + s.File
	}
	return s.URL
}

// LockedSpec joins a spec reference with its lock entry.
type LockedSpec struct {
	SourceName string
	Spec       SpecRef
	Lock       LockEntry
}

type source struct {
	Preset string    `json:"preset"`
	Specs  []SpecRef `json:"specs"`
}

// PresetSet returns, for every preset that has HTTP operations and at least one locked source, its
// locked specs. A source maps to presets through its preset field (default: the source name), with
// comma-separated values split (spec FR-014; decisions.md D-P7-05).
func PresetSet(sourcesJSON, lockJSON []byte, httpPresets map[string]bool) (map[string][]LockedSpec, error) {
	var sources map[string]source
	if err := json.Unmarshal(sourcesJSON, &sources); err != nil {
		return nil, fmt.Errorf("sources: %w", err)
	}
	var lock map[string][]LockEntry
	if err := json.Unmarshal(lockJSON, &lock); err != nil {
		return nil, fmt.Errorf("lock: %w", err)
	}
	out := map[string][]LockedSpec{}
	names := make([]string, 0, len(sources))
	for n := range sources {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, name := range names {
		s := sources[name]
		entries := lock[name]
		if len(entries) == 0 {
			continue
		}
		bySource := map[string]LockEntry{}
		for _, e := range entries {
			bySource[e.Source] = e
		}
		var locked []LockedSpec
		for _, spec := range s.Specs {
			if e, ok := bySource[spec.LockKey()]; ok {
				locked = append(locked, LockedSpec{SourceName: name, Spec: spec, Lock: e})
			}
		}
		if len(locked) == 0 {
			continue
		}
		presets := name
		if s.Preset != "" {
			presets = s.Preset
		}
		for _, p := range strings.Split(presets, ",") {
			p = strings.TrimSpace(p)
			if httpPresets[p] {
				out[p] = append(out[p], locked...)
			}
		}
	}
	return out, nil
}

// ManifestEntry records one stored copy.
type ManifestEntry struct {
	Source       string `json:"source"`
	URL          string `json:"url"`
	LockedSHA256 string `json:"locked_sha256"`
	StoredSHA256 string `json:"stored_sha256,omitempty"`
	Bytes        int64  `json:"bytes,omitempty"`
	Status       string `json:"status"` // matches_lock, differs_from_lock or fetch_failed
	Error        string `json:"error,omitempty"`
}

// Manifest lists the stored copies (decisions.md D-I-04: committed; the copies themselves are not).
type Manifest struct {
	Entries []ManifestEntry `json:"entries"`
}

// Fetch downloads each locked spec once (by URL), stores it in dir under its content sha256, and
// records whether it matches the lock (T038; decisions.md D-P2-02).
func Fetch(entries []LockEntry, dir string, client *http.Client, workers int) (Manifest, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Manifest{}, err
	}
	seen := map[string]bool{}
	var unique []LockEntry
	for _, e := range entries {
		if !seen[e.URL] {
			seen[e.URL] = true
			unique = append(unique, e)
		}
	}
	results := make([]ManifestEntry, len(unique))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < max(1, workers); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				results[i] = fetchOne(unique[i], dir, client)
			}
		}()
	}
	for i := range unique {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	sort.Slice(results, func(i, j int) bool { return results[i].URL < results[j].URL })
	return Manifest{Entries: results}, nil
}

func fetchOne(e LockEntry, dir string, client *http.Client) ManifestEntry {
	m := ManifestEntry{Source: e.Source, URL: e.URL, LockedSHA256: e.SHA256, Status: "fetch_failed"}
	req, err := http.NewRequest(http.MethodGet, e.URL, nil)
	if err != nil {
		m.Error = err.Error()
		return m
	}
	req.Header.Set("User-Agent", "failclosed-harness")
	resp, err := client.Do(req)
	if err != nil {
		m.Error = err.Error()
		return m
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		m.Error = "HTTP " + resp.Status
		return m
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 200<<20))
	if err != nil {
		m.Error = err.Error()
		return m
	}
	sum := sha256.Sum256(body)
	m.StoredSHA256, m.Bytes = hex.EncodeToString(sum[:]), int64(len(body))
	if err := os.WriteFile(filepath.Join(dir, m.StoredSHA256), body, 0o644); err != nil {
		m.Error = err.Error()
		return m
	}
	m.Status = "differs_from_lock"
	if m.StoredSHA256 == e.SHA256 {
		m.Status = "matches_lock"
	}
	return m
}

// SpecOp is one method and path a vendor spec declares.
type SpecOp struct {
	Method string
	Path   string
}

// ErrNotComparable marks spec formats that do not declare method-and-path operations.
var ErrNotComparable = errors.New("the spec format does not declare method-and-path operations")

var httpMethods = []string{"get", "put", "post", "delete", "options", "head", "patch", "trace"}

func decode(data []byte) (map[string]any, error) {
	if len(data) > 2 && data[0] == 0x1f && data[1] == 0x8b {
		zr, err := gzip.NewReader(bytes.NewReader(data))
		if err != nil {
			return nil, err
		}
		if data, err = io.ReadAll(io.LimitReader(zr, 500<<20)); err != nil {
			return nil, err
		}
	}
	var m map[string]any
	if err := json.Unmarshal(data, &m); err == nil {
		return m, nil
	}
	j, err := yaml.YAMLToJSON(data)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(j, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func joinPath(base, route string) string {
	base = strings.TrimSuffix(base, "/")
	if !strings.HasPrefix(route, "/") {
		route = "/" + route
	}
	return base + route
}

var postmanVar = regexp.MustCompile(`\{\{[^}]*\}\}`)

// ParseSpec returns the method-and-path operations of a stored spec copy.
func ParseSpec(format string, data []byte, spec SpecRef) ([]SpecOp, error) {
	var include *regexp.Regexp
	if spec.Include != "" {
		var err error
		if include, err = regexp.Compile(spec.Include); err != nil {
			return nil, err
		}
	}
	keep := func(route string) bool { return include == nil || include.MatchString(route) }
	switch format {
	case "openapi", "swagger":
		m, err := decode(data)
		if err != nil {
			return nil, err
		}
		base := spec.Prefix
		if bp, ok := m["basePath"].(string); ok {
			base = joinPath(base, bp)
		}
		if servers, ok := m["servers"].([]any); ok && len(servers) > 0 {
			if s, ok := servers[0].(map[string]any); ok {
				if raw, ok := s["url"].(string); ok {
					base = joinPath(base, serverPath(raw))
				}
			}
		}
		paths, _ := m["paths"].(map[string]any)
		var ops []SpecOp
		for route, item := range paths {
			if !keep(route) {
				continue
			}
			methods, _ := item.(map[string]any)
			for _, method := range httpMethods {
				if _, ok := methods[method]; ok {
					ops = append(ops, SpecOp{Method: strings.ToUpper(method), Path: joinPath(base, route)})
				}
			}
		}
		return ops, nil
	case "discovery":
		m, err := decode(data)
		if err != nil {
			return nil, err
		}
		base, _ := m["servicePath"].(string)
		base = joinPath(spec.Prefix, base)
		var ops []SpecOp
		var walk func(resources map[string]any)
		walk = func(resources map[string]any) {
			for _, r := range resources {
				res, _ := r.(map[string]any)
				methods, _ := res["methods"].(map[string]any)
				for _, mm := range methods {
					meth, _ := mm.(map[string]any)
					p, _ := meth["flatPath"].(string)
					if p == "" {
						p, _ = meth["path"].(string)
					}
					verb, _ := meth["httpMethod"].(string)
					if p != "" && verb != "" && keep(p) {
						p = strings.ReplaceAll(p, "{+", "{")
						ops = append(ops, SpecOp{Method: strings.ToUpper(verb), Path: joinPath(base, p)})
					}
				}
				if sub, ok := res["resources"].(map[string]any); ok {
					walk(sub)
				}
			}
		}
		if top, ok := m["resources"].(map[string]any); ok {
			walk(top)
		}
		return ops, nil
	case "botocore":
		m, err := decode(data)
		if err != nil {
			return nil, err
		}
		operations, _ := m["operations"].(map[string]any)
		var ops []SpecOp
		for _, o := range operations {
			op, _ := o.(map[string]any)
			h, _ := op["http"].(map[string]any)
			verb, _ := h["method"].(string)
			uri, _ := h["requestUri"].(string)
			uri, _, _ = strings.Cut(uri, "?")
			if verb != "" && uri != "" && keep(uri) {
				ops = append(ops, SpecOp{Method: strings.ToUpper(verb), Path: joinPath(spec.Prefix, uri)})
			}
		}
		return ops, nil
	case "postman":
		m, err := decode(data)
		if err != nil {
			return nil, err
		}
		var ops []SpecOp
		var walk func(items []any)
		walk = func(items []any) {
			for _, it := range items {
				item, _ := it.(map[string]any)
				if sub, ok := item["item"].([]any); ok {
					walk(sub)
				}
				req, ok := item["request"].(map[string]any)
				if !ok {
					continue
				}
				verb, _ := req["method"].(string)
				p := postmanPath(req["url"])
				if verb != "" && p != "" && keep(p) {
					ops = append(ops, SpecOp{Method: strings.ToUpper(verb), Path: joinPath(spec.Prefix, p)})
				}
			}
		}
		if items, ok := m["item"].([]any); ok {
			walk(items)
		}
		return ops, nil
	}
	return nil, ErrNotComparable
}

func serverPath(raw string) string {
	raw = postmanVar.ReplaceAllString(raw, "x")
	templated := regexp.MustCompile(`\{[^}]*\}`).ReplaceAllString(raw, "x")
	if u, err := url.Parse(templated); err == nil {
		if u.Host != "" || strings.HasPrefix(templated, "/") {
			return u.Path
		}
	}
	return ""
}

func postmanPath(u any) string {
	var segs []string
	switch v := u.(type) {
	case string:
		return postmanRaw(v)
	case map[string]any:
		if parts, ok := v["path"].([]any); ok {
			for _, p := range parts {
				if s, ok := p.(string); ok {
					if strings.HasPrefix(s, ":") {
						s = "{" + s[1:] + "}"
					}
					segs = append(segs, s)
				}
			}
			return "/" + strings.Join(segs, "/")
		}
		if raw, ok := v["raw"].(string); ok {
			return postmanRaw(raw)
		}
	}
	return ""
}

func postmanRaw(raw string) string {
	raw, _, _ = strings.Cut(raw, "?")
	raw = postmanVar.ReplaceAllString(raw, "")
	if u, err := url.Parse(raw); err == nil && u.Host != "" {
		raw = u.Path
	}
	if i := strings.Index(raw, "/"); i > 0 {
		raw = raw[i:]
	}
	return raw
}

var anyParam = regexp.MustCompile(`\{[^{}]*\}`)

// Key is the comparison key of decisions.md D-P5-05: method upper-cased, every path parameter one
// placeholder, an allowed format suffix and an allowed trailing slash removed.
func Key(method, path string, suffixes []string, trailingSlash bool) string {
	if trailingSlash && len(path) > 1 {
		path = strings.TrimSuffix(path, "/")
	}
	for _, s := range suffixes {
		last := path[strings.LastIndex(path, "/")+1:]
		if strings.HasSuffix(last, s) && len(last) > len(s) {
			path = strings.TrimSuffix(path, s)
			break
		}
	}
	return strings.ToUpper(method) + " " + anyParam.ReplaceAllString(path, "{}")
}

// Compare lists the vendor operations with no preset operation (T040).
func Compare(vendor []SpecOp, preset []oracle.Op, suffixes []string, trailingSlash bool) []string {
	have := map[string]bool{}
	for _, op := range preset {
		have[Key(op.Method, op.Path, suffixes, trailingSlash)] = true
	}
	seen := map[string]bool{}
	var missing []string
	for _, v := range vendor {
		k := Key(v.Method, v.Path, suffixes, trailingSlash)
		if !have[k] && !seen[k] {
			seen[k] = true
			missing = append(missing, k)
		}
	}
	sort.Strings(missing)
	return missing
}

// ChangeEffects are the effects the research file's G3 decision table marks as change (spec FR-015).
var ChangeEffects = []string{"write", "generate", "delete", "admin", "execute", "send", "share", "publish", "pay"}

// ReadOnlyChangeOps lists preset/operation for every GET, HEAD or OPTIONS operation whose declared
// effects include a change effect (T041; FR-015).
func ReadOnlyChangeOps(c oracle.Catalog) []string {
	change := map[string]bool{}
	for _, e := range ChangeEffects {
		change[e] = true
	}
	var out []string
	for _, p := range c.Presets {
		for _, op := range p.Operations {
			if op.Kind == "websocket" {
				continue // outside v1 (spec Assumptions)
			}
			switch op.Method {
			case "GET", "HEAD", "OPTIONS":
			default:
				continue
			}
			var d struct {
				Effects []string `json:"effects"`
			}
			if json.Unmarshal(op.Def, &d) != nil {
				continue
			}
			for _, e := range d.Effects {
				if change[e] {
					out = append(out, p.Name+"/"+op.ID)
					break
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

// DirectCount counts the same operations a second way, from each definition as a generic map, so
// SC-016 compares two independent readings.
func DirectCount(c oracle.Catalog) int {
	n := 0
	for _, p := range c.Presets {
		for _, op := range p.Operations {
			if op.Kind == "websocket" {
				continue
			}
			var m map[string]any
			if json.Unmarshal(op.Def, &m) != nil {
				continue
			}
			method, _ := m["method"].(string)
			if method != "GET" && method != "HEAD" && method != "OPTIONS" {
				continue
			}
			effects, _ := m["effects"].([]any)
			found := false
			for _, e := range effects {
				s, _ := e.(string)
				for _, ce := range ChangeEffects {
					if s == ce {
						found = true
					}
				}
			}
			if found {
				n++
			}
		}
	}
	return n
}
