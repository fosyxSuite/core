package main

import (
	"os"
	"sort"
	"strings"
	"testing"
)

const oasSchemaFile = "testdata/oas-3.1-schema.json"

// resolvePointer volgt een lokale verwijzing "#/a/b/c" door het document.
func resolvePointer(doc map[string]any, ref string) bool {
	if !strings.HasPrefix(ref, "#/") {
		return false
	}
	var cur any = doc
	for _, part := range strings.Split(ref[2:], "/") {
		part = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
		m, ok := cur.(map[string]any)
		if !ok {
			return false
		}
		if cur, ok = m[part]; !ok {
			return false
		}
	}
	return true
}

// collectRefs verzamelt alle waarden van "$ref"-sleutels in het document.
func collectRefs(v any, out *[]string) {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			if s, ok := x.(string); ok && k == "$ref" {
				*out = append(*out, s)
				continue
			}
			collectRefs(x, out)
		}
	case []any:
		for _, x := range t {
			collectRefs(x, out)
		}
	}
}

func TestAllRefsInOpenAPIAreResolvable(t *testing.T) {
	doc := fetchOpenAPI(t)
	var refs []string
	collectRefs(doc, &refs)
	if len(refs) == 0 {
		t.Fatal("geen $ref gevonden: document onverwacht leeg")
	}
	for _, r := range refs {
		if !resolvePointer(doc, r) {
			t.Errorf("$ref niet oplosbaar: %s", r)
		}
	}
}

func TestOperationIDsAreUnique(t *testing.T) {
	seen := map[string][]string{}
	for key, op := range docOperations(fetchOpenAPI(t)) {
		id, ok := op["operationId"].(string)
		if !ok || id == "" {
			t.Errorf("%s: operationId ontbreekt", key)
			continue
		}
		seen[id] = append(seen[id], key)
	}
	for id, keys := range seen {
		if len(keys) > 1 {
			sort.Strings(keys)
			t.Errorf("operationId %q dubbel bij %v", id, keys)
		}
	}
}

func TestOpenAPISchemaFileIsPresent(t *testing.T) {
	b, err := os.ReadFile(oasSchemaFile)
	if err != nil || len(b) < 10000 {
		t.Fatalf("het officiële OpenAPI 3.1-schema ontbreekt of is onvolledig in %s: %v", oasSchemaFile, err)
	}
}
