package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

// TestOpenAPIValidatesAgainstOfficial31Schema valideert /openapi.json tegen het officiële OpenAPI 3.1-schema
// (testdata/oas-3.1-schema.json, JSON Schema 2020-12).
func TestOpenAPIValidatesAgainstOfficial31Schema(t *testing.T) {
	raw, err := os.ReadFile(oasSchemaFile)
	if err != nil {
		t.Fatalf("schema ontbreekt: %v", err)
	}
	var schemaDoc any
	if err := json.Unmarshal(raw, &schemaDoc); err != nil {
		t.Fatalf("schema is geen JSON: %v", err)
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource("oas31.json", schemaDoc); err != nil {
		t.Fatal(err)
	}
	sch, err := c.Compile("oas31.json")
	if err != nil {
		t.Fatalf("schema compileert niet: %v", err)
	}
	if err := sch.Validate(fetchOpenAPIAny(t)); err != nil {
		t.Errorf("openapi.json ongeldig:\n%s", strings.TrimSpace(err.Error()))
	}
}

// fetchOpenAPIAny geeft het document als gedecodeerde JSON-waarde (zoals de validator die verwacht).
func fetchOpenAPIAny(t *testing.T) any {
	t.Helper()
	b, err := json.Marshal(fetchOpenAPI(t))
	if err != nil {
		t.Fatal(err)
	}
	var v any
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		t.Fatal(err)
	}
	return v
}
