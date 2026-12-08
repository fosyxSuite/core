# ybcatalog
Ingebouwde catalogus van YugabyteDB-releases: volledige versie (met buildnummer) → download-URL.
- `All()` nieuwste eerst; `Default()` is de nieuwste; `URL(version)` zoekt exact (bv. "2025.1" bestaat niet).
- Het checksumbestand staat op `<url>.sha` en bevat SHA-1 (40 hex) of SHA-256 (64 hex); dbinstall controleert.
- Gebruikt door dbsizing (versielijst voor de wizard) en dbinstall (downloads).
- Nieuwe release toevoegen = één regel bovenaan `All()` (en controleer dat de URL HTTP 200 geeft).
