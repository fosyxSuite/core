package tenants

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"fosyx-platform/features/auth"
)

const goodPW = "Geheim12345!"

type guardFixture struct {
	authStore auth.Store
	store     Store
	blocked   Tenant
	active    Tenant
}

func newGuardFixture(t *testing.T) guardFixture {
	t.Helper()
	old := auth.PasswordIterations
	auth.PasswordIterations = 1000
	t.Cleanup(func() { auth.PasswordIterations = old })
	ctx := context.Background()
	f := guardFixture{authStore: auth.NewMemStore(), store: NewMemStore()}
	f.blocked = Tenant{Name: "B", Slug: "blocked", Status: StatusBlocked, CreatedAt: testNow}
	f.active = Tenant{Name: "A", Slug: "active", Status: StatusActive, CreatedAt: testNow}
	for _, tn := range []*Tenant{&f.blocked, &f.active} {
		if err := f.store.CreateTenant(ctx, tn); err != nil {
			t.Fatal(err)
		}
	}
	hash := auth.HashPassword(goodPW, []byte("zoutzoutzout1234"))
	users := []auth.User{
		{TenantID: f.blocked.ID, Username: "jan", PasswordHash: hash, Role: "user", CreatedAt: testNow},
		{TenantID: f.active.ID, Username: "piet", PasswordHash: hash, Role: "user", CreatedAt: testNow},
		{TenantID: 0, Username: "boss", PasswordHash: hash, Role: "admin", CreatedAt: testNow},
		{TenantID: 4242, Username: "wees", PasswordHash: hash, Role: "user", CreatedAt: testNow},
	}
	for i := range users {
		if err := f.authStore.CreateUser(ctx, &users[i]); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

func TestLoginBlockedTable(t *testing.T) {
	f := newGuardFixture(t)
	cases := []struct {
		name, user, pw string
		want           bool
	}{
		{"geblokkeerde tenant, juist wachtwoord", "jan", goodPW, true},
		{"naam wordt genormaliseerd: hoofdletters", "JAN", goodPW, true},
		{"naam wordt genormaliseerd: spaties", "  jan ", goodPW, true},
		{"naam wordt genormaliseerd: beide", " Jan\t", goodPW, true},
		{"fout wachtwoord lekt niets", "jan", "fout", false},
		{"onbekende gebruiker", "nobody", goodPW, false},
		{"actieve tenant", "piet", goodPW, false},
		{"tenant 0 (seed)", "boss", goodPW, false},
		{"onbekende tenant", "wees", goodPW, false},
	}
	for _, c := range cases {
		got, err := LoginBlocked(context.Background(), f.authStore, f.store, c.user, c.pw)
		if err != nil || got != c.want {
			t.Errorf("%s: kreeg %v, %v", c.name, got, err)
		}
	}
}

func guarded(f guardFixture, seen *string) http.Handler {
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*seen = string(b)
		w.WriteHeader(http.StatusOK)
	})
	return GuardLogin(next, f.authStore, f.store)
}

func postLogin(h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestGuardLoginBlockedIs403AndNextNotCalled(t *testing.T) {
	f := newGuardFixture(t)
	var seen string
	rec := postLogin(guarded(f, &seen), "POST", loginPath, `{"username":" JAN ","password":"`+goodPW+`"}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("verwacht 403, kreeg %d", rec.Code)
	}
	if seen != "" {
		t.Error("next mag niet aangeroepen zijn")
	}
}

func TestGuardLoginPassesOnAndRestoresBody(t *testing.T) {
	f := newGuardFixture(t)
	cases := map[string]string{
		"actieve tenant":  `{"username":"piet","password":"` + goodPW + `"}`,
		"fout wachtwoord": `{"username":"jan","password":"fout"}`,
		"kapotte json":    `{"username":`,
		"lege body":       ``,
	}
	for name, body := range cases {
		var seen string
		rec := postLogin(guarded(f, &seen), "POST", loginPath, body)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: kreeg %d", name, rec.Code)
		}
		if seen != body {
			t.Errorf("%s: body niet hersteld: %q", name, seen)
		}
	}
}

func TestGuardLoginIgnoresOtherRoutes(t *testing.T) {
	f := newGuardFixture(t)
	var seen string
	body := `{"username":"jan","password":"` + goodPW + `"}`
	if rec := postLogin(guarded(f, &seen), "GET", loginPath, body); rec.Code != http.StatusOK {
		t.Errorf("GET: %d", rec.Code)
	}
	if rec := postLogin(guarded(f, &seen), "POST", "/api/v1/auth/password", body); rec.Code != http.StatusOK {
		t.Errorf("ander pad: %d", rec.Code)
	}
}
