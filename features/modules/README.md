# modules — catalogus van Fosyx-modules

- Vaste catalogus in `catalog.json` (go:embed): naam, versie (semver), beschrijving, edities (CE/EE), afhankelijkheden, mvp_klaar.
- Core zelf staat NIET in de catalogus. Databasebeheer (voorheen FosyxDBM) is onderdeel van Core en dus geen module meer: de databasedienst is altijd aanwezig en geen enkele module hangt ervan af.
- `Start()` laadt en valideert de catalogus (kring, onbekende afhankelijkheid, ongeldige semver, dubbele naam); bij een fout start de server niet.
- Geïnstalleerd = rij in tabel `installed_modules` (eigen PostgreSQL-database van Core). Namen zijn hoofdletterongevoelig.
- `ResolveInstall` geeft de installatievolgorde (afhankelijkheden eerst, module laatst, alleen wat nog niet geïnstalleerd is) en `ontbrekend`.
- installeerbaar = mvp_klaar; anders staat de reden in `reden`.
- GET /api/v1/modules en GET /api/v1/modules/{naam} voor admin en user; POST/PUT/PATCH/DELETE op die twee paden geven 405 (mount.go). Onbekende module (ook FosyxDBM) geeft 404.
- Installeren zelf: feature `installs` (POST/GET /api/v1/modules/{naam}/install, #3674); onbekende module geeft 404, niet-admin 403. Die feature schrijft de rij in `installed_modules` na een geslaagde health-check. Scherm: #3715.
