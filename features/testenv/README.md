# testenv

Haalt de acceptatietest-variabelen voor Proxmox op: TEST_PROXMOX_URL, TEST_PROXMOX_ADMIN, TEST_PROXMOX_PASSWORD.
- Eerst de procesomgeving; ontbrekende of lege waarden komen uit /opt/app/app.env.
- app.env wordt NIET als shell-script gelezen: per regel is alles na het eerste '=' de waarde, letterlijk (geen quotes, $, !, & of ; verwerkt).
- Ontbreekt er een, of is het wachtwoord leeg: ErrNotConfigured ("testomgeving niet ingericht"); dat is geen codefout.
- Het wachtwoord wordt nooit gelogd; Config.String() toont het niet.
- Versturen: URL-gecodeerd of als JSON.
