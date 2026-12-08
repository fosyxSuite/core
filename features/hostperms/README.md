# hostperms — Proxmox-rechten van het host-token controleren en herstellen

- Alleen admin. `GET /api/v1/hosts/{id}/permissions` toont per benodigd recht (o.a. Datastore.AllocateTemplate) of het aanwezig is, plus `ontbrekend`.
- `POST /api/v1/hosts/{id}/permissions/fix` met `{sleutel}` (SSH-privésleutel) óf `{wachtwoord}` (root): Core voert via SSH
  `pveum role modify <rol> --privs <bestaande + ontbrekende>` uit, controleert opnieuw en hervat wachtende installaties.
- Beide of geen van beide meegegeven: 400, geen SSH. SSH-fout: 502 `ssh_mislukt`. Recht blijft ontbreken: 502 `rechten_ontbreken`, niet hervat.
- Sleutel en wachtwoord leven alleen in het geheugen van het verzoek: nooit in database, logs, audit, events of foutmeldingen (`Redact`).
- Na een geslaagde SSH-uitvoering komt er een auditregel (actor, host, actie, zonder geheim).
- Proxmox-koppeling komt uit features/hosts (`hosts.ConnFor`); de SSH-client en de rechtenlezer staan achter interfaces (`SSHRunner`, `PermSource`).
- Frontend: paneel in web/src/features/hosts/perms_view.ts (hosts-scherm en wizard).
