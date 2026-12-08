-- Audit-dienst: index en bewaarbeleid. Draait na het gegenereerde audit.sql (volgorde van naam).
--
-- Groei: audit_events groeit onbeperkt (een regel per gebeurtenis, bij een drukke tenant miljoenen per maand).
-- Bewaartermijn: standaard 24 maanden (wijzigbaar per tenant). Opruimen of partitioneren gebeurt per maand:
-- oude maanden worden als geheel verwijderd (DROP van de maandpartitie, of een beheertaak die per tenant
-- verwijdert op id < <UUIDv7 van de grensdatum> in batches met LIMIT). De API verwijdert nooit regels.
-- Het id is een UUIDv7 (tijd-gesorteerd), dus de index (tenant_id, id) dient bladeren met cursor:
-- WHERE tenant_id = ? AND id < ? ORDER BY id DESC LIMIT ?
CREATE INDEX IF NOT EXISTS ix_audit_events_tenant_id ON audit_events (tenant_id, id);
