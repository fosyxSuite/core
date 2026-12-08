# logs — CE-logging op schijf achter FosyxLog

- `FosyxLog` (types.go) is de leveranciersneutrale interface; `DiskLog` (disk.go) is de CE-variant. EE (OpenSearch + S3) gebruikt dezelfde API.
- `POST /api/v1/logs` (admin): één regel `{time (RFC 3339), source, text, tenant_id?}` → 201 na fsync op schijf.
- `GET /api/v1/logs` (admin): filters `from` (incl.), `until` (excl.), `source` (exact), `text` (deel, hoofdletterongevoelig), `tenant_id?`.
- Tenant = tenantcontext van het request. Een afwijkend `tenant_id` → 403, zonder lees- of schrijfactie.
- Fouten: 400 ongeldige invoer of zoekgrens (from >= until), 403 andere tenant of rol user, 401 geen token, 503 opslag of lezen mislukt of schijflimiet bereikt.
- Opslag: `<LOG_DIR>/<tenant>/<YYYY-MM-DD>.jsonl` (UTC-dag van de regel); `retention` per tenant (dagen).
- Env: `LOG_DIR` (standaard DATA_DIR/logs), `LOG_RETENTION_DAYS` (30), `LOG_MAX_BYTES` (1 GiB; totaal van alle .jsonl).
- Opruimronde (`Sweep`) bij start en elk uur: regels met leeftijd >= bewaartermijn worden fysiek herschreven of verwijderd.
- Backend wordt gezet met `SetBackend` (door `Start`); zonder backend geven de acties 503.
- Conformiteit: `conformance_test.go` (neutraal, alleen HTTP) + `conformance_ce_test.go` (opstelling).
