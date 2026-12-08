package huisstijl

// Typen en constanten van de stijlgids-pagina (GET /stijlgids). Geen logica.

// Themanamen zoals ze in data-fosyx-theme staan.
const (
	ThemeLight = "light"
	ThemeDark  = "dark"
)

// Groepen waarin tokens op de pagina staan (volgorde = volgorde op de pagina).
const (
	GroupColor      = "kleur"
	GroupTypography = "typografie"
	GroupSpace      = "ruimte"
	GroupShape      = "vorm"
	GroupOther      = "overig"
)

// MissingText is de tekst bij een token zonder waarde.
const MissingText = "ontbreekt"

// WCAG AA voor lopende tekst.
const MinTextContrast = 4.5

// TokenRow is één token met zijn waarde per thema.
// Gedeelde tokens (shared) hebben in beide thema's dezelfde waarde.
type TokenRow struct {
	Name         string // zonder prefix, bv. "color-primary"
	Group        string // een van de Group-constanten
	Light, Dark  string
	LightMissing bool // waarde ontbreekt of is leeg in het lichte thema
	DarkMissing  bool
}

// ColorPair is een tekst-op-achtergrondcombinatie (tokennamen) die AA moet halen.
type ColorPair struct{ Fg, Bg string }

// AAPairs zijn de combinaties die de componenten echt gebruiken.
var AAPairs = []ColorPair{
	{"color-text", "color-background"}, {"color-text", "color-surface"}, {"color-text", "color-surface-raised"},
	{"color-text-muted", "color-background"}, {"color-text-muted", "color-surface"}, {"color-text-muted", "color-surface-raised"},
	{"color-primary", "color-background"}, {"color-primary", "color-surface"},
	{"color-secondary", "color-background"}, {"color-secondary", "color-surface"},
	{"color-on-fill", "color-primary"}, {"color-on-fill", "color-secondary"}, {"color-on-fill", "color-error"},
	{"color-on-fill", "color-success"}, {"color-on-fill", "color-warning"}, {"color-on-fill", "color-info"},
}

// ComponentIgnore zijn selectors in fosyx-components.css die geen component zijn (hulpklassen van het voorbeeldscherm).
var ComponentIgnore = []string{"fx-sr", "fx-demo", "fx-demo-body", "fx-demo-main", "fx-row"}

// AppIconFunctions zijn de Fosyx-apps waarvan de stijlgids het app-icoon toont (zie AppIconSVG).
var AppIconFunctions = []string{"Core", "Log", "Data", "DBM", "ERP", "CRM", "Search", "AI", "Installer"}

// UserMenuLabels zijn de vaste items van het gebruikersmenu, in volgorde (zie menu.md).
var UserMenuLabels = []string{"Profiel", "Taal", "Tijdzone", "Tenant", "Uitloggen"}

// Section is een onderdeel van de pagina en een regel in de inhoudsopgave.
type Section struct{ ID, Title string }

// Sections zijn de acht secties, in volgorde.
var Sections = []Section{
	{"kleuren", "Kleuren"}, {"typografie", "Typografie"}, {"ruimte-en-vormen", "Ruimte en vormen"},
	{"logo-en-app-iconen", "Logo en app-iconen"}, {"lettertypen", "Lettertypen"}, {"iconen", "Iconen"},
	{"menu", "Menu"}, {"componenten", "Componenten"},
}

// TextStyle is een tekststijl met voorbeeldtekst.
type TextStyle struct{ Label, Class, Tag, Sample string }

// LogoView is een logo-variant op een licht of donker vlak.
type LogoView struct{ Title, URL, Plate string }

// AppIconView is een app-icoon.
type AppIconView struct{ Name, URL string }

// ButtonDemo is één knop in één toestand.
type ButtonDemo struct {
	Label, Variant, State, Class string
	Disabled                     bool
}

// PageData is alles wat het sjabloon nodig heeft.
type PageData struct {
	Sections   []Section
	Colors     []TokenRow
	Typography []TokenRow
	Spacing    []TokenRow
	Shapes     []TokenRow // vormen en overige tokens
	Fonts      []FontFace
	TextStyles []TextStyle
	Logos      []LogoView
	AppIcons   []AppIconView
	MenuIcons  []string
	UserMenu   []string
	Buttons    []ButtonDemo
}
