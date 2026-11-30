// Command sdkcalls generates one call table per SDK from the pinned SDK source in the Go module cache (spec FR-005;
// decisions.md D-PL-07; research.md R-08). It finds each SDK call's endpoint with the extraction rules of the
// research scripts (research F-S6-02, F-S6-05, F-S6-08, F-S6-09, D-SP-02), classifies every endpoint against the
// stored f3cbf08 catalog as one, several or none, and marks each row full, sample or unmatched (spec FR-018).
//
// Usage: sdkcalls -modcache <dir> -catalog <catalog.json> -out <dir> [-only <sdk>]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"perimeter-failclosed/sdkcore/calltable"
	"perimeter-failclosed/sdkcore/connconfig"
	"perimeter-failclosed/sdkcore/expect"
)

// Endpoint is one SDK call found in source.
type Endpoint struct {
	Method string // HTTP method; for AWS, from the module's schemas/schemas.go when it has one
	Host   string // host from the SDK's base path, when the source names one (google)
	Path   string // path template with the SDK's base prefix; parameters as {name} or {}
	Name   string // AWS operation name
	Source string // file:line relative to the scanned directory
	Func   string // enclosing SDK function, Receiver.Method
}

var (
	reFunc       = regexp.MustCompile(`^func (?:\((?:\w+ )?\*?(\w+)(?:\[[^\]]*\])?\) )?(\w+)`)
	reFormatVerb = regexp.MustCompile(`%[sdvq]`)
	reStainless  = regexp.MustCompile(`path := (?:fmt\.Sprintf\()?"([^"]+)"`)
	reHTTPMethod = regexp.MustCompile(`http\.Method(\w+)`)
	reCohere     = regexp.MustCompile(`baseURL\+"([^"]+)"`)
	reCohereVerb = regexp.MustCompile(`Method:\s*http\.Method(\w+)`)
	reRouteDef   = regexp.MustCompile(`\b(route\w+)\s*=\s*route\("([^"]+)"\)`)
	reWithPath   = regexp.MustCompile(`withPath\((route\w+)`)
	reWithMethod = regexp.MustCompile(`withMethod\(http\.Method(\w+)\)`)
	reBasePath   = regexp.MustCompile(`const basePath = "([^"]+)"`)
	reResolve    = regexp.MustCompile(`googleapi\.ResolveRelative\(c\.s\.BasePath, "([^"]+)"\)`)
	reNewRequest = regexp.MustCompile(`http\.NewRequest\("(\w+)"`)
	reFormatMap  = regexp.MustCompile(`InternalFormatMap\("([^"]+)"`)
	reAWSFile    = regexp.MustCompile(`^api_op_(\w+)\.go$`)
	reAWSSchema  = regexp.MustCompile(`var (\w+) = smithy\.NewSchema\(smithy\.ShapeID\{[^}]*\}, smithy\.ShapeTypeOperation, \d+, ` +
		`&smithytraits\.HTTP\{Method: "(\w+)",\s*URI:\s*"([^"]+)"`)
	reCustomerIO  = regexp.MustCompile(`"(?:%s)?(/api/v1/[^"]*|/v1/[^"]*)"`)
	reLiteralVerb = regexp.MustCompile(`"(GET|POST|PUT|DELETE|PATCH)"|http\.Method(\w+)`)
)

type file struct {
	rel   string
	lines []string
}

func goFiles(root string) ([]file, error) {
	var out []file
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			base := d.Name()
			if p != root && (base == "examples" || base == "example" || base == "internal" || base == "testdata" ||
				strings.HasPrefix(base, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return nil
		}
		raw, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out = append(out, file{rel: rel, lines: strings.Split(string(raw), "\n")})
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].rel < out[j].rel })
	return out, err
}

// enclosing returns Receiver.Method of the function around line i.
func enclosing(lines []string, i int) string {
	for j := i; j >= 0; j-- {
		if m := reFunc.FindStringSubmatch(lines[j]); m != nil {
			if m[1] != "" {
				return m[1] + "." + m[2]
			}
			return m[2]
		}
	}
	return ""
}

func firstIn(lines []string, from, to int, re *regexp.Regexp) []string {
	if from < 0 {
		from = 0
	}
	if to > len(lines) {
		to = len(lines)
	}
	for _, l := range lines[from:to] {
		if m := re.FindStringSubmatch(l); m != nil {
			return m
		}
	}
	return nil
}

func join(prefix, tpl string) string {
	tpl = reFormatVerb.ReplaceAllString(strings.SplitN(tpl, "?", 2)[0], "{}")
	p := path.Clean("/" + strings.Trim(prefix, "/") + "/" + strings.TrimLeft(tpl, "/"))
	return p
}

func source(f file, i int) string { return fmt.Sprintf("%s:%d", f.rel, i+1) }

// Extract finds the endpoints of one SDK source pattern under root.
func Extract(kind, root, prefix string) ([]Endpoint, error) {
	files, err := goFiles(root)
	if err != nil {
		return nil, err
	}
	var out []Endpoint
	add := func(f file, i int, e Endpoint) {
		e.Source, e.Func = source(f, i), enclosing(f.lines, i)
		out = append(out, e)
	}
	switch kind {
	case "stainless":
		for _, f := range files {
			for i, l := range f.lines {
				if m := reStainless.FindStringSubmatch(l); m != nil {
					if v := firstIn(f.lines, i, i+6, reHTTPMethod); v != nil {
						add(f, i, Endpoint{Method: strings.ToUpper(v[1]), Path: join(prefix, m[1])})
					}
				}
			}
		}
	case "cohere":
		for _, f := range files {
			for i, l := range f.lines {
				if m := reCohere.FindStringSubmatch(l); m != nil {
					if v := firstIn(f.lines, i, i+25, reCohereVerb); v != nil {
						add(f, i, Endpoint{Method: strings.ToUpper(v[1]), Path: join(prefix, m[1])})
					}
				}
			}
		}
	case "gitlab":
		routes := map[string]string{}
		for _, f := range files {
			for _, l := range f.lines {
				if m := reRouteDef.FindStringSubmatch(l); m != nil {
					routes[m[1]] = m[2]
				}
			}
		}
		for _, f := range files {
			for i, l := range f.lines {
				m := reWithPath.FindStringSubmatch(l)
				if m == nil || routes[m[1]] == "" {
					continue
				}
				start := i
				for start > 0 && i-start < 8 && !strings.Contains(f.lines[start], "do[") {
					start--
				}
				// withMethod may come before or after withPath: search the whole do[...] call, up to its closing ")"
				end := i + 1
				for end < len(f.lines) && end-i < 8 && strings.TrimSpace(f.lines[end-1]) != ")" {
					end++
				}
				method := "GET" // request_handler.go:240 default
				if v := firstIn(f.lines, start, end, reWithMethod); v != nil {
					method = strings.ToUpper(v[1])
				}
				add(f, i, Endpoint{Method: method, Path: join(prefix, routes[m[1]])})
			}
		}
	case "google":
		for _, f := range files {
			var base *url.URL
			for _, l := range f.lines {
				if m := reBasePath.FindStringSubmatch(l); m != nil {
					base, _ = url.Parse(m[1])
					break
				}
			}
			if base == nil {
				continue
			}
			for i, l := range f.lines {
				if m := reResolve.FindStringSubmatch(l); m != nil {
					if v := firstIn(f.lines, i, i+4, reNewRequest); v != nil {
						add(f, i, Endpoint{Method: strings.ToUpper(v[1]), Host: strings.ToLower(base.Hostname()),
							Path: join(base.Path, m[1])})
					}
				}
			}
		}
	case "genai":
		for _, f := range files {
			for i, l := range f.lines {
				m := reFormatMap.FindStringSubmatch(l)
				if m == nil || m[1] == "None" || m[1] == "{models_url}" {
					continue
				}
				v := firstIn(f.lines, i, i+20, reHTTPMethod)
				if v == nil {
					continue
				}
				tpl := strings.ReplaceAll(strings.SplitN(m[1], "?", 2)[0], "{model}", "models/{model}")
				tpl = strings.ReplaceAll(tpl, "{api_version}", strings.Trim(prefix, "/"))
				p := join(prefix, tpl)
				if strings.HasPrefix(tpl, "upload/") {
					p = join("", tpl)
				}
				add(f, i, Endpoint{Method: strings.ToUpper(v[1]), Path: p})
			}
		}
	case "aws":
		// The module's operation schemas give each operation's HTTP method and URI (decisions.md D-IM-28).
		http := map[string][2]string{}
		for _, f := range files {
			if f.rel == "schemas/schemas.go" {
				for _, m := range reAWSSchema.FindAllStringSubmatch(strings.Join(f.lines, "\n"), -1) {
					http[m[1]] = [2]string{m[2], strings.SplitN(m[3], "?", 2)[0]}
				}
			}
		}
		for _, f := range files {
			if m := reAWSFile.FindStringSubmatch(path.Base(f.rel)); m != nil {
				h := http[m[1]]
				out = append(out, Endpoint{Name: m[1], Method: h[0], Path: h[1], Source: f.rel + ":1", Func: "Client." + m[1]})
			}
		}
	case "customerio":
		for _, f := range files {
			for i, l := range f.lines {
				if m := reCustomerIO.FindStringSubmatch(l); m != nil {
					if v := firstIn(f.lines, i-3, i+4, reLiteralVerb); v != nil {
						method := v[1]
						if method == "" {
							method = v[2]
						}
						add(f, i, Endpoint{Method: strings.ToUpper(method), Path: join("", m[1])})
					}
				}
			}
		}
	default:
		return nil, fmt.Errorf("sdkcalls: unknown source pattern %q", kind)
	}
	return out, nil
}

// SDK is one SDK module the generator reads.
type SDK struct {
	Name    string   // call table name
	Module  string   // module path
	Version string   // pinned version (spec FR-020)
	Kind    string   // source pattern
	Subdir  string   // directory inside the module, when only part of it is the SDK
	Prefix  string   // base path prefix the SDK prepends
	Presets []string // presets its endpoints are matched against
	// ByRequest matches an AWS SDK's endpoints by method and path instead of operation name: the preset names the
	// SDK's REST operations differently where another API's operation has the same name (decisions.md D-IM-28).
	ByRequest bool
}

// threshold is FR-018's limit: SDKs with fewer one-operation endpoints are sent in full (decisions.md D-CL-02).
const threshold = 200

// Classify matches every endpoint against the SDK's presets and marks what is sent.
func Classify(sdk SDK, eps []Endpoint, cat *expect.Catalog) calltable.Table {
	tab := calltable.Table{SDK: sdk.Name, Endpoints: len(eps)}
	var matched, unmatched []calltable.Row
	for _, e := range eps {
		endpoint := e.Name
		if endpoint == "" {
			endpoint = e.Method + " " + e.Path
		}
		base := calltable.Row{SDKModule: sdk.Module, SDKVersion: sdk.Version, Endpoint: endpoint, Source: e.Source,
			SDKMethod: e.Func}
		if base.SDKMethod == "" {
			base.SDKMethod = endpoint
		}
		found := false
		for _, preset := range sdk.Presets {
			var x expect.Expectation
			if sdk.Kind == "aws" && !sdk.ByRequest {
				x = cat.ByName(preset, e.Name, false, "", "")
			} else {
				x = cat.ByPath(preset, e.Method, e.Host, e.Path)
			}
			if x.Match == expect.None {
				continue
			}
			found = true
			r := base
			r.Preset = preset
			switch x.Match {
			case expect.One:
				r.Match, r.OperationID, r.Effects = calltable.MatchOne, x.OperationID, x.Effects
				tab.OneOperation++
			default:
				r.Match, r.Candidates = calltable.MatchSeveral, x.Candidates
			}
			matched = append(matched, r)
		}
		if !found {
			r := base
			r.Preset, r.Match, r.Send = sdk.Presets[0], calltable.MatchNone, calltable.SendUnmatched
			unmatched = append(unmatched, r)
		}
	}
	if tab.OneOperation < threshold {
		for i := range matched {
			matched[i].Send = calltable.SendFull
		}
		tab.Rows = append(matched, unmatched...)
	} else {
		tab.Classes = calltable.PresetClasses(matched)
		tab.Rows = append(calltable.Sample(matched), unmatched...)
	}
	return tab
}

// presetHosts returns the hosts a preset serves: its operation origins in the stored catalog and, when an operation
// uses the {origin} template, the slot origins of the preset's shipped connection config (decisions.md D-IM-08).
func presetHosts(cat *expect.Catalog, preset string) (map[string]bool, error) {
	hosts, templated := cat.Hosts(preset)
	if !templated {
		return hosts, nil
	}
	shipped, err := connconfig.ShippedConfig(preset)
	if err != nil {
		return nil, err
	}
	var config struct {
		Slots []struct {
			Origin string `json:"origin"`
		} `json:"slots"`
	}
	if len(shipped.Raw) > 0 {
		if err := json.Unmarshal(shipped.Raw, &config); err != nil {
			return nil, fmt.Errorf("%s shipped connection config: %w", preset, err)
		}
	}
	for _, s := range config.Slots {
		if u, err := url.Parse(s.Origin); err == nil && u.Hostname() != "" && !strings.ContainsAny(u.Hostname(), "*{") {
			hosts[strings.ToLower(u.Hostname())] = true
		}
	}
	return hosts, nil
}

// ClassifyChecked classifies an SDK's endpoints; for the Google API it first keeps only the endpoints of packages on
// the host of one of the SDK's presets (decisions.md D-IM-08) and that have at least one one-operation endpoint
// (decisions.md D-RC-02, D-RC-03).
func ClassifyChecked(sdk SDK, eps []Endpoint, cat *expect.Catalog) (calltable.Table, error) {
	if sdk.Kind != "google" {
		return Classify(sdk, eps, cat), nil
	}
	allowed := map[string]bool{}
	for _, p := range sdk.Presets {
		hosts, err := presetHosts(cat, p)
		if err != nil {
			return calltable.Table{}, err
		}
		for h := range hosts {
			allowed[h] = true
		}
	}
	var onHost []Endpoint
	for _, e := range eps {
		if allowed[e.Host] {
			onHost = append(onHost, e)
		}
	}
	// Only packages with at least one one-operation endpoint (decisions.md D-RC-02, D-RC-03).
	withOne := map[string]bool{}
	for _, e := range onHost {
		for _, p := range sdk.Presets {
			if cat.ByPath(p, e.Method, e.Host, e.Path).Match == expect.One {
				withOne[sourcePackage(e.Source)] = true
				break
			}
		}
	}
	var kept []Endpoint
	for _, e := range onHost {
		if withOne[sourcePackage(e.Source)] {
			kept = append(kept, e)
		}
	}
	return Classify(sdk, kept, cat), nil
}

// sourcePackage is the package directory of an endpoint's source file:line.
func sourcePackage(source string) string {
	file := source
	if i := strings.LastIndex(source, ":"); i >= 0 {
		file = source[:i]
	}
	return path.Dir(filepath.ToSlash(file))
}

func googlePresets() []string {
	out := []string{"gmail", "g_suite_admin", "you_tube"}
	for _, n := range strings.Fields("analytics big_query books business_profile calendar chat " +
		"cloud_natural_language cloud_storage contacts docs drive firebase_cloud_firestore perspective sheets slides " +
		"tasks translate") {
		out = append(out, "google_"+n)
	}
	return out
}

// sdks lists the v1 SDK set at the researched versions (spec FR-020; research F-S1-06, F-S6-02, F-S6-05, F-S6-08,
// F-S6-09; decisions.md D-SP-02, D-CL-04).
func sdks() []SDK {
	list := []SDK{
		{Name: "tinfoil", Module: "github.com/openai/openai-go/v3", Version: "v3.42.0", Kind: "stainless", Prefix: "/v1", Presets: []string{"tinfoil"}},
		{Name: "anthropic", Module: "github.com/anthropics/anthropic-sdk-go", Version: "v1.84.0", Kind: "stainless", Presets: []string{"anthropic"}},
		{Name: "openai", Module: "github.com/openai/openai-go/v3", Version: "v3.108.0", Kind: "stainless", Prefix: "/v1", Presets: []string{"openai"}},
		{Name: "cloudflare", Module: "github.com/cloudflare/cloudflare-go/v7", Version: "v7.15.0", Kind: "stainless", Prefix: "/client/v4", Presets: []string{"cloudflare_api"}},
		{Name: "cohere", Module: "github.com/cohere-ai/cohere-go/v2", Version: "v2.20.1", Kind: "cohere", Presets: []string{"cohere"}},
		{Name: "gitlab", Module: "gitlab.com/gitlab-org/api/client-go/v2", Version: "v2.64.0", Kind: "gitlab", Prefix: "/api/v4", Presets: []string{"gitlab"}},
		{Name: "customerio", Module: "github.com/customerio/go-customerio/v3", Version: "v3.13.0", Kind: "customerio", Presets: []string{"customer_io"}},
		{Name: "googleapi", Module: "google.golang.org/api", Version: "v0.317.0", Kind: "google", Presets: googlePresets()},
		{Name: "genai", Module: "google.golang.org/genai", Version: "v1.79.1", Kind: "genai", Prefix: "/v1beta", Presets: []string{"google_gemini"}},
	}
	list = append(list, SDK{Name: "s3", Module: "github.com/aws/aws-sdk-go-v2/service/s3", Version: "v1.116.2",
		Kind: "aws", Presets: []string{"s3"}})
	for _, a := range []struct {
		svc, version string
		presets      []string
	}{
		{"bedrockruntime", "v1.64.2", []string{"aws_bedrock"}},
		{"acm", "v1.52.2", []string{"aws_certificate_manager"}},
		{"cognitoidentityprovider", "v1.80.2", []string{"aws_cognito"}},
		{"comprehend", "v1.50.2", []string{"aws_comprehend"}},
		{"dynamodb", "v1.74.3", []string{"aws_dynamo_db"}},
		{"elasticloadbalancingv2", "v1.65.2", []string{"aws_elb"}},
		{"iam", "v1.68.2", []string{"aws_iam"}},
		{"lambda", "v1.118.2", []string{"aws_lambda"}},
		{"rekognition", "v1.62.8", []string{"aws_rekognition"}},
		// s3@v1.116.2 serves two presets: one call table per preset, so each table has one row per endpoint
		// (decisions.md D-IM-07).
		{"s3", "v1.116.2", []string{"aws_s3"}},
		{"ses", "v1.43.2", []string{"aws_ses"}},
		{"sesv2", "v1.80.2", []string{"aws_ses"}},
		{"sns", "v1.48.2", []string{"aws_sns"}},
		{"sqs", "v1.53.2", []string{"aws_sqs"}},
		{"textract", "v1.51.2", []string{"aws_textract"}},
		{"transcribe", "v1.68.2", []string{"aws_transcribe"}},
	} {
		list = append(list, SDK{Name: "aws-" + a.svc, Module: "github.com/aws/aws-sdk-go-v2/service/" + a.svc,
			Version: a.version, Kind: "aws", Presets: a.presets,
			// aws_ses names the sesv2 REST operations with a suffix where an SES v1 operation has the same name
			// (CreateConfigurationSet.any.a256f0d0d1c1), so sesv2 rows are matched by method and path (D-IM-28).
			ByRequest: a.svc == "sesv2"})
	}
	return list
}

// escape applies the module cache's case encoding (an upper-case letter becomes ! and its lower case).
func escape(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			b.WriteByte('!')
			b.WriteRune(r + ('a' - 'A'))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// HarnessTables groups the call tables into the sdkharness layout, sdkharness/sdk/<name>/calltable.json (tasks.md
// T024): one table per vendor SDK, the AWS tables merged into one "aws" table with endpoints and one-operation pairs
// summed and every row kept as generated (decisions.md D-IM-13); the tinfoil table belongs to sdktinfoil.
func HarnessTables(list []SDK, tables []calltable.Table) map[string]calltable.Table {
	kind := map[string]string{}
	for _, s := range list {
		kind[s.Name] = s.Kind
	}
	out := map[string]calltable.Table{}
	for _, t := range tables {
		switch {
		case t.SDK == "tinfoil":
		case kind[t.SDK] == "aws":
			aws := out["aws"]
			aws.SDK = "aws"
			aws.Endpoints += t.Endpoints
			aws.OneOperation += t.OneOperation
			aws.Rows = append(aws.Rows, t.Rows...)
			out["aws"] = aws
		default:
			out[t.SDK] = t
		}
	}
	return out
}

func run(modcache, catalogPath, out, only, harness string) error {
	cat, err := expect.Load(catalogPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	var tables []calltable.Table
	for _, sdk := range sdks() {
		if only != "" && sdk.Name != only {
			continue
		}
		dir := filepath.Join(modcache, filepath.FromSlash(escape(sdk.Module)+"@"+sdk.Version), filepath.FromSlash(sdk.Subdir))
		eps, err := Extract(sdk.Kind, dir, sdk.Prefix)
		if err != nil {
			return fmt.Errorf("%s: %w", sdk.Name, err)
		}
		tab, err := ClassifyChecked(sdk, eps, cat)
		if err != nil {
			return fmt.Errorf("%s: %w", sdk.Name, err)
		}
		if err := tab.Save(filepath.Join(out, sdk.Name+".calltable.json")); err != nil {
			return fmt.Errorf("%s: %w", sdk.Name, err)
		}
		fmt.Printf("%s: %d endpoints, %d one-operation pairs, %d rows\n", sdk.Name, tab.Endpoints, tab.OneOperation, len(tab.Rows))
		tables = append(tables, tab)
	}
	if harness == "" {
		return nil
	}
	for name, tab := range HarnessTables(sdks(), tables) {
		dir := filepath.Join(harness, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := tab.Save(filepath.Join(dir, "calltable.json")); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fmt.Printf("harness %s: %d endpoints, %d one-operation pairs, %d rows\n", name, tab.Endpoints, tab.OneOperation,
			len(tab.Rows))
	}
	return nil
}

func main() {
	modcache := flag.String("modcache", os.Getenv("GOMODCACHE"), "Go module cache holding the pinned SDK source")
	catalogPath := flag.String("catalog", "harness/oracle/catalog-f3cbf08.json", "stored f3cbf08 catalog")
	out := flag.String("out", "", "output folder for the call tables")
	only := flag.String("only", "", "generate one SDK's call table")
	harness := flag.String("harness", "", "also write the sdkharness layout, <dir>/<name>/calltable.json (tasks.md T024)")
	flag.Parse()
	if *modcache == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: sdkcalls -modcache <dir> -catalog <catalog.json> -out <dir> [-only <sdk>] [-harness <dir>]")
		os.Exit(2)
	}
	if err := run(*modcache, *catalogPath, *out, *only, *harness); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
