package gui

import "html/template"

const (
	// RoleAdmin is de rol die beheerpagina's mag zien.
	RoleAdmin = "admin"
	// CookieName is de sessiecookie van de GUI; de waarde is het sessietoken uit /api/v1/auth/login.
	CookieName = "fosyx_sessie"
	// LoginPath is het inlogscherm.
	LoginPath = "/login"
)

// PageDef beschrijft een GUI-pagina.
type PageDef struct {
	Path      string
	Title     string
	AdminOnly bool
}

// Decision is de uitkomst van de toegangscontrole: Status 200, 302 (met Redirect) of 403.
type Decision struct {
	Status   int
	Redirect string
}

// MenuItem is een regel in het zijmenu. Icon is de naam van een inline icoon in de template.
type MenuItem struct {
	Label  string
	Href   string
	Icon   string
	Active bool
}

// ShellData is de invoer van de templates "shell" en "login".
// Page is "start", "modules" of "verboden". Het sessietoken staat nooit in de paginadata.
type ShellData struct {
	Title    string
	Page     string
	Username string
	Initial  string
	Role     string
	Menu     []MenuItem
	Message  template.HTML
}

var (
	// PageStart is de startpagina (elke ingelogde gebruiker).
	PageStart = PageDef{Path: "/", Title: "Start"}
	// PageModules is de installatiepagina (alleen admin; inhoud volgt in #3715).
	PageModules = PageDef{Path: "/modules", Title: "Modules", AdminOnly: true}
)
