package storage

import (
	"errors"
	"strings"
	"testing"
)

func TestValidatePath(t *testing.T) {
	cases := []struct {
		in string
		ok bool
	}{
		{"a.txt", true}, {"dir/sub/a.txt", true}, {"a..b", true}, {strings.Repeat("é", 512), true},
		{"", false}, {"..", false}, {"a/../b", false}, {"a\\..\\b", false}, {"/etc/passwd", false},
		{"\\x", false}, {"C:/x", false}, {"a\x00b", false}, {strings.Repeat("a", 513), false},
	}
	for _, c := range cases {
		err := ValidatePath(c.in)
		if c.ok && err != nil {
			t.Errorf("%q: %v", c.in, err)
		}
		if !c.ok && !errors.Is(err, ErrOngeldigPad) {
			t.Errorf("%q: verwacht ErrOngeldigPad, kreeg %v", c.in, err)
		}
	}
}

func TestValidateTenant(t *testing.T) {
	for _, ok := range []string{"a", "acme-1", "T_2"} {
		if err := ValidateTenant(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "a/b", "..", "a b", strings.Repeat("a", 65)} {
		if err := ValidateTenant(bad); !errors.Is(err, ErrOngeldigPad) {
			t.Errorf("%q: %v", bad, err)
		}
	}
}

func TestObjectDirName(t *testing.T) {
	a, b := ObjectDirName("a"), ObjectDirName("a/b")
	if len(a) != 64 || a == b || a != ObjectDirName("a") || a != strings.ToLower(a) {
		t.Fatalf("a=%q b=%q", a, b)
	}
}

func TestVersionNames(t *testing.T) {
	d, m := VersionFileNames(12)
	if d != "v000012.bin" || m != "v000012.json" {
		t.Fatalf("%q %q", d, m)
	}
	for in, want := range map[string]int{"v000002.json": 2, "v000123.json": 123} {
		if v, ok := ParseVersionMeta(in); !ok || v != want {
			t.Errorf("%q = %d,%v", in, v, ok)
		}
	}
	for _, in := range []string{"v000002.bin", ".tmp-123", "x.json", "v000000.json", "v1.json"} {
		if _, ok := ParseVersionMeta(in); ok {
			t.Errorf("%q hoort niet te parsen", in)
		}
	}
}

func TestNextVersion(t *testing.T) {
	if NextVersion(nil) != 1 || NextVersion([]int{1, 2}) != 3 || NextVersion([]int{2, 5}) != 6 {
		t.Fatal("NextVersion")
	}
}

func TestPageInfos(t *testing.T) {
	var in []ObjectInfo
	for _, p := range []string{"b/2", "a/1", "b/1", "b/3", "c"} {
		in = append(in, ObjectInfo{Path: p, Version: 1})
	}
	r := PageInfos(in, "b/", 2, 1)
	if r.Total != 3 || r.Limit != 2 || r.Offset != 1 || len(r.Items) != 2 || r.Items[0].Path != "b/2" || r.Items[1].Path != "b/3" {
		t.Fatalf("%+v", r)
	}
	if r := PageInfos(in, "", 0, -3); r.Limit != DefaultLimit || r.Offset != 0 || len(r.Items) != 5 || r.Items[0].Path != "a/1" {
		t.Fatalf("%+v", r)
	}
	if r := PageInfos(in, "", 5000, 0); r.Limit != MaxLimit {
		t.Fatalf("limit %d", r.Limit)
	}
	if r := PageInfos(nil, "x", 10, 50); r.Items == nil || len(r.Items) != 0 || r.Total != 0 {
		t.Fatalf("%+v", r)
	}
}
