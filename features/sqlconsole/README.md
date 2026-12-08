# sqlconsole — SQL-console voor databaseclusters (alleen admin)
- Endpoints onder /api/v1/databases/sqlconsole: POST /sessions, POST /sessions/{id}/query, DELETE /sessions/{id}, GET /history.
- Alleen admin: user geeft 403, anoniem 401, en dan wordt er geen verbinding gemaakt.
- Cluster moet RUNNING of DEGRADED zijn en bij de eigen tenant horen (anders 409 / 404). Database en gebruiker standaard die van het cluster; gebruiker alleen de clustergebruiker of `yugabyte`.
- Het wachtwoord komt uit db_clusters.password_cipher (hosts.DecryptSecret) en staat nooit in antwoord, audit of log (RedactSecret).
- Query: standaard 1000 rijen (truncated=true), time-out 30 s (max 300 s). Een SQL-fout is 200 met status ERROR.
- Sessies zijn van één gebruiker (andere gebruiker: 404); idle sessies sluiten na 15 min (CONSOLE_IDLE_MINUTES, max 240).
- Audit via audit.Store: sqlconsole.open, sqlconsole.query, sqlconsole.close; Detail is JSON met cluster_id, database, user, status, rows, duration_ms en sql (masker en max 1000 tekens).
- Geschiedenis (tabel sqlconsole_history) per gebruiker en cluster, nieuwste eerst, cursor `after`.
- Runtime (clusters, geheim openen, verbinding, audit, sessies) staat achter interfaces in runtime.go; tests gebruiken nepimplementaties.
