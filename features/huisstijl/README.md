# Fosyx-huisstijl

`tokens.json` is de bron voor `fosyx-tokens.css`, het gedeelde stylesheet voor Fosyx-apps.
Licht is het standaardthema. `data-fosyx-theme` kiest expliciet `light` of `dark`.
De generator schrijft alle variabelen in beide themablokken uit.
Voer `go run ./cmd/fosyx-tokens features/huisstijl/tokens.json features/huisstijl/fosyx-tokens.css` uit vanuit de reporoot.
Een invoerfout laat het bestaande stylesheet intact.
Zie [de huisstijlgids](huisstijl.md) voor de kleurparen, de focusrand, het logo, de iconen en de lettertypen.
Zie [menu.md](menu.md) voor de standaardmenu's: positie, volgorde en naamgeving van de items.
`brand/` bevat het logo (kleur, wit, zwart), de favicon en de menu-iconen als eigen SVG's, zonder lettertypen of externe bestanden.
`brand.go` vult het app-icoonsjabloon in: `AppIconSVG("CRM")` geeft het icoon van FosyxCRM.
`fonts.go`: lettertypen = de systeemstack (`--fosyx-font-sans` in `fosyx-tokens.css`); er worden geen woff2-bestanden meegeleverd en er is geen `go:embed fonts`.
`Mount(mux)` serveert `/assets/fosyx-fonts.css` (alleen systeemstack, geen `@font-face`) en `/assets/fosyx-tokens.css` vanaf dezelfde origin.
UI-bibliotheek: `web/src/features/huisstijl/lib/` (webcomponenten en `components.css`); voorbeeldscherm op `#/voorbeeld`.
**Stijlgids**: publieke pagina `GET /stijlgids` (`stijlgids*.go`, `stijlgids/`). Ze leest `tokens.json`, de menu-icoon-sprite en
`AppIconFunctions` uit; nieuwe tokens en iconen verschijnen vanzelf. Een nieuwe selector in `fosyx-components.css` moet een voorbeeld in
`stijlgids/page.html` krijgen (`TestEveryComponentSelectorHasADemo`). Alleen tokens, geen inline stijl; thema in `localStorage["fosyx-theme"]`.
