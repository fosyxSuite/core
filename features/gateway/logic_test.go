package gateway

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

const exampleRoute = `  - id: app-id
    uri: /id/v1/*
    host: api.fosyx.com
    upstream:
      type: roundrobin
      scheme: http
      nodes:
        "id:8080": 1
    plugins:
      jwt-auth: {}
      limit-count:
        count: 100
        time_window: 60
        key: remote_addr
        rejected_code: 429
      proxy-rewrite:
        regex_uri:
          - "^/id/v1/(.*)"
          - "/$1"
`

var idApp = App{Name: "id", Upstream: "http://id:8080", Version: "v1"}

func TestValidateAppInput(t *testing.T) {
	tests := []struct {
		name   string
		in     AppInput
		fields []string // sleutels die in de fouten moeten staan
	}{
		{"geldig", AppInput{"id", "http://id:8080", "v1"}, nil},
		{"geldig zonder versie", AppInput{"my-app-2", "https://x.example.com", ""}, nil},
		{"spaties in naam", AppInput{"ID met spatie", "http://id:8080", "v1"}, []string{"name"}},
		{"hoofdletters", AppInput{"ID", "http://id:8080", "v1"}, []string{"name"}},
		{"underscore", AppInput{"a_b", "http://id:8080", "v1"}, []string{"name"}},
		{"lege naam", AppInput{"", "http://id:8080", "v1"}, []string{"name"}},
		{"te lange naam", AppInput{strings.Repeat("a", 41), "http://id:8080", "v1"}, []string{"name"}},
		{"upstream leeg", AppInput{"id", "", "v1"}, []string{"upstream"}},
		{"upstream zonder schema", AppInput{"id", "id:8080", "v1"}, []string{"upstream"}},
		{"upstream ftp", AppInput{"id", "ftp://id", "v1"}, []string{"upstream"}},
		{"upstream met pad", AppInput{"id", "http://id:8080/api", "v1"}, []string{"upstream"}},
		{"versie fout", AppInput{"id", "http://id:8080", "1"}, []string{"version"}},
		{"versie hoofdletter", AppInput{"id", "http://id:8080", "V1"}, []string{"version"}},
		{"alles fout", AppInput{"A B", "x", "q"}, []string{"name", "upstream", "version"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ValidateAppInput(tc.in)
			if len(got) != len(tc.fields) {
				t.Fatalf("fouten %v, verwacht velden %v", got, tc.fields)
			}
			for _, f := range tc.fields {
				if got[f] == "" {
					t.Errorf("geen uitleg bij %q: %v", f, got)
				}
			}
		})
	}
}

func TestNormalizeApp(t *testing.T) {
	got := NormalizeApp(AppInput{" id ", " http://id:8080/ ", ""})
	if got != idApp {
		t.Fatalf("%+v", got)
	}
	if got := NormalizeApp(AppInput{"x", "http://x", "v2"}); got.Version != "v2" {
		t.Fatalf("%+v", got)
	}
}

func TestParseUpstream(t *testing.T) {
	good := map[string]UpstreamTarget{
		"http://id:8080":          {"http", "id", 8080},
		"https://api.example.com": {"https", "api.example.com", 443},
		"http://crm":              {"http", "crm", 80},
		"http://id:8080/":         {"http", "id", 8080},
	}
	for raw, want := range good {
		got, err := ParseUpstream(raw)
		if err != nil || got != want {
			t.Errorf("%s: %+v %v", raw, got, err)
		}
	}
	for _, raw := range []string{"", "id:8080", "ftp://id", "http://", "http://id/x", "http://id:99999", "http://u@id", "http://id?q=1"} {
		if _, err := ParseUpstream(raw); err == nil {
			t.Errorf("%q moet falen", raw)
		}
	}
}

func TestAddAppSortsAndRejectsDuplicates(t *testing.T) {
	in := []App{{Name: "zz"}}
	out, err := AddApp(in, App{Name: "aa"})
	if err != nil || len(out) != 2 || out[0].Name != "aa" || len(in) != 1 {
		t.Fatalf("%v %v %v", out, err, in)
	}
	if _, err := AddApp(out, App{Name: "aa"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("%v", err)
	}
}

func TestRemoveApp(t *testing.T) {
	in := []App{{Name: "a"}, {Name: "b"}}
	out, found := RemoveApp(in, "a")
	if !found || len(out) != 1 || out[0].Name != "b" || len(in) != 2 {
		t.Fatalf("%v %v %v", out, found, in)
	}
	out, found = RemoveApp(in, "x")
	if found || len(out) != 2 {
		t.Fatalf("%v %v", out, found)
	}
	if out, _ := RemoveApp([]App{{Name: "a"}}, "a"); out == nil || len(out) != 0 {
		t.Fatalf("moet lege niet-nil slice zijn: %#v", out)
	}
}

func TestRouteIDAndPrefix(t *testing.T) {
	if RouteID(idApp) != "app-id" || RoutePrefix(idApp) != "/id/v1" || RoutePrefix(App{Name: "crm"}) != "/crm/v1" {
		t.Fatal("route-id of prefix fout")
	}
}

func TestRenderRouteExactJWT(t *testing.T) {
	got, err := RenderRoute(idApp, ConfigOptions{})
	if err != nil || got != exampleRoute {
		t.Fatalf("%v\n%s", err, got)
	}
}

func TestRenderRouteOpenIDAndLimits(t *testing.T) {
	got, err := RenderRoute(App{"crm", "https://crm.example.com", "v2"},
		ConfigOptions{Issuer: "https://id.fosyx.com/", ClientID: "crm-api", RateCount: 5, RateWindow: 10})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"uri: /crm/v2/*", "scheme: https", `"crm.example.com:443": 1`,
		"openid-connect:", "discovery: https://id.fosyx.com/.well-known/openid-configuration",
		"client_id: crm-api", `client_secret: "${{FOSYXID_CLIENT_SECRET}}"`, "bearer_only: true",
		"count: 5", "time_window: 10", `- "^/crm/v2/(.*)"`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("mist %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "jwt-auth") {
		t.Error("jwt-auth hoort er niet bij")
	}
}

func TestRenderRouteBadUpstream(t *testing.T) {
	if _, err := RenderRoute(App{"x", "nonsense", "v1"}, ConfigOptions{}); err == nil {
		t.Fatal("verwacht fout")
	}
}

func TestGenerateConfig(t *testing.T) {
	got, err := GenerateConfig([]App{idApp}, ConfigOptions{})
	if err != nil || got != "routes:\n"+exampleRoute+"#END\n" {
		t.Fatalf("%v\n%s", err, got)
	}
	empty, _ := GenerateConfig(nil, ConfigOptions{})
	if empty != "routes: []\n#END\n" {
		t.Fatalf("%q", empty)
	}
	if _, err := GenerateConfig([]App{{"bad", "x", "v1"}}, ConfigOptions{}); err == nil || !strings.Contains(err.Error(), "bad") {
		t.Fatalf("fout moet appnaam noemen: %v", err)
	}
}

func TestTokenizeYAML(t *testing.T) {
	got, err := TokenizeYAML("# kop\na:\n\n  b: 1  \r\n#END\n")
	want := []YAMLLine{{No: 2, Indent: 0, Text: "a:"}, {No: 4, Indent: 2, Text: "b: 1"}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := TokenizeYAML("a:\n\tb: 1\n"); err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Fatalf("tab: %v", err)
	}
}

func TestParseScalar(t *testing.T) {
	tests := []struct {
		in   string
		want any
	}{
		{"{}", map[string]any{}}, {"[]", []any{}}, {`"a b"`, "a b"}, {`'x'`, "x"}, {"true", true},
		{"false", false}, {"100", 100}, {"-3", -3}, {"null", nil}, {"~", nil}, {"roundrobin", "roundrobin"},
		{"/id/v1/*", "/id/v1/*"}, {`"/$1"`, "/$1"},
	}
	for _, tc := range tests {
		if got := ParseScalar(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q: %#v, verwacht %#v", tc.in, got, tc.want)
		}
	}
}

func TestSplitKeyValue(t *testing.T) {
	tests := []struct {
		in, key, rest string
		ok            bool
	}{
		{"id: app-id", "id", "app-id", true},
		{"plugins:", "plugins", "", true},
		{`"id:8080": 1`, "id:8080", "1", true},
		{"uri: /id/v1/*", "uri", "/id/v1/*", true},
		{`discovery: https://x/.well-known/y`, "discovery", "https://x/.well-known/y", true},
		{`"^/id/v1/(.*)"`, "", "", false},
		{"plain", "", "", false},
		{"- x", "", "", false},
	}
	for _, tc := range tests {
		k, r, ok := SplitKeyValue(tc.in)
		if k != tc.key || r != tc.rest || ok != tc.ok {
			t.Errorf("%q: (%q,%q,%v)", tc.in, k, r, ok)
		}
	}
}

func TestParseYAMLGeneratedConfig(t *testing.T) {
	doc, _ := GenerateConfig([]App{idApp, {"crm", "http://crm:9000", "v1"}}, ConfigOptions{})
	v, err := ParseYAML(doc)
	if err != nil {
		t.Fatal(err)
	}
	routes := v.(map[string]any)["routes"].([]any)
	if len(routes) != 2 {
		t.Fatalf("%d routes", len(routes))
	}
	r := routes[0].(map[string]any)
	if r["uri"] != "/id/v1/*" || r["host"] != "api.fosyx.com" || r["id"] != "app-id" {
		t.Fatalf("%v", r)
	}
	nodes := r["upstream"].(map[string]any)["nodes"].(map[string]any)
	if nodes["id:8080"] != 1 {
		t.Fatalf("%v", nodes)
	}
	plugins := r["plugins"].(map[string]any)
	rewrite := plugins["proxy-rewrite"].(map[string]any)["regex_uri"].([]any)
	if len(rewrite) != 2 || rewrite[1] != "/$1" {
		t.Fatalf("%v", rewrite)
	}
	if _, ok := plugins["jwt-auth"].(map[string]any); !ok {
		t.Fatalf("jwt-auth: %#v", plugins["jwt-auth"])
	}
}

func TestParseYAMLErrors(t *testing.T) {
	for _, bad := range []string{"a: 1\n  b: 2\n", "a: 1\na: 2\n", "just text\nmore\n", "a:\n\tb: 1\n"} {
		if _, err := ParseYAML(bad); err == nil {
			t.Errorf("%q moet falen", bad)
		}
	}
	if v, err := ParseYAML("# niets\n"); v != nil || err != nil {
		t.Fatalf("%v %v", v, err)
	}
}

func TestValidateConfigAcceptsGeneratedOutput(t *testing.T) {
	for _, opts := range []ConfigOptions{{}, {Issuer: "https://id.fosyx.com"}} {
		doc, err := GenerateConfig([]App{idApp, {"crm", "https://crm.example.com", "v2"}}, opts)
		if err != nil || ValidateConfig(doc) != nil {
			t.Fatalf("%v %v", err, ValidateConfig(doc))
		}
	}
	if err := ValidateConfig("routes: []\n#END\n"); err != nil {
		t.Fatal(err)
	}
}

func TestValidateConfigRejectsBrokenDocuments(t *testing.T) {
	good, _ := GenerateConfig([]App{idApp}, ConfigOptions{})
	dup, _ := GenerateConfig([]App{idApp, idApp}, ConfigOptions{})
	tests := []struct {
		name, doc, want string
	}{
		{"dubbele ids", dup, "duplicate route id"},
		{"geen host", strings.Replace(good, "    host: api.fosyx.com\n", "", 1), "host"},
		{"geen auth", strings.Replace(good, "      jwt-auth: {}\n", "", 1), "authentication"},
		{"geen limit-count", strings.Replace(good, "limit-count", "other", 1), "limit-count"},
		{"uri zonder wildcard", strings.Replace(good, "/id/v1/*", "/id/v1", 1), "uri"},
		{"geen nodes", strings.Replace(good, `        "id:8080": 1`, "        {}", 1), "nodes"},
		{"geen routes", "other: 1\n", "routes"},
		{"geen yaml", "a: 1\na: 2\n", "duplicate"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateConfig(tc.doc)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("fout %v bevat niet %q", err, tc.want)
			}
		})
	}
}

func TestGeneratedYAMLHasUniqueRouteIDs(t *testing.T) {
	apps := []App{idApp, {"crm", "http://crm", "v1"}, {"erp-2", "http://erp:81", "v3"}}
	doc, _ := GenerateConfig(apps, ConfigOptions{})
	v, err := ParseYAML(doc)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, r := range v.(map[string]any)["routes"].([]any) {
		id := r.(map[string]any)["id"].(string)
		if seen[id] {
			t.Fatalf("dubbel id %s", id)
		}
		seen[id] = true
	}
	if len(seen) != 3 {
		t.Fatalf("%v", seen)
	}
}

func TestExampleFileMatchesGeneratorAndIsValid(t *testing.T) {
	raw, err := os.ReadFile("apisix.example.yaml")
	if err != nil {
		t.Fatal(err)
	}
	want, _ := GenerateConfig([]App{idApp}, ConfigOptions{})
	if string(raw) != want {
		t.Fatalf("voorbeeld wijkt af van de generator:\n%s", raw)
	}
	if err := ValidateConfig(string(raw)); err != nil {
		t.Fatal(err)
	}
}

func TestOptionsFromEnv(t *testing.T) {
	env := map[string]string{"FOSYXID_ISSUER": " https://id.fosyx.com ", "FOSYXID_CLIENT_ID": "x"}
	got := OptionsFromEnv(func(k string) string { return env[k] })
	if got.Issuer != "https://id.fosyx.com" || got.ClientID != "x" || got.RateCount != 0 {
		t.Fatalf("%+v", got)
	}
	if got := OptionsFromEnv(func(string) string { return "" }); got != (ConfigOptions{}) {
		t.Fatalf("%+v", got)
	}
}

func TestDecodeApps(t *testing.T) {
	for _, raw := range []string{"", "null", "[]"} {
		got, err := DecodeApps(raw)
		if err != nil || got == nil || len(got) != 0 {
			t.Errorf("%q: %#v %v", raw, got, err)
		}
	}
	if _, err := DecodeApps("{kapot"); err == nil {
		t.Error("kapotte JSON moet falen")
	}
}
