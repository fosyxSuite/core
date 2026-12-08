# dbclusters — databaseclusters: datamodel, statusmachine, levenscyclus en provisioning
- Tabellen `db_clusters` en `db_nodes` (PostgreSQL), per tenant. Entiteiten staan in spec.yaml; indexen maakt schema.go.
- Lezen (admin en user): GET /api/v1/databases/clusters (keyset: limit, after) en GET .../{id} (met nodes). Alleen eigen tenant; andere tenant is 404. Nooit een wachtwoord in een antwoord.
- Alleen admin: POST .../{id}/start (202), .../stop (202), DELETE .../{id}, POST .../{id}/nodes/{node}/start|stop (202), POST .../{id}/databases {database,user} (201, {database,user,password,host,port}).
- Start alleen vanuit STOPPED; stop vanuit RUNNING/DEGRADED; verwijderen behalve PROVISIONING/DELETING (anders 409). Node start: node STOPPED en cluster DEGRADED/STOPPED; node stop: node niet STOPPED en cluster RUNNING/DEGRADED. Clusterstatus volgt uit de nodes.
- Proxmox loopt alleen via Core-hosts (hosts.Store, ConnFor, Adapter.Check) en `pct` via de dbpct-runner (PctPower). Host onbereikbaar of stap mislukt: 502; oude status blijft, of FAILED als er al iets gewijzigd is.
- Provisioning: namen via ValidateIdent (400) en QuoteIdent; cluster niet RUNNING of naam bestaat al: 409. Wachtwoord alleen in het antwoord, nooit opgeslagen of gelogd.
- Aanname: de Core-host is de eerste (enige) host; SQL loopt naar het IP van een RUNNING node op poort 5433.
- Runtime (hosts, Power, SQL, Rand) staat achter interfaces (runtime.go); tests gebruiken nepimplementaties.
- Naam: 1-63 tekens, letters, cijfers en '-'; dubbel is hoofdletterongevoelig. Statusovergangen: `transitions` in logic.go.
