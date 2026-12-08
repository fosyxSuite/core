# Fosyx Core als één container (CE)

1. Bouwen vanuit de repo-root: `docker build -f cmd/server/Dockerfile -t fosyx-core .`
   Podman: `podman build --format docker -f cmd/server/Dockerfile -t fosyx-core .` (het formaat `docker` is nodig voor HEALTHCHECK).
2. Compose: `cd cmd/server/deploy/compose && cp env.example .env`, vul `.env` in en start met `docker compose up -d --build`
   (podman: `podman compose up -d --build`).
3. Controleren: `curl localhost:8080/` geeft naam en versie; `/healthz` geeft 200; na ca. 30 s staat de container op healthy.
4. Zonder licentiesleutel geeft `GET /api/v1/edition` (als admin) edition `CE`.

Configuratie loopt alleen via omgevingsvariabelen: `REDIS_URL`, `DB_DSN`, `JWT_SECRET`, `BOOTSTRAP_ADMIN_*`,
`LICENSE_*`, optioneel `NATS_URL` en `FOSYXID_ISSUER`. De container draait als gebruiker 65532 (niet root);
gegevens staan in het volume `/data`. Geheimen horen in `.env`, niet in compose.yaml of de image.
