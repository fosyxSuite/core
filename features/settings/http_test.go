package settings

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fosyx-platform/platform"
)

type fakeMods map[string]bool

func (f fakeMods) Installed(context.Context) (map[string]bool, error) { return f, nil }

type fakeMover struct {
	err   error
	calls int
}

func (f *fakeMover) Move(context.Context, Settings, Settings) error {
	f.calls++
	return f.err
}

func newH(mods map[string]bool, mv Mover) handlers {
	return handlers{repo: NewMemRepo(), mods: fakeMods(mods), mover: mv}
}

func call(h handlers, method, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "/api/v1/settings/platform", strings.NewReader(body))
	w := httptest.NewRecorder()
	if method == http.MethodGet {
		h.get(w, r)
	} else {
		h.put(w, r)
	}
	return w
}

func TestGetDefaults(t *testing.T) {
	w := call(newH(nil, &fakeMover{}), "GET", "")
	b := w.Body.String()
	if w.Code != 200 || !strings.Contains(b, `"local_storage":true`) || !strings.Contains(b, `"local_logging":true`) || !strings.Contains(b, `"edition":"community"`) {
		t.Fatalf("%d %s", w.Code, b)
	}
}

func TestPutPartialKeepsOtherFields(t *testing.T) {
	h := newH(both, &fakeMover{})
	if w := call(h, "PUT", `{"local_storage":false}`); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	s, _ := h.repo.Load(context.Background())
	if s.LocalStorage || !s.LocalLogging || s.Edition != "community" {
		t.Fatalf("%+v", s)
	}
}

func TestPutMissingModuleIs409AndUnchanged(t *testing.T) {
	h := newH(nil, &fakeMover{})
	w := call(h, "PUT", `{"local_logging":false}`)
	s, _ := h.repo.Load(context.Background())
	if w.Code != 409 || !strings.Contains(w.Body.String(), "FosyxLog ontbreekt") || !s.LocalLogging {
		t.Fatalf("%d %s %+v", w.Code, w.Body.String(), s)
	}
}

func TestPutInvalidIs400AndUnchanged(t *testing.T) {
	h := newH(both, &fakeMover{})
	for _, b := range []string{`{"local_storage":"ja"}`, `{"edition":"gold"}`, ``, `{kapot`} {
		if w := call(h, "PUT", b); w.Code != 400 {
			t.Errorf("%q: %d", b, w.Code)
		}
	}
	if s, _ := h.repo.Load(context.Background()); s != Defaults() {
		t.Fatalf("%+v", s)
	}
}

func TestEnterpriseNeedsModules(t *testing.T) {
	h := newH(map[string]bool{"fosyxstorage": true}, &fakeMover{})
	w := call(h, "PUT", `{"edition":"enterprise"}`)
	if w.Code != 409 || !strings.Contains(w.Body.String(), "FosyxLog ontbreekt") {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	if s, _ := h.repo.Load(context.Background()); s.Edition != "community" {
		t.Fatal("editie gewijzigd")
	}
}

func TestEnterpriseWithMover(t *testing.T) {
	mv := &fakeMover{}
	h := newH(both, mv)
	if w := call(h, "PUT", `{"edition":"enterprise"}`); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	s, _ := h.repo.Load(context.Background())
	if mv.calls != 1 || s.Edition != "enterprise" || s.LocalStorage || s.LocalLogging {
		t.Fatalf("%d %+v", mv.calls, s)
	}
	if w := call(h, "PUT", `{"local_storage":true}`); w.Code != 409 {
		t.Fatalf("enterprise + true: %d", w.Code)
	}
}

func TestMoverFailureIs503AndNothingSaved(t *testing.T) {
	h := newH(both, &fakeMover{err: errors.New("stuk")})
	if w := call(h, "PUT", `{"edition":"enterprise"}`); w.Code != 503 {
		t.Fatal(w.Code)
	}
	if s, _ := h.repo.Load(context.Background()); s != Defaults() {
		t.Fatalf("%+v", s)
	}
}

func TestUnavailableMoverMessage(t *testing.T) {
	h := newH(both, unavailableMover{})
	w := call(h, "PUT", `{"edition":"enterprise"}`)
	if w.Code != 503 || !strings.Contains(w.Body.String(), "overzetten nog niet beschikbaar") {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
}

func TestMountDoesNotPanicWithoutDBOrAuth(t *testing.T) {
	Mount(http.NewServeMux(), platform.Deps{})
	Mount(http.NewServeMux(), platform.Deps{Auth: &platform.Auth{}})
	if len(installedFromStore(context.Background(), nil)) != 0 {
		t.Fatal("verwacht geen modules")
	}
}
