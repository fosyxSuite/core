# storage — objectopslag achter de interface `Storage`

- `Storage` (types.go): Put, Get, Delete, List, Versions, Usage, SetQuota; elke bewerking krijgt een tenant-id.
- `DiskStorage` (disk.go, disk_quota.go) is de CE-variant. Een EE-variant (SeaweedFS) implementeert dezelfde interface.
- Layout: `<datamap>/storage/<tenant>/<sha256 van pad>/v000001.bin` + `v000001.json` (metadata).
- Elke Put maakt een nieuwe versie; oudere versies blijven bewaard. Upload via tmp-bestand + hernoemen.
- Pad: niet leeg, max 512 tekens, geen `..`, niet absoluut, geen NUL → anders `ErrOngeldigPad`.
- Een andere tenant ziet een object niet: `ErrNietGevonden`. Quotum per tenant standaard 1 GiB (`STORAGE_QUOTA_BYTES`).
- HTTP (http.go, handgeschreven omdat de body rauwe bytes is): `/api/v1/storage`, alleen admin, tenant uit de context.
  PUT/GET/DELETE `/objects/{pad...}` (`?versie=N`), GET `/objects?prefix&limit&offset`, GET `/objects/{pad}/versies`, GET `/quota`.
- Statussen: 201 put, 204 delete, 400 ongeldig pad/versie/query, 404 onbekend of andere tenant, 413 quotum vol,
  403 geen tenant of geblokkeerde tenant (tenantcontext), 401/403 token/rol via Protect.
- Een pad met `..` in de URL wordt door ServeMux omgeleid; de handler geeft 400 als hij het toch krijgt.
- Een object dat op `/versies` eindigt is via GET niet los te lezen (die route geeft de versielijst).
