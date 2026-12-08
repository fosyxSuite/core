# dbinstall — YugabyteDB-cluster installeren (stap 1-7)
- `POST /api/v1/databases/clusters` (admin) {host, naam, nodes, ...}: maakt cluster (PROVISIONING), nodes, `InstallJob` en operatie (type `db_install`) en antwoordt 202 `{id, cluster_id, status, bestaand}`. De operatie draait op de achtergrond.
- Stappen (vast, allemaal hervatbaar): Containers aanmaken, Systeeminstellingen, YugabyteDB installeren, Eerste node starten, Overige nodes joinen, Gezondheid controleren, Database en gebruiker aanmaken. Na stap 7 is de operatie DONE en het cluster RUNNING.
- Alles via Core: templates en Proxmox via `hosts.Adapter` (host uit `hosts`), containers via `Containers`, commando's via `dbpct.Executor` (pct exec/push). Debian-12-template: lokaal nieuwste kiezen, anders downloaden en wachten op de taak.
- Idempotent: dezelfde `idempotency_key`, of dezelfde naam op dezelfde host bij een lopende/klare operatie, geeft dezelfde operatie terug (`bestaand: true`).
- Fout: operatie FAILED met reden "<stap>: <melding>" (één regel, zonder geheimen). Opnieuw proberen = `POST /api/v1/operations/{id}/retry`; opruimen = `.../databases/operations/{id}/cleanup` (containers weg, cluster en nodes weg, operatie CLEANED); bewaren = `.../keep`.
- `Runtime` (runtime.go) bundelt alle koppelingen; tests gebruiken de nepimplementaties uit fake.go. `Catalog` levert de stappen aan `operations.Mount`.
- Zonder database (geheugenopslag) delen deze feature en `operations` hun opslag niet; in productie wel (zelfde database).
