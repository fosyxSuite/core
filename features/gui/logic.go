package gui

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Decide bepaalt de toegang tot een pagina. Regels: niet ingelogd (loggedIn=false)
// -> Decision{Status: 302, Redirect: LoginPath}; ingelogd, p.AdminOnly en role != RoleAdmin
// -> Decision{Status: 403}; anders Decision{Status: 200}. Rol vergelijken hoofdlettergevoelig, exact.
func Decide(loggedIn bool, role string, p PageDef) Decision {
	if !loggedIn {
		return Decision{Status: 302, Redirect: LoginPath}
	}
	if p.AdminOnly && role != RoleAdmin {
		return Decision{Status: 403}
	}
	return Decision{Status: 200}
}

// MenuFor geeft het zijmenu voor de rol, in vaste volgorde. Altijd eerst
// {Label: "Start", Href: "/", Icon: "home"}; daarna alleen voor RoleAdmin
// {Label: "Modules", Href: "/modules", Icon: "modules"}. Active is true voor het item waarvan Href gelijk is aan
// activePath (exact; "/" dus alleen bij "/"). Geen enkel ander item is actief.
func MenuFor(role, activePath string) []MenuItem {
	menu := []MenuItem{
		{
			Label:  "Start",
			Href:   "/",
			Icon:   "home",
			Active: activePath == "/",
		},
	}
	if role == RoleAdmin {
		menu = append(menu, MenuItem{
			Label:  "Modules",
			Href:   "/modules",
			Icon:   "modules",
			Active: activePath == "/modules",
		})
	}
	return menu
}

func WantsJSON(accept string) bool {
	a := strings.ToLower(accept)
	return strings.Contains(a, "application/json") && !strings.Contains(a, "text/html")
}

// Initial geeft de eerste letter van de gebruikersnaam in hoofdletters (na TrimSpace; werkt op runes,
// dus ook voor "émile" -> "É"). Een lege naam geeft "?".
func Initial(username string) string {
	s := strings.TrimSpace(username)
	if s == "" {
		return "?"
	}
	r, _ := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r))
}
