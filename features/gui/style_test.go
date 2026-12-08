package gui

import (
	"strings"
	"testing"
)

// Hersteld: "/" is nu de TypeScript-app (geen schil) en "/modules" is voor admin een redirect;
// de serverschil (kop, menu, uitlogknop) bestaat alleen nog op de 403-pagina.
func pagesFor(t *testing.T) map[string]string {
	t.Helper()
	e := newEnv()
	admin := e.login(t, "beheer", "admin")
	user := e.login(t, "jan", "user")
	return map[string]string{
		"login": e.do("GET", "/login", "", nil).Body.String(),
		"start": e.do("GET", "/", admin, nil).Body.String(),
		"user":  e.do("GET", "/", user, nil).Body.String(),
		"403":   e.do("GET", "/modules", user, nil).Body.String(),
	}
}

func TestEveryPageLoadsStylesheet(t *testing.T) {
	for name, b := range pagesFor(t) {
		if !strings.Contains(b, `href="/gui/static/gui.css"`) {
			t.Errorf("%s laadt de stylesheet niet", name)
		}
	}
}

func TestShellHasHeaderWithRoleNavigation(t *testing.T) {
	p := pagesFor(t)
	b := p["403"]
	if !strings.Contains(b, "<header") || !strings.Contains(b, `<nav aria-label="Hoofdmenu">`) {
		t.Error("403 mist kop met menu")
	}
	if strings.Index(b, "</header>") < strings.Index(b, "<nav") {
		t.Error("403: menu staat niet in de kop")
	}
	if strings.Contains(p["user"], `href="/modules"`) || strings.Contains(b, `href="/modules"`) {
		t.Error("user ziet het beheerdersmenu")
	}
}

func TestButtonsAreRealButtonsWithClasses(t *testing.T) {
	p := pagesFor(t)
	if !strings.Contains(p["403"], `<button type="button" class="btn btn-secondary" id="logout">`) {
		t.Error("uitloggen is geen echte knop")
	}
	if !strings.Contains(p["login"], `<button type="submit" class="btn btn-primary"`) {
		t.Error("inloggen is geen primaire knop")
	}
}

func TestFieldsHaveLabelsAndNoticesAreStyled(t *testing.T) {
	b := pagesFor(t)["login"]
	for _, s := range []string{`for="username"`, `for="password"`, `class="notice error`} {
		if !strings.Contains(b, s) {
			t.Errorf("login mist %q", s)
		}
	}
	if !strings.Contains(pagesFor(t)["403"], `class="notice error`) {
		t.Error("melding mist huisstijlklasse")
	}
}

func TestStylesheetFollowsHuisstijl(t *testing.T) {
	css := e2(t, "/gui/static/gui.css")
	for _, s := range []string{
		"--fosyx-color-primary:#5928a2", "--fosyx-color-secondary:#00615a", "Georgia",
		".btn-primary", ".btn-danger", ".btn-secondary", "button:hover", ":focus-visible",
		".notice", "max-width: 46rem", "prefers-reduced-motion",
	} {
		if !strings.Contains(css, s) {
			t.Errorf("gui.css mist %q", s)
		}
	}
}

func TestNoRawDataInPages(t *testing.T) {
	for name, b := range pagesFor(t) {
		for _, bad := range []string{"[object Object]", "undefined", "NaN", "<no value>"} {
			if strings.Contains(b, bad) {
				t.Errorf("%s toont %q", name, bad)
			}
		}
	}
}
