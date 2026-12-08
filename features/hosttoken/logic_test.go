package hosttoken

import (
	"strings"
	"testing"
)

func TestNormalizeHostURL(t *testing.T) {
	ok := map[string]string{
		"proxmoxhost":              "https://proxmoxhost:8006",
		"  192.168.1.10 ":          "https://192.168.1.10:8006",
		"192.168.1.10:8007":        "https://192.168.1.10:8007",
		"https://proxmoxhost:8006": "https://proxmoxhost:8006",
		"https://proxmoxhost":      "https://proxmoxhost:8006",
		"https://pve.local:8006/":  "https://pve.local:8006",
		"https://PVE.Local:9000":   "https://pve.local:9000",
		"http://pve:8006":          "http://pve:8006",
	}
	for in, want := range ok {
		got, err := NormalizeHostURL(in)
		if err != nil || got != want {
			t.Errorf("%q: %q, %v (wil %q)", in, got, err, want)
		}
	}
	for _, in := range []string{"", "   ", "ftp://pve", "pve host", "https://", "pve:99999", "https://pve:8006/api?x=1", "https://pve:abc"} {
		if got, err := NormalizeHostURL(in); err == nil {
			t.Errorf("%q moet falen, gaf %q", in, got)
		}
	}
}

func TestValidateSetupInputDefaultsAndErrors(t *testing.T) {
	got, f := ValidateSetupInput(TokenSetupInput{HostURL: "proxmoxhost", AdminPassword: "pw"})
	if len(f) != 0 || got.HostURL != "https://proxmoxhost:8006" || got.AdminUser != "root@pam" ||
		got.User != "fosyx@pve" || got.Role != "FosyxCore" || got.TokenName != "core" {
		t.Fatalf("defaults: %+v %v", got, f)
	}
	_, f = ValidateSetupInput(TokenSetupInput{})
	if f["host_url"] == "" || f["admin_password"] == "" {
		t.Errorf("leeg: %v", f)
	}
	_, f = ValidateSetupInput(TokenSetupInput{HostURL: "h", AdminPassword: "a", AdminToken: "root@pam!x=y"})
	if f["admin_password"] != "Kies één van beide." {
		t.Errorf("beide: %v", f)
	}
	_, f = ValidateSetupInput(TokenSetupInput{HostURL: "h", AdminPassword: "p", User: "geenrealm", Role: "a b", TokenName: "x!y", TrustFingerprint: "zz"})
	for _, k := range []string{"user", "role", "token_name", "trust_fingerprint"} {
		if f[k] == "" {
			t.Errorf("veld %s mist fout: %v", k, f)
		}
	}
	_, f = ValidateSetupInput(TokenSetupInput{HostURL: "h", AdminToken: "zonder-geheim"})
	if f["admin_token"] == "" {
		t.Errorf("token zonder = : %v", f)
	}
}

func TestValidateErrorsNeverContainSecrets(t *testing.T) {
	_, f := ValidateSetupInput(TokenSetupInput{HostURL: "", AdminPassword: "GEHEIM-WW", User: "x"})
	for _, v := range f {
		if strings.Contains(v, "GEHEIM-WW") {
			t.Errorf("geheim in melding: %q", v)
		}
	}
}

func TestPasswordIsNotTrimmed(t *testing.T) {
	got, _ := ValidateSetupInput(TokenSetupInput{HostURL: "h", AdminPassword: " wacht "})
	if got.AdminPassword != " wacht " {
		t.Errorf("wachtwoord gewijzigd: %q", got.AdminPassword)
	}
}

func TestRolePrivilegesHasAllNeededWithoutDuplicates(t *testing.T) {
	got := RolePrivileges()
	seen := map[string]bool{}
	for _, p := range got {
		if seen[p] {
			t.Errorf("dubbel: %s", p)
		}
		seen[p] = true
	}
	for _, p := range ExtraPrivileges {
		if !seen[p] {
			t.Errorf("mist %s", p)
		}
	}
}

func TestTokenIDRedactAndFingerprint(t *testing.T) {
	if TokenIDFor("a@pve", "t") != "a@pve!t" {
		t.Error("token-id")
	}
	if got := RedactSecrets("fout met abc en xyz", "abc", "", "xyz"); got != "fout met *** en ***" {
		t.Errorf("redact: %q", got)
	}
	fp := FormatFingerprint([]byte("x"))
	if len(fp) != 95 || fp != strings.ToUpper(fp) {
		t.Errorf("formaat: %q", fp)
	}
	if NormalizeFingerprint(fp) != strings.ToLower(strings.ReplaceAll(fp, ":", "")) {
		t.Error("normaliseren")
	}
}
