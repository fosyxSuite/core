package hosttoken

import (
	"strings"
	"testing"
)

func indexOfCall(calls []string, want string) int {
	for i, c := range calls {
		if c == want {
			return i
		}
	}
	return -1
}

func TestSetupOnCleanHostSucceedsInOneGo(t *testing.T) {
	s := newScene(t)
	res, err := s.run(s.input())
	if err != nil {
		t.Fatalf("schone host: %v", err)
	}
	if res.TokenID != "fosyx@pve!core" || res.TokenSecret == "" {
		t.Fatalf("resultaat: %+v", res)
	}
}

func TestTokenListNotRequestedBeforeUserExists(t *testing.T) {
	s := newScene(t)
	if _, err := s.run(s.input()); err != nil {
		t.Fatal(err)
	}
	calls := s.f.calls
	create := indexOfCall(calls, "POST /access/users")
	first := indexOfCall(calls, "GET /access/users/fosyx@pve/token")
	if create < 0 {
		t.Fatalf("gebruiker niet aangemaakt: %v", calls)
	}
	if first >= 0 && first < create {
		t.Errorf("token opgevraagd voor het bestaan van de gebruiker: %v", calls)
	}
	if indexOfCall(calls, "GET /access/users") > create {
		t.Errorf("GET /access/users moet vóór het aanmaken: %v", calls)
	}
}

func TestExistingUserTokenStillChecked(t *testing.T) {
	s := newScene(t)
	s.f.users["fosyx@pve"] = true
	s.f.tokens["fosyx@pve!core"] = "oud"
	if _, err := s.run(s.input()); err != ErrTokenExists {
		t.Fatalf("verwacht ErrTokenExists, kreeg %v", err)
	}
	if s.f.count("GET /access/users/fosyx@pve/token") == 0 {
		t.Error("token-lijst is niet opgevraagd terwijl de gebruiker bestaat")
	}
}

func TestWithDefaultRealm(t *testing.T) {
	cases := map[string]string{"root": "root@pam", "root@pam": "root@pam", "beheer@pve": "beheer@pve", " root ": "root@pam", "": ""}
	for in, want := range cases {
		if got := WithDefaultRealm(in); got != want {
			t.Errorf("WithDefaultRealm(%q) = %q, wil %q", in, got, want)
		}
	}
}

func TestAdminWithoutRealmSendsRootAtPam(t *testing.T) {
	s := newScene(t)
	in := s.input()
	in.AdminUser = "root"
	if _, err := s.run(in); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range s.f.raw {
		if strings.Contains(r, "username=root%40pam") {
			found = true
		}
	}
	if !found {
		t.Errorf("username root@pam niet verstuurd: %v", s.f.raw)
	}
}
