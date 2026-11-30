package googleapicalls

import (
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"perimeter-failclosed/sdkharness/sdk/argcheck"
)

// operationPath turns a catalog operation path into a regular expression over request paths: a parameter matches one
// segment, a parameter that spans segments ({+name}, {name+}, {name*}) matches one or more.
func operationPath(p string) *regexp.Regexp {
	p = strings.SplitN(p, "?", 2)[0]
	param := regexp.MustCompile(`\{[^}]*\}`)
	var b strings.Builder
	b.WriteString("^")
	last := 0
	for _, loc := range param.FindAllStringIndex(p, -1) {
		b.WriteString(regexp.QuoteMeta(p[last:loc[0]]))
		if x := p[loc[0]:loc[1]]; strings.HasPrefix(x, "{+") || strings.HasSuffix(x, "+}") || strings.HasSuffix(x, "*}") {
			b.WriteString(".+")
		} else {
			b.WriteString("[^/]+")
		}
		last = loc[1]
	}
	b.WriteString(regexp.QuoteMeta(p[last:]))
	b.WriteString("$")
	return regexp.MustCompile(b.String())
}

// Each call's request has the method and fits the path of the operation the call table expects for it (or of one of
// its candidates). A path parameter the SDK expands over several segments ({+name}, {+parent}) takes a value with the
// segments the operation's path names: the placeholder "harness" alone sends /v1/harness, which no operation of the
// preset has (GOAL 13 fail records accounts.getNotificationSetting, projects.databases.backupSchedules.create and
// list; decisions.md D-IM-30).
func TestRequestFitsExpectedOperation(t *testing.T) {
	raw, err := os.ReadFile("../../../harness/oracle/catalog-f3cbf08.json")
	if err != nil {
		t.Fatal(err)
	}
	var cat struct {
		Presets []struct {
			Name       string `json:"name"`
			Operations []struct {
				ID, Method, Path string
			} `json:"operations"`
		} `json:"presets"`
	}
	if err := json.Unmarshal(raw, &cat); err != nil {
		t.Fatal(err)
	}
	type op struct{ method, path string }
	ops := map[string]op{}
	for _, p := range cat.Presets {
		for _, o := range p.Operations {
			ops[p.Name+" "+o.ID] = op{o.Method, o.Path}
		}
	}
	tab, err := Table()
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, r := range tab.Rows {
		ids := r.Candidates
		if r.OperationID != "" {
			ids = []string{r.OperationID}
		}
		call, _ := Build(r)
		if call == nil || len(ids) == 0 {
			continue
		}
		rec := &argcheck.Recorder{}
		_ = call(argcheck.Background(), &http.Client{Transport: rec})
		if len(rec.Reqs) == 0 {
			t.Errorf("%s: no request", r.SDKMethod)
			continue
		}
		q := rec.Reqs[0]
		checked++
		if !slices.ContainsFunc(ids, func(id string) bool {
			o, ok := ops[r.Preset+" "+id]
			return ok && o.method == q.Method && operationPath(o.path).MatchString(q.URL.EscapedPath())
		}) {
			var want []string
			for _, id := range ids {
				want = append(want, id+" "+ops[r.Preset+" "+id].method+" "+ops[r.Preset+" "+id].path)
			}
			t.Errorf("%s: request %s %s fits none of %s %v", r.SDKMethod, q.Method, q.URL.EscapedPath(), r.Preset, want)
		}
	}
	if checked == 0 {
		t.Fatal("no row checked")
	}
}
