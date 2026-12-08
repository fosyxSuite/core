# tenants — tenantbeheer

- Admin beheert tenants via /api/v1/tenants: POST, GET (limit/offset → {items,total,limit,offset}), GET/PATCH /{id},
  POST /{id}/block en /{id}/unblock. Status is "active" of "blocked".
- Slug: alleen a-z, 0-9 en '-' (trim + lowercase); slug en domein zijn uniek (409). Domein is optioneel (leeg mag vaak).
- Tenant 'default' (CE) wordt bij opstarten (of lazy bij het eerste verzoek) aangemaakt en kan niet geblokkeerd worden (409).
- Alleen een admin met tenant 0 (seed-accounts) of van tenant 'default' beheert tenants; andere admins: 403 (ErrForbidden).
- Blokkeren trekt alle sessies van de tenant in (auth.RevokeTenantSessions; alleen sessies uit de index).
- Inlogguard (guard.go): MountAuth zet GuardLogin om POST /api/v1/auth/login. LoginBlocked is true alleen bij een JUIST
  wachtwoord van een gebruiker in een geblokkeerde tenant → 403. Fout wachtwoord/onbekende gebruiker → gewone 401-pad.
- Gebruikersnaam wordt gezocht met auth.LookupLoginUser (trim, exact, dan lowercase): precies zoals Login.
- Het request-body wordt na het lezen hersteld voor de gewone login-handler.
- register.go: RegisterWithStore (gedeelde opslag), EnsureDefault, requirePlatformAdmin in access.go.
