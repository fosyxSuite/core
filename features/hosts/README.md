# hosts — meerdere Proxmox-hosts beheren, capaciteit en monitoring
- Admin beheert meerdere hosts naast elkaar (alleen rol admin, 401/403 anders): POST/GET /api/v1/hosts, GET/DELETE /{id}, GET /{id}/containers, GET /{id}/history, GET /overview, POST /check.
- Toevoegen: validatie (400 per veld: leeg, label > 50, naam bestaat al hoofdletterongevoelig), node (leeg = eerste; onbekend = 400 veld node), dan Check (422 token_ongeldig, 502 host_onbereikbaar; 10 s). Bij een fout wordt niets opgeslagen. POST /check test zonder opslaan.
- De gekozen node (Host.Node, Conn.Node) geldt voor alle capaciteits-, container-, template- en monitoringaanroepen.
- Verwijderen: 409 host_in_gebruik met de applicatielijst in de tekst als Runtime.InUse applicaties meldt (bedrading in cmd/server/hostuse.go); anders 204 en het versleutelde token is weg. Containers op Proxmox blijven.
- GET /overview ververst alle hosts live (parallel): offline hosts bovenaan, laatst bekende gegevens + laatst_gezien, niet in de totalen. GET /hosts blijft een array (met label, node, capaciteit).
- History: rrddata timeframe=hour naar procenten per minuut; een offline host geeft status offline en geen punten (geen 5xx).
- Proxmox-laag achter `Adapter` (optioneel NodeLister, HistoryAdapter): `ProxmoxAPI` en `FakeAdapter` (PROXMOX_FAKE=1 in testmodus).
- Token_secret: AES-256-GCM (HOSTS_TOKEN_KEY); nooit in antwoorden, logs of foutmeldingen.
- ErrMaxOneHost bestaat nog als ongebruikte constante; geen endpoint geeft hem meer.
