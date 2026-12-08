# license

Gedeelde, offline bibliotheek voor getekende licentiesleutels (Ed25519, alleen stdlib) plus de uitgever-API voor Fosyx zelf.

- Sleutelformaat: `base64url(payload-json).base64url(handtekening)`; `Verify` werkt offline en kent geen intrekking.
- CLI `fosyx-license` (keygen, issue, verify) gebruikt dezelfde functies (cli.go, logic_cli.go).
- API (alleen rol admin): POST/GET `/api/v1/licenses`, GET `/api/v1/licenses/{id}`, POST `/api/v1/licenses/{id}/revoke`.
- Uitgeven werkt alleen met `LICENSE_PRIVATE_KEY` (pad naar PEM of de PEM zelf); anders 503 `{"error":"..."}`. De CE-container levert hem niet mee.
- Ongeldige invoer geeft 400 met uitleg per veld (customer, expires_at, max_nodes). Vervaldatum is `YYYY-MM-DD` (einde van die dag, UTC).
- Metadata staat in Redis (`kvstore.go`): `0:license:<id>`, teller `0:license:seq`, lijst `0:license:ids` (nieuwste vooraan).
- Een lijst of GET toont nooit de privésleutel; wel de uitgegeven licentiesleutel (admin-only).
- Intrekken (`revoke`) is alleen een registratie: status `revoked`, `revoked_at` blijft bij herhaling gelijk.
- Status: `revoked` boven `expired` boven `active`.
- Tests: logic_test.go, logic_issue_test.go, cli_test.go, actions_test.go, http_test.go.
