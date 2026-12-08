# auth — inloggen, me, uitloggen en gebruikersbeheer
- POST /api/v1/auth/login {username,password} → 200 {token, expires_in, role}. Token is ondoorzichtig (64 hex). Foute inlog of geblokkeerd account: 401.
- Sessie staat in Redis (platform.SaveSession) onder de SHA-256 van het token, met TTL (AUTH_TOKEN_TTL_SECONDS, standaard 3600).
- GET /api/v1/auth/me; POST /api/v1/auth/logout → 204. Zonder/ongeldig/verlopen token geeft Protect 401.
- Rollen zijn precies admin en user. Wachtwoorden: PBKDF2-HMAC-SHA256.
- GET/PATCH/DELETE /api/v1/users/{id} alleen admin; laatste actieve admin blokkeren/degraderen/verwijderen → 409; blokkeren trekt sessies in.
- Beginaccounts via TEST_ACCOUNTS="naam:wachtwoord:rol,..." (bv. test-admin:...:admin,test-user:...:user). Bij ELKE opstart wordt het
  wachtwoord (en rol, deblokkade) van een bestaand account gelijkgezet aan de omgeving. Een admin in TEST_ACCOUNTS is de enige admin
  (BOOTSTRAP_ADMIN_USER/_PASSWORD maakt dan geen extra admin; het overschrijft nooit een bestaand account).
- TESTMODUS (TEST_MODE=1|true of APP_ENV=test) zonder TEST_ACCOUNTS/BOOTSTRAP-wachtwoord: standaard test-admin / Admin-Demo-123 (admin)
  en test-user / User-Demo-123 (user). Buiten testmodus bestaat geen standaardwachtwoord: zonder instelling geen beginaccount + waarschuwing.
- GET /api/v1/users (alleen admin): limit 1..200 (standaard 50), offset >= 0, role=admin|user; antwoord UserPage {items,total,limit,offset}.
