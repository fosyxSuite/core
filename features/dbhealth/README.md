# dbhealth — gezondheid van databaseclusters (24 uur historie)

- Collector (achtergrondtaak, alleen met echte DB): elke 15 s per cluster met status RUNNING/DEGRADED/STOPPED, per node één rij in `health_samples` (tenant, uurbucket UTC).
- Proxmox-gegevens (status, CPU, geheugen, schijf) komen van de Core-host (`features/hosts`); master/tserver via HTTP (poort 7000 en 9000).
- Nodestatus: container gestopt = DOWN; tserver niet ALIVE of master onbereikbaar = UNHEALTHY; Proxmox geen antwoord/time-out = UNKNOWN; anders UP.
- Clusterstatus volgt uit de nodes (alle DOWN = STOPPED, één DOWN/UNHEALTHY = DEGRADED, alle UP = RUNNING); UNKNOWN laat hem ongewijzigd; alleen overgangen die `dbclusters.CanTransition` toestaat.
- Statuswijziging van node of cluster: precies één CloudEvent via de outbox (eerst publiceren, daarna opslaan: bij falen volgt een nieuwe poging). Eerste meting van een node geeft geen event.
- `GET /api/v1/databases/clusters/{id}/health` en `.../health/trend?node=&after=` (admin, user; andere tenant = 404).
- Trend: laatste 24 uur, één uurbucket per pagina, cursor `next` = laatst geleverde bucket; ongeldige `after` = 400.
- Opruimen: elke 5 min, batches van 500, ouder dan 24 uur.
- `StatusSource` levert de databasestatus aan `GET /api/v1/monitoring`.
