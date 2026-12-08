# gateway — APISIX-routering per app

- Admin beheert een register van apps (naam, upstream, versie). Opslag: JSON-lijst onder Redis-sleutel `gateway:apps`
  via platform.KeyValueStore (MemoryKV in tests). Geen SQL, geen tabellen, geen migraties.
- POST/GET /api/v1/gateway/apps en DELETE /api/v1/gateway/apps/{name}: alleen admin (user = 403, zonder token = 401).
- Naam: alleen kleine letters, cijfers en streepjes (400 met "name: ..."). Upstream: http(s)://host[:poort], zonder pad.
  Versie: `v<getal>`, standaard v1. Dubbele naam geeft 409.
- GET /api/v1/gateway/apisix-config (register.go, admin) geeft `application/yaml`: een APISIX-standalone apisix.yaml.
  Per app een route `/<naam>/<versie>/*`, host api.fosyx.com, upstream, auth-plugin, limit-count (100 per 60 s), proxy-rewrite.
- Auth-plugin: openid-connect als FOSYXID_ISSUER gezet is, anders jwt-auth. Route-id = `app-<naam>` (uniek).
- ValidateConfig controleert de eigen uitvoer (structuur, verplichte velden, unieke route-ids) met een kleine
  YAML-subsetparser (alleen stdlib); APISIX zelf is er niet in de tests.
- apisix.example.yaml is de uitvoer voor app "id" (http://id:8080); een test houdt hem gelijk aan de generator.
