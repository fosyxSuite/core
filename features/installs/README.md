# installs — module installeren op een Proxmox-host als LXC-container

- `POST /api/v1/modules/{naam}/install` {host, versie} (alleen admin): antwoordt 202 met `{id, status, bestaand}`; de installatie loopt als achtergrondtaak. `host` is het host-id of de naam.
- `GET /api/v1/modules/{naam}/install[?id=]`: status (wacht, bezig, klaar, mislukt), `voortgang` (%), `stap` en `log`; zonder installatie `null`.
- Naam en versie moeten in de catalogus staan (anders 404), de host moet geregistreerd zijn (404); ontbrekend host/versie is 400. Dan wordt niets aangemaakt.
- Wacht, bezig of klaar voor dezelfde module en host: geen tweede container, antwoord 200 met het bestaande id (`bestaand: true`). Na `mislukt` start een POST een nieuwe installatie.
- Wachtrij: Redis-lijst `installs:queue` (`KVQueue`); `Run` (worker.go) haalt één id per keer op en roept `Process` aan.
- Stappen: container aanmaken, installeren, starten, health-check (max. 10 pogingen, 3 s tussenpoos op `http://<ip>:8080/health`, 200 = klaar).
- Mislukt een stap of antwoordt /health niet: container verwijderd (rollback), modulestatus hersteld (`installed_modules` wijzigt pas na een geslaagde health-check), status mislukt, het log noemt de stap.
- Aanname: elke module is een kant-en-klaar LXC-sjabloon `fosyx-<naam>-<versie>.tar.zst` op `PROXMOX_TEMPLATE_STORAGE` (standaard local). "Installeren" stelt de containerconfiguratie af, want Proxmox kan geen commando's in een LXC uitvoeren.
- Opslag voor de container: `PROXMOX_ROOTFS_STORAGE` (local-lvm), netwerk `PROXMOX_BRIDGE` (vmbr0, DHCP).
- De Proxmox-laag zit achter `Provisioner` (provisioner.go): `ProxmoxProvisioner` (echt) en `FakeProvisioner` (tests).
- Zonder database draait alleen de API (geheugenopslag); de werker start alleen met database en Redis.
- Nog niet: afhankelijkheden eerst installeren, registratie via `registration`, opruimen van installaties die bij een herstart op "bezig" bleven.
