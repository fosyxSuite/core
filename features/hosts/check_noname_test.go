package hosts

import (
	"strings"
	"testing"
)

// webLinkBody is precies wat link_logic.ts (buildLinkHostInput met lege naam en node) naar check stuurt.
const webLinkBody = `{"naam":"","node":"","adres":"https://pve.local:8006","token_id":"fosyx@pve!core","token_secret":"S3CR3T-TOKEN-WAARDE"}`

// noNodes is een adapter zonder nodelijst: de nodenaam is dan onbekend.
type noNodes struct{ Adapter }

func TestCheckWithEmptyNameFromWebFormIsOK(t *testing.T) {
	h, tok := newHostsAPI(t, &FakeAdapter{Snap: SampleSnapshot()})
	rec := call(h, "POST", "/api/v1/hosts/check", tok["admin"], webLinkBody)
	if rec.Code != 200 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if m := decode(t, rec); m["status"] != "ok" || m["node"] != SampleNodes[0] {
		t.Fatalf("%v", m)
	}
	missing := `{"adres":"pve.local","token_id":"a@pve!b","token_secret":"x"}`
	if rec = call(h, "POST", "/api/v1/hosts/check", tok["admin"], missing); rec.Code != 200 {
		t.Fatalf("zonder naamveld: %d %s", rec.Code, rec.Body)
	}
}

func TestCheckBadAddressIs400NamingAddressNotName(t *testing.T) {
	h, tok := newHostsAPI(t, &FakeAdapter{Snap: SampleSnapshot()})
	for _, adres := range []string{"", "pve local"} {
		body := `{"naam":"","adres":"` + adres + `","token_id":"a@pve!b","token_secret":"x"}`
		rec := call(h, "POST", "/api/v1/hosts/check", tok["admin"], body)
		if rec.Code != 400 {
			t.Fatalf("%q: %d %s", adres, rec.Code, rec.Body)
		}
		s := rec.Body.String()
		if !strings.Contains(s, "adres") || strings.Contains(s, "naam") {
			t.Fatalf("%q: %s", adres, s)
		}
	}
}

func TestCheckRolesUserIs403AnonymousIs401(t *testing.T) {
	h, tok := newHostsAPI(t, &FakeAdapter{Snap: SampleSnapshot()})
	if rec := call(h, "POST", "/api/v1/hosts/check", tok["user"], webLinkBody); rec.Code != 403 {
		t.Fatalf("%d", rec.Code)
	}
	if rec := call(h, "POST", "/api/v1/hosts/check", "", webLinkBody); rec.Code != 401 {
		t.Fatalf("%d", rec.Code)
	}
}

func TestLinkFlowEmptyNameStoresHostWithNodeName(t *testing.T) {
	h, tok := newHostsAPI(t, &FakeAdapter{Snap: SampleSnapshot()})
	if rec := call(h, "POST", "/api/v1/hosts/check", tok["admin"], webLinkBody); rec.Code != 200 {
		t.Fatalf("check %d %s", rec.Code, rec.Body)
	}
	save := strings.Replace(webLinkBody, `"node":""`, `"node":"`+SampleNodes[0]+`"`, 1)
	save = strings.Replace(save, `"naam":""`, `"naam":"`+SampleNodes[0]+`"`, 1)
	if rec := call(h, "POST", "/api/v1/hosts", tok["admin"], save); rec.Code != 201 {
		t.Fatalf("create %d %s", rec.Code, rec.Body)
	}
	rec := call(h, "GET", "/api/v1/hosts", tok["admin"], "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"naam":"`+SampleNodes[0]+`"`) {
		t.Fatalf("lijst %d %s", rec.Code, rec.Body)
	}
}

func TestCreateWithoutNameFallsBackToNodeOrNamesField(t *testing.T) {
	h, tok := newHostsAPI(t, &FakeAdapter{Snap: SampleSnapshot()})
	rec := call(h, "POST", "/api/v1/hosts", tok["admin"], webLinkBody)
	if rec.Code != 201 || decode(t, rec)["naam"] != SampleNodes[0] {
		t.Fatalf("terugval: %d %s", rec.Code, rec.Body)
	}
	h2, tok2 := newHostsAPIWith(t, Runtime{Adapter: noNodes{&FakeAdapter{Snap: SampleSnapshot()}}, Key: testKey})
	rec = call(h2, "POST", "/api/v1/hosts", tok2["admin"], webLinkBody)
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "naam") {
		t.Fatalf("zonder nodenaam: %d %s", rec.Code, rec.Body)
	}
	if rec = call(h2, "POST", "/api/v1/hosts", tok2["admin"], goodBody); rec.Code != 201 {
		t.Fatalf("met naam: %d %s", rec.Code, rec.Body)
	}
}
