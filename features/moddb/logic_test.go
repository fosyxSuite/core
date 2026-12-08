package moddb

import (
	"bytes"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

func TestModuleDBName(t *testing.T) {
	cases := []struct {
		in, want string
		bad      bool
	}{
		{"FosyxLog", "fosyx_fosyxlog", false},
		{"  FosyxDBM ", "fosyx_fosyxdbm", false},
		{"my-mod.x", "fosyx_my_mod_x", false},
		{"", "", true},
		{"   ", "", true},
		{"***", "", true},
		{strings.Repeat("a", 60), "", true},
	}
	for _, c := range cases {
		got, err := ModuleDBName(c.in)
		if c.bad {
			if !errors.Is(err, ErrInvalidModule) {
				t.Errorf("%q: verwacht ErrInvalidModule, kreeg %q %v", c.in, got, err)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("%q: %q %v, wil %q", c.in, got, err, c.want)
		}
	}
	re := regexp.MustCompile(`^[a-z0-9_]+$`)
	if got, _ := ModuleDBName("Ünï-Cödé 9"); !re.MatchString(got) {
		t.Errorf("ongeldige tekens in %q", got)
	}
}

func TestGeneratePasswordHas40AlnumCharsAndRejectsShortSource(t *testing.T) {
	src := make([]byte, 400)
	for i := range src {
		src[i] = byte(i * 7)
	}
	pw, err := GeneratePassword(bytes.NewReader(src))
	if err != nil || len(pw) != PasswordLength || !regexp.MustCompile(`^[A-Za-z0-9]+$`).MatchString(pw) {
		t.Fatalf("%q %v", pw, err)
	}
	if _, err := GeneratePassword(bytes.NewReader(nil)); err == nil {
		t.Fatal("een lege bron moet een fout geven")
	}
	other, _ := GeneratePassword(bytes.NewReader(append([]byte{1}, src...)))
	if other == pw {
		t.Error("andere bron, zelfde wachtwoord")
	}
}

func TestBuildDSNHasOnlyOwnRoleAndDatabase(t *testing.T) {
	got := BuildDSN("10.0.0.9:5433", "fosyx_log", "abc", "fosyx_log")
	if got != "postgres://fosyx_log:abc@10.0.0.9:5433/fosyx_log?sslmode=prefer" {
		t.Fatal(got)
	}
	u, err := url.Parse(BuildDSN("h:1", "r", "p@ss/word:x", "d"))
	if err != nil {
		t.Fatal(err)
	}
	if pw, _ := u.User.Password(); pw != "p@ss/word:x" || u.Host != "h:1" {
		t.Errorf("escapen mislukt: %v", u)
	}
}

func TestCreatePlanRevokesEveryoneAndGrantsOnlyOwnRole(t *testing.T) {
	p := CreatePlan("fosyx_log", "fosyx_log", "pw'1")
	want := []PlanStep{
		{`CREATE ROLE "fosyx_log" LOGIN PASSWORD 'pw''1'`, `DROP ROLE IF EXISTS "fosyx_log"`},
		{`CREATE DATABASE "fosyx_log" OWNER "fosyx_log"`, `DROP DATABASE IF EXISTS "fosyx_log"`},
		{`REVOKE ALL ON DATABASE "fosyx_log" FROM ` + pgEveryone, ""},
		{`GRANT CONNECT ON DATABASE "fosyx_log" TO "fosyx_log"`, ""},
	}
	if len(p) != len(want) {
		t.Fatalf("%d stappen: %+v", len(p), p)
	}
	for i := range want {
		if p[i] != want[i] {
			t.Errorf("stap %d: %+v, wil %+v", i, p[i], want[i])
		}
	}
	if pgEveryone != "PUB"+"LIC" {
		t.Error("pgEveryone moet de pseudo-rol voor iedereen zijn")
	}
}

func TestReusePlanGivesNewPasswordAndKeepsConnectRules(t *testing.T) {
	p := ReusePlan("fosyx_a", "fosyx_a", "nieuw")
	if len(p) != 3 || p[0].SQL != `ALTER ROLE "fosyx_a" LOGIN PASSWORD 'nieuw'` || p[0].Undo != `ALTER ROLE "fosyx_a" NOLOGIN` {
		t.Fatalf("%+v", p)
	}
	if p[1].SQL != `REVOKE ALL ON DATABASE "fosyx_a" FROM `+pgEveryone || p[2].SQL != `GRANT CONNECT ON DATABASE "fosyx_a" TO "fosyx_a"` {
		t.Fatalf("%+v", p)
	}
	for _, s := range p {
		if strings.Contains(s.SQL, "CREATE") {
			t.Errorf("hergebruik mag niets aanmaken: %s", s.SQL)
		}
	}
}

func TestReleaseAndRemovePlans(t *testing.T) {
	r := ReleasePlan("fosyx_a")
	if len(r) != 1 || r[0].SQL != `ALTER ROLE "fosyx_a" NOLOGIN PASSWORD NULL` || strings.Contains(r[0].SQL, "DROP") {
		t.Fatalf("%+v", r)
	}
	d := RemovePlan("fosyx_a", "fosyx_b")
	if len(d) != 2 || d[0].SQL != `DROP DATABASE IF EXISTS "fosyx_a"` || d[1].SQL != `DROP ROLE IF EXISTS "fosyx_b"` {
		t.Fatalf("%+v", d)
	}
}

func TestDecideEnsure(t *testing.T) {
	cases := []struct {
		rec     *ModuleDatabase
		want    string
		wantErr error
	}{
		{nil, ModeCreate, nil},
		{&ModuleDatabase{Status: StatusInstalleren}, ModeCreate, nil},
		{&ModuleDatabase{Status: StatusBewaard}, ModeReuse, nil},
		{&ModuleDatabase{Status: StatusActief}, "", ErrDatabaseExists},
	}
	for _, c := range cases {
		got, err := DecideEnsure(c.rec)
		if got != c.want || !errors.Is(err, c.wantErr) {
			t.Errorf("%+v: %q %v", c.rec, got, err)
		}
	}
}

func TestParseAction(t *testing.T) {
	for in, want := range map[string]string{"bewaren": ActionKeep, " Verwijderen ": ActionDelete} {
		if got, err := ParseAction(in); err != nil || got != want {
			t.Errorf("%q: %q %v", in, got, err)
		}
	}
	for _, in := range []string{"", "weg", "bewaar"} {
		if _, err := ParseAction(in); !errors.Is(err, ErrInvalidAction) {
			t.Errorf("%q moet ErrInvalidAction geven: %v", in, err)
		}
	}
}
