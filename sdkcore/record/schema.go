package record

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

// Schema validates records against contracts/sdk-result-record.schema.json. It implements the subset of JSON
// Schema that file uses: type (object, string, boolean, integer, array), required, properties, items, enum,
// const, pattern, minLength, minimum, $ref to #/$defs, and allOf with if/then. It re-implements the approach of
// spec 002's harness/report/schema.go with the standard library only (decisions.md D-AN-01, D-IM-05).
type Schema struct {
	root map[string]any
}

// LoadSchema reads a schema file.
func LoadSchema(path string) (*Schema, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var root map[string]any
	if err := json.Unmarshal(raw, &root); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &Schema{root: root}, nil
}

// Validate checks one decoded record.
func (s *Schema) Validate(v any) error {
	return s.check(s.root, v, "$")
}

func (s *Schema) resolve(node map[string]any) map[string]any {
	ref, ok := node["$ref"].(string)
	if !ok {
		return node
	}
	cur := any(s.root)
	for _, part := range strings.Split(strings.TrimPrefix(ref, "#/"), "/") {
		m, _ := cur.(map[string]any)
		cur = m[part]
	}
	m, _ := cur.(map[string]any)
	return m
}

func (s *Schema) check(node map[string]any, v any, at string) error {
	node = s.resolve(node)
	if node == nil {
		return fmt.Errorf("%s: unresolvable schema reference", at)
	}
	if t, ok := node["type"].(string); ok {
		if err := checkType(t, v, at); err != nil {
			return err
		}
	}
	if c, ok := node["const"]; ok && !equal(c, v) {
		return fmt.Errorf("%s: must equal %v", at, c)
	}
	if e, ok := node["enum"].([]any); ok {
		found := false
		for _, item := range e {
			if equal(item, v) {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("%s: %v is not one of the allowed values", at, v)
		}
	}
	if str, ok := v.(string); ok {
		if p, ok := node["pattern"].(string); ok && !regexp.MustCompile(p).MatchString(str) {
			return fmt.Errorf("%s: %q does not match %s", at, str, p)
		}
		if n, ok := node["minLength"].(float64); ok && len([]rune(str)) < int(n) {
			return fmt.Errorf("%s: shorter than %v", at, n)
		}
	}
	if num, ok := v.(float64); ok {
		if n, ok := node["minimum"].(float64); ok && num < n {
			return fmt.Errorf("%s: %v is below the minimum %v", at, num, n)
		}
	}
	if arr, ok := v.([]any); ok {
		if items, ok := node["items"].(map[string]any); ok {
			for i, item := range arr {
				if err := s.check(items, item, fmt.Sprintf("%s[%d]", at, i)); err != nil {
					return err
				}
			}
		}
	}
	if obj, ok := v.(map[string]any); ok {
		if req, ok := node["required"].([]any); ok {
			for _, name := range req {
				if _, present := obj[name.(string)]; !present {
					return fmt.Errorf("%s: required field %q missing", at, name)
				}
			}
		}
		if props, ok := node["properties"].(map[string]any); ok {
			keys := make([]string, 0, len(props))
			for k := range props {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if val, present := obj[k]; present {
					if err := s.check(props[k].(map[string]any), val, at+"."+k); err != nil {
						return err
					}
				}
			}
		}
	}
	if all, ok := node["allOf"].([]any); ok {
		for _, item := range all {
			sub := item.(map[string]any)
			if cond, ok := sub["if"].(map[string]any); ok {
				if s.check(cond, v, at) == nil {
					if then, ok := sub["then"].(map[string]any); ok {
						if err := s.check(then, v, at); err != nil {
							return err
						}
					}
				}
				continue
			}
			if err := s.check(sub, v, at); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkType(t string, v any, at string) error {
	ok := false
	switch t {
	case "object":
		_, ok = v.(map[string]any)
	case "string":
		_, ok = v.(string)
	case "boolean":
		_, ok = v.(bool)
	case "array":
		_, ok = v.([]any)
	case "integer":
		f, isNum := v.(float64)
		ok = isNum && f == float64(int64(f))
	default:
		return fmt.Errorf("%s: schema type %q is not supported", at, t)
	}
	if !ok {
		return fmt.Errorf("%s: want %s", at, t)
	}
	return nil
}

func equal(a, b any) bool {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return string(ja) == string(jb)
}
