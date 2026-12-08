package modules

// CatalogEntry is één module in de catalogus (zoals in catalog.json).
type CatalogEntry struct {
	Naam             string   `json:"naam"`
	Versie           string   `json:"versie"` // semver, bv. 1.2.0
	Beschrijving     string   `json:"beschrijving"`
	Edities          []string `json:"edities"`          // "CE" en/of "EE"
	Afhankelijkheden []string `json:"afhankelijkheden"` // namen van andere catalogusmodules (Core telt niet mee)
	MVPKlaar         bool     `json:"mvp_klaar"`
}

// ModuleView is wat de API teruggeeft per module. Lijsten zijn nooit nil (JSON [] i.p.v. null).
type ModuleView struct {
	Naam                string   `json:"naam"`
	Versie              string   `json:"versie"`
	Beschrijving        string   `json:"beschrijving"`
	Edities             []string `json:"edities"`
	Afhankelijkheden    []string `json:"afhankelijkheden"`
	MVPKlaar            bool     `json:"mvp_klaar"`
	Geinstalleerd       bool     `json:"geinstalleerd"`
	Installeerbaar      bool     `json:"installeerbaar"`
	Reden               string   `json:"reden,omitempty"` // waarom installeren nog niet kan; leeg als installeerbaar
	Ontbrekend          []string `json:"ontbrekend"`
	Installatievolgorde []string `json:"installatievolgorde"`
}

// ModulePage is het antwoord van GET /api/v1/modules.
type ModulePage struct {
	Items []ModuleView `json:"items"`
	Total int          `json:"total"`
}

// MsgNotMVPReady is de reden voor een module met mvp_klaar=false.
const MsgNotMVPReady = "nog niet beschikbaar: de module is nog niet MVP-klaar"
