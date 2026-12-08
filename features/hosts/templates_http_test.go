package hosts

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// tplAPI start de API met een nep-Proxmox en registreert één host (id 1).
func tplAPI(t *testing.T, fake *FakeAdapter) (http.Handler, map[string]string) {
	t.Helper()
	h, tok := newHostsAPI(t, fake)
	if rec := call(h, "POST", "/api/v1/hosts", tok["admin"], goodBody); rec.Code != 201 {
		t.Fatalf("host aanmaken: %d %s", rec.Code, rec.Body)
	}
	return h, tok
}

const (
	tplListPath = "/api/v1/hosts/1/templates"
	tplDownPath = "/api/v1/hosts/1/templates/download"
	tplDownBody = `{"template":"` + tplFile + `","storage":"local"}`
)

func TestHTTPTemplatesListIsFilteredAndHasNoSecret(t *testing.T) {
	h, tok := tplAPI(t, tplFake())
	rec := call(h, "GET", tplListPath+"?q=DEBIAN", tok["admin"], "")
	var list []map[string]any
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &list) != nil || len(list) != 1 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if list[0]["naam"] != tplFile || list[0]["versie"] != "12.7-1" || list[0]["omschrijving"] != "Debian 12" || list[0]["grootte"] == nil {
		t.Fatalf("%v", list[0])
	}
	if strings.Contains(rec.Body.String(), "S3CR3T") {
		t.Fatal("token zichtbaar")
	}
	rec = call(h, "GET", tplListPath, tok["admin"], "")
	list = nil
	if rec.Code != 200 || json.Unmarshal(rec.Body.Bytes(), &list) != nil || len(list) != 2 {
		t.Fatalf("lege q geeft alles: %d %s", rec.Code, rec.Body)
	}
}

func TestHTTPTemplateDownloadIs202ThenAlreadyPresentIs200(t *testing.T) {
	fake := tplFake()
	h, tok := tplAPI(t, fake)
	rec := call(h, "POST", tplDownPath, tok["admin"], tplDownBody)
	m := decode(t, rec)
	if rec.Code != 202 || m["status"] != "started" || m["task_id"] != "UPID:pve:0001:download" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	fake.TplPresent["local"] = []string{TemplateVolID("local", tplFile)}
	rec = call(h, "POST", tplDownPath, tok["admin"], tplDownBody)
	m = decode(t, rec)
	if rec.Code != 200 || m["status"] != "already_present" || m["task_id"] != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if len(fake.Downloads) != 1 {
		t.Fatalf("tweede keer is er opnieuw gedownload: %+v", fake.Downloads)
	}
}

func TestHTTPTemplateInputErrorsAre400WithFields(t *testing.T) {
	h, tok := tplAPI(t, tplFake())
	rec := call(h, "POST", tplDownPath, tok["admin"], `{"template":"","storage":""}`)
	f, _ := decode(t, rec)["fields"].(map[string]any)
	if rec.Code != 400 || f["template"] == nil || f["storage"] == nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	rec = call(h, "POST", tplDownPath, tok["admin"], `{"template":"bestaat-niet.tar.zst","storage":"local"}`)
	f, _ = decode(t, rec)["fields"].(map[string]any)
	if rec.Code != 400 || f["template"] == nil {
		t.Fatalf("onbekende template: %d %s", rec.Code, rec.Body)
	}
	rec = call(h, "POST", tplDownPath, tok["admin"], `{"template":"`+tplFile+`","storage":"nvme"}`)
	f, _ = decode(t, rec)["fields"].(map[string]any)
	if rec.Code != 400 || f["storage"] == nil {
		t.Fatalf("onbekende storage: %d %s", rec.Code, rec.Body)
	}
}

func TestHTTPTemplatesUnknownHostIs404(t *testing.T) {
	h, tok := tplAPI(t, tplFake())
	if rec := call(h, "GET", "/api/v1/hosts/9/templates", tok["admin"], ""); rec.Code != 404 {
		t.Errorf("lijst: %d", rec.Code)
	}
	if rec := call(h, "POST", "/api/v1/hosts/9/templates/download", tok["admin"], tplDownBody); rec.Code != 404 {
		t.Errorf("download: %d", rec.Code)
	}
}

func TestHTTPTemplatesProxmoxProblemsAre502WithReadableCode(t *testing.T) {
	fake := tplFake()
	h, tok := tplAPI(t, fake)
	fake.AppsE = ErrHostUnreachable
	rec := call(h, "GET", tplListPath, tok["admin"], "")
	if rec.Code != 502 || decode(t, rec)["code"] != "host_onbereikbaar" {
		t.Fatalf("onbereikbaar: %d %s", rec.Code, rec.Body)
	}
	fake.AppsE = nil
	fake.DownE = ErrTokenInvalid
	rec = call(h, "POST", tplDownPath, tok["admin"], tplDownBody)
	m := decode(t, rec)
	msg, _ := m["error"].(string)
	if rec.Code != 502 || m["code"] != "token_rechten" || !strings.Contains(msg, "Datastore.AllocateTemplate") || strings.Contains(rec.Body.String(), "S3CR3T") {
		t.Fatalf("rechten: %d %s", rec.Code, rec.Body)
	}
}

func TestHTTPTemplatesUserIs403AndAnonymousIs401(t *testing.T) {
	h, tok := tplAPI(t, tplFake())
	for _, c := range [][3]string{{"GET", tplListPath, ""}, {"POST", tplDownPath, tplDownBody}} {
		if rec := call(h, c[0], c[1], tok["user"], c[2]); rec.Code != 403 {
			t.Errorf("user %v: %d", c[:2], rec.Code)
		}
		for _, bad := range []string{"", "ongeldig"} {
			if rec := call(h, c[0], c[1], bad, c[2]); rec.Code != 401 {
				t.Errorf("token %q %v: %d", bad, c[:2], rec.Code)
			}
		}
	}
}
