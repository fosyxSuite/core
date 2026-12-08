package hostperms

import (
	"reflect"
	"strings"
	"testing"
)

func TestRequiredPrivilegesIncludeTemplateAndAreCopies(t *testing.T) {
	r := RequiredPrivileges()
	found := false
	for _, p := range r {
		if p == "Datastore.AllocateTemplate" {
			found = true
		}
	}
	if !found {
		t.Fatal("Datastore.AllocateTemplate ontbreekt in de lijst")
	}
	r[0] = "x"
	if RequiredPrivileges()[0] == "x" {
		t.Error("RequiredPrivileges deelt zijn slice")
	}
}

func TestMissingPrivileges(t *testing.T) {
	all := RequiredPrivileges()
	if got := MissingPrivileges(all); got == nil || len(got) != 0 {
		t.Errorf("alles aanwezig: %#v, wil lege niet-nil lijst", got)
	}
	if got := MissingPrivileges(nil); !reflect.DeepEqual(got, all) {
		t.Errorf("niets aanwezig: %v", got)
	}
	have := append([]string{"Extra.Recht"}, all[:2]...)
	have = append(have, all[3:]...)
	if got := MissingPrivileges(have); !reflect.DeepEqual(got, []string{"Datastore.AllocateTemplate"}) {
		t.Errorf("één ontbreekt: %v", got)
	}
	if got := MissingPrivileges([]string{"datastore.audit"}); len(got) != len(all) {
		t.Errorf("hoofdlettergevoelig verwacht: %v", got)
	}
}

func TestBuildStatus(t *testing.T) {
	all := RequiredPrivileges()
	st := BuildStatus(PermInfo{Role: "FosyxCore", Effective: all[:2]})
	if st.Rol != "FosyxCore" || st.Compleet || len(st.Rechten) != len(all) || len(st.Ontbrekend) != len(all)-2 {
		t.Fatalf("status: %+v", st)
	}
	if !st.Rechten[0].Aanwezig || st.Rechten[2].Recht != "Datastore.AllocateTemplate" || st.Rechten[2].Aanwezig {
		t.Errorf("rechten: %+v", st.Rechten[:3])
	}
	full := BuildStatus(PermInfo{Effective: all})
	if !full.Compleet || full.Ontbrekend == nil || len(full.Ontbrekend) != 0 {
		t.Errorf("compleet: %+v", full)
	}
}

func TestValidateFixInput(t *testing.T) {
	key := "-----BEGIN OPENSSH PRIVATE KEY-----\nabc\n-----END OPENSSH PRIVATE KEY-----"
	cases := []struct {
		name   string
		in     FixInput
		fields []string
	}{
		{"alleen sleutel", FixInput{Sleutel: key}, nil},
		{"alleen wachtwoord", FixInput{Wachtwoord: "geheim"}, nil},
		{"geen van beide", FixInput{}, []string{"sleutel"}},
		{"alleen spaties", FixInput{Sleutel: "  ", Wachtwoord: " "}, []string{"sleutel"}},
		{"beide", FixInput{Sleutel: key, Wachtwoord: "x"}, []string{"sleutel", "wachtwoord"}},
		{"geen sleutel", FixInput{Sleutel: "hallo"}, []string{"sleutel"}},
	}
	for _, c := range cases {
		got := ValidateFixInput(c.in)
		if got == nil || len(got) != len(c.fields) {
			t.Errorf("%s: %v", c.name, got)
			continue
		}
		for _, f := range c.fields {
			if got[f] == "" {
				t.Errorf("%s: veld %s zonder uitleg: %v", c.name, f, got)
			}
		}
	}
}

func TestMergePrivilegesKeepsExistingAndAppends(t *testing.T) {
	ex := []string{"VM.Audit", "Sys.Audit"}
	got := MergePrivileges(ex, []string{"Datastore.AllocateTemplate", "VM.Audit", ""})
	if !reflect.DeepEqual(got, []string{"VM.Audit", "Sys.Audit", "Datastore.AllocateTemplate"}) {
		t.Errorf("got %v", got)
	}
	if !reflect.DeepEqual(ex, []string{"VM.Audit", "Sys.Audit"}) {
		t.Error("invoer gewijzigd")
	}
	if got := MergePrivileges(nil, nil); len(got) != 0 {
		t.Errorf("leeg: %v", got)
	}
}

func TestBuildPveumCommand(t *testing.T) {
	got, err := BuildPveumCommand("FosyxCore", []string{"VM.Audit", "Datastore.AllocateTemplate"})
	if err != nil || got != "pveum role modify FosyxCore --privs VM.Audit,Datastore.AllocateTemplate" {
		t.Errorf("got %q err %v", got, err)
	}
	bad := []struct {
		role  string
		privs []string
	}{
		{"x; rm -rf /", []string{"VM.Audit"}},
		{"", []string{"VM.Audit"}},
		{"Rol", nil},
		{"Rol", []string{"VM.Audit;id"}},
		{"Rol", []string{"a b"}},
		{"Rol", []string{"$(id)"}},
	}
	for _, b := range bad {
		if _, err := BuildPveumCommand(b.role, b.privs); err == nil {
			t.Errorf("verwacht fout voor %q %v", b.role, b.privs)
		}
	}
}

func TestSSHAddr(t *testing.T) {
	ok := map[string]string{
		"https://pve1:8006":        "pve1:22",
		"192.168.1.10:8006":        "192.168.1.10:22",
		"pve":                      "pve:22",
		"https://[fe80::1]:8006":   "[fe80::1]:22",
		"https://pve1.local:8006/": "pve1.local:22",
	}
	for in, want := range ok {
		if got, err := SSHAddr(in); err != nil || got != want {
			t.Errorf("%q: got %q err %v, wil %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "   ", "https://"} {
		if _, err := SSHAddr(in); err == nil {
			t.Errorf("verwacht fout voor %q", in)
		}
	}
}

func TestRedactMasksSecretsAndKeyLines(t *testing.T) {
	key := "-----BEGIN OPENSSH PRIVATE KEY-----\nAAAAB3NzaC1yc2EAAAADAQABAAAB\n-----END OPENSSH PRIVATE KEY-----"
	text := "auth mislukt met wachtwoord hunter2hunter en regel AAAAB3NzaC1yc2EAAAADAQABAAAB"
	got := Redact(text, key, "hunter2hunter", "")
	for _, leak := range []string{"hunter2hunter", "AAAAB3NzaC1yc2EAAAADAQABAAAB"} {
		if strings.Contains(got, leak) {
			t.Errorf("%q lekt in %q", leak, got)
		}
	}
	if !strings.Contains(got, "***") || !strings.Contains(got, "auth mislukt") {
		t.Errorf("got %q", got)
	}
	if Redact("niets", "") != "niets" {
		t.Error("leeg geheim moet tekst ongemoeid laten")
	}
}
