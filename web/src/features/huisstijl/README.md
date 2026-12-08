# huisstijl (frontend) — @fosyx/ui

Gedeelde UI-bibliotheek voor alle Fosyx-apps (webcomponenten, geen afhankelijkheden). Versie staat in package.json en `UI_VERSION`.
- `index.ts`: `defineFosyxElements()`, `ensureStyles()` en de exports.
- `types.ts`: typen en vaste teksten. `logic.ts`: pure beslissingen (stubs), getest in `logic.test.ts`.
- `components.ts`: de elementen; `menu.ts`: open/sluiten/toetsenbord van menu's; `dom.ts`: kleine DOM-hulpjes.
- App-menu: alleen apps uit het register waarvoor `access` recht geeft; `Geen beschikbare apps` of `Apps konden niet worden geladen` zonder links.
- Gebruikersmenu: Profiel, Taal, Tijdzone, Tenant, Uitloggen; kiezen roept de actie van de host aan.
- CSS komt van Fosyx Core: /assets/fosyx-tokens.css, fosyx-fonts.css, fosyx-components.css (Go: features/huisstijl).
- `pages.ts`: voorbeeldscherm `#/huisstijl-voorbeeld` (voor admin en user). Menu-structuur: docs/huisstijl.md.
