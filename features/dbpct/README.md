# dbpct — commando's in LXC-containers uitvoeren (allowlist)
- Voert `pct exec` (en intern `pct push`) uit voor het databasebeheer van Core. Alleen admin: POST /api/v1/hosts/{id}/containers/{vmid}/exec {program, args} → {exit_code, output, truncated}. Geen scherm.
- Volgorde: beleid (400, niets naar Proxmox) → host bestaat (404) → Proxmox-koppeling van de host antwoordt via `Adapter.Check` (502) → uitvoeren.
- Allowlist: vaste programma's (`AllowedPrograms`, kale naam) én per programma vaste opties (`AllowedOptions`); een andere optie is `ErrNotAllowed`. Argumenten zonder streepje (paden, subcommando's) zijn vrij.
- Geen shell: argumenten zijn een lijst voor `exec.Command`. Argumenten met `;` `|` `&` `$(` backtick `>` `<` of een regeleinde zijn `ErrShellMeta`. VMID: 100..999999999.
- Pad (push): absoluut, geen `..`, tekens `A-Za-z0-9._/+-`. Uitvoer is begrensd op `MaxOutput`; geheimen en het API-token zijn gemaskeerd in uitvoer, fouten en log.
- `Runner` krijgt de host-`Conn` (hosts). `SystemRunner` draait `pct` lokaal: dat werkt alleen als Core op de Proxmox-node draait (Proxmox heeft geen REST-endpoint voor exec in een LXC). Een SSH-variant past achter dezelfde interface.
- Tests gebruiken `FakeRunner` (registreert aanroepen, voert niets uit) en `hosts.FakeAdapter`. Een geweigerde aanvraag bereikt Proxmox en de runner nooit.
- Gebruikt door de databasestories (#3807, #3809, #3811) via `Executor.Do(ctx, conn, Command)`.
