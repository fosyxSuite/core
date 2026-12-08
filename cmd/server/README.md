# Server (cmd/server)

Eén binary. Configuratie via omgevingsvariabelen: PORT, DB_DSN, JWT_SECRET, REDIS_URL, DATA_DIR.
Voorbeeldconfiguratie: `env.example` in deze map (kopieer naar `.env`).

## Beginaccounts (inloggen)
- `TEST_ACCOUNTS` ("naam:wachtwoord:rol,…") maakt accounts aan of werkt ze bij. Een bestaand account krijgt bij elke
  opstart het wachtwoord uit de omgeving terug, en rol en blokkade worden hersteld.
- `BOOTSTRAP_ADMIN_USER` en `BOOTSTRAP_ADMIN_PASSWORD` maken de eerste admin aan.
- TESTMODUS (`TEST_MODE=1|true` of `APP_ENV=test`) zonder ingestelde wachtwoorden gebruikt deze standaardwaarden:
  - `test-admin` / `Admin-Demo-123` (rol admin, de enige admin)
  - `test-user` / `User-Demo-123` (rol user)
- Buiten de testmodus is er GEEN standaardwachtwoord. Zonder ingesteld wachtwoord wordt het beginaccount niet aangemaakt
  of aangepast, en de app logt een waarschuwing (nooit met wachtwoord). Inloggen met de standaardwaarden geeft dan 401.
- `/api/v1/users/{id}` (GET, PATCH, DELETE) is alleen voor de rol admin: zonder token 401, als user 403.
