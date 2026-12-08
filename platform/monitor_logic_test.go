package platform

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestEscapeLabel(t *testing.T) {
	cases := []struct{ in, want string }{
		{"plain", "plain"},
		{`a"b`, `a\"b`},
		{`a\b`, `a\\b`},
		{"a\nb", `a\nb`},
		{"", ""},
	}
	for _, c := range cases {
		if got := EscapeLabel(c.in); got != c.want {
			t.Errorf("EscapeLabel(%q) = %q, wil %q", c.in, got, c.want)
		}
	}
}

func TestFormatSample(t *testing.T) {
	cases := []struct {
		name   string
		labels [][2]string
		v      float64
		want   string
	}{
		{"x", nil, 3, "x 3"},
		{"x", [][2]string{{"a", "1"}}, 0.5, `x{a="1"} 0.5`},
		{"x", [][2]string{{"a", "1"}, {"b", `q"`}}, 2, `x{a="1",b="q\""} 2`},
	}
	for _, c := range cases {
		if got := FormatSample(c.name, c.labels, c.v); got != c.want {
			t.Errorf("FormatSample = %q, wil %q", got, c.want)
		}
	}
}

func TestNormalizePath(t *testing.T) {
	cases := []struct{ in, want string }{
		{"/api/v1/users/42", "/api/v1/users/{id}"},
		{"/api/v1/users", "/api/v1/users"},
		{"/healthz", "/healthz"},
		{"", "/"},
		{"/", "/"},
		{"/api/v1/audit/events/0190a1b2-c3d4-7e5f-8a9b-0123456789ab", "/api/v1/audit/events/{id}"},
		{"/t/0123456789abcdef0123/x", "/t/{id}/x"},
		{"/api/v1/tenants/7/block", "/api/v1/tenants/{id}/block"},
		{"/api/v1/users/", "/api/v1/users/"},
		{"/v1/abc", "/v1/abc"},
	}
	for _, c := range cases {
		if got := NormalizePath(c.in); got != c.want {
			t.Errorf("NormalizePath(%q) = %q, wil %q", c.in, got, c.want)
		}
	}
}

func TestAggregateReady(t *testing.T) {
	in := map[string]string{"redis": "ok", "bus": "ok"}
	code, body := AggregateReady(in)
	if code != 200 || body["status"] != "ok" || body["redis"] != "ok" || body["bus"] != "ok" {
		t.Fatalf("alles ok: %d %v", code, body)
	}
	if _, has := in["status"]; has {
		t.Fatal("invoer is gewijzigd")
	}
	code, body = AggregateReady(map[string]string{"redis": "down", "bus": "ok"})
	if code != 503 || body["status"] != "down" || body["redis"] != "down" || body["bus"] != "ok" {
		t.Fatalf("redis down: %d %v", code, body)
	}
	if code, body = AggregateReady(map[string]string{}); code != 200 || body["status"] != "ok" {
		t.Fatalf("leeg: %d %v", code, body)
	}
}

func TestBuildStatus(t *testing.T) {
	v := BuildStatus(map[string]string{"redis": "ok", "bus": "ok"}, "1.2.3")
	if v.Status != "ok" || v.Version != "1.2.3" || v.Components["api"] != "ok" || v.Components["redis"] != "ok" || v.Components["bus"] != "ok" {
		t.Fatalf("ok: %+v", v)
	}
	v = BuildStatus(map[string]string{"redis": "down", "bus": "ok"}, "1.2.3")
	if v.Status != "degraded" || v.Components["api"] != "ok" || v.Components["redis"] != "down" {
		t.Fatalf("degraded: %+v", v)
	}
}

func TestMergeOpenAPI(t *testing.T) {
	base := `{"openapi":"3.1.0","paths":{"/a":{"get":{}}},"components":{"schemas":{"X":{}}}}`
	extra := `{"paths":{"/b":{"get":{}}},"schemas":{"Y":{}}}`
	out, err := MergeOpenAPI([]byte(base), []byte(extra))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths      map[string]any `json:"paths"`
		Components struct {
			Schemas map[string]any `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Paths["/a"] == nil || doc.Paths["/b"] == nil || doc.Components.Schemas["X"] == nil || doc.Components.Schemas["Y"] == nil {
		t.Fatalf("samenvoegen: %s", out)
	}
	out, err = MergeOpenAPI([]byte(`{"openapi":"3.1.0"}`), []byte(extra))
	if err != nil || !strings.Contains(string(out), `"/b"`) || !strings.Contains(string(out), `"Y"`) {
		t.Fatalf("lege basis: %s %v", out, err)
	}
	if _, err := MergeOpenAPI([]byte(`{`), []byte(extra)); err == nil {
		t.Fatal("ongeldige base geeft geen fout")
	}
	if _, err := MergeOpenAPI([]byte(base), []byte(`nope`)); err == nil {
		t.Fatal("ongeldige extra geeft geen fout")
	}
}

func TestRegistryCounterGaugeRender(t *testing.T) {
	r := NewRegistry([]float64{0.5, 1})
	r.Describe("c_total", "een teller", "counter")
	r.Describe("g", "een meter", "gauge")
	r.CounterAdd("c_total", Labels{"b": "2", "a": "1"}, 1)
	r.CounterAdd("c_total", Labels{"a": "1", "b": "2"}, 1)
	r.SetGauge("g", Labels{}, 5)
	r.SetGauge("g", Labels{}, 7)
	want := "# HELP c_total een teller\n# TYPE c_total counter\nc_total{a=\"1\",b=\"2\"} 2\n" +
		"# HELP g een meter\n# TYPE g gauge\ng 7\n"
	if got := r.Render(); got != want {
		t.Fatalf("render:\n%s\nwil:\n%s", got, want)
	}
}

func TestRegistryHistogramIsCumulative(t *testing.T) {
	r := NewRegistry([]float64{0.5, 1})
	r.Describe("h", "duur", "histogram")
	for _, v := range []float64{0.25, 0.5, 5} {
		r.HistogramObserve("h", Labels{"route": "/x"}, v)
	}
	got := r.Render()
	for _, want := range []string{
		"# TYPE h histogram\n",
		`h_bucket{route="/x",le="0.5"} 2` + "\n",
		`h_bucket{route="/x",le="1"} 2` + "\n",
		`h_bucket{route="/x",le="+Inf"} 3` + "\n",
		`h_sum{route="/x"} 5.75` + "\n",
		`h_count{route="/x"} 3` + "\n",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("mist %q in:\n%s", want, got)
		}
	}
}
