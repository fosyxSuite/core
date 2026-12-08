# audit — centrale audit-dienst
- Regel: id (UUIDv7-tekst), tenant_id, actor, action, entity, entity_id, occurred_at (UTC), request_id, ip.
- POST/GET /api/v1/audit/events, alleen admin. Actor, tenant, tijd, request_id en ip komen uit de context, niet uit de body.
- Alleen toevoegen: PUT/PATCH/DELETE op /events/{id} geven 405.
- Bladeren met cursor: `after` = `next` uit de vorige respons; respons {items, next}; geen total, geen OFFSET.
- Filters: actor, action, entity, entity_id, from, tot (RFC3339). Ongeldig → 400 met uitleg per veld.
- limit: standaard 50, maximaal 200 (NormalizeLimit).
- Elke query bevat tenant_id en LIMIT (BuildEventQuery in query.go). Eigen tenant only.
- AuditLogger (logger.go) is de interne API voor het platform: actor "system" zonder ingelogde gebruiker.
- Groei en bewaartermijn: zie migrations/audit_index.sql.
