# gui — webinterface van Core

Server-gerenderde inlogpagina plus een lege app-pagina die de TypeScript-app laadt (go:embed). Alles komt van de eigen server (huisstijl-tokens en lettertypen onder /assets/).
- Sessie: de browser logt in via POST /api/v1/auth/login. gui.js stuurt het token naar POST /gui/sessie (HttpOnly-cookie `fosyx_sessie`) en bewaart het onder `dt2_token` voor gen/http.ts. Uitloggen wist cookie, sessie en `dt2_token`.
- `GET /gui/sessie` (cookie nodig, anders 401) geeft {token, username, role} aan de app; de app zet het token in de opslag.
- Pagina's: `/` (login zonder sessie, anders de app: alleen `#app` + `/gui/static/app.js` en `app.css` uit web/dist via web.FS, alleen met sessie anders 302 /login), `/login`, `/modules` (admin: 302 naar `/#/modules`; user 403).
- De app (web/src/main.ts) routeert op hash: #/, #/hosts, #/monitoring, #/databases, #/sql, #/modules. Menu per rol; user ziet alleen Start en krijgt 'Geen toegang' op adminroutes.
- Token in de URL: `?token=`/`?dt_token=` wordt server-side cookie (alleen als geldig) en 302 zonder token (token.go). `#token=` haalt gui.js weg en zet het via /gui/sessie om.
- Pagina's zijn no-store. `GET /` met `Accept: application/json` geeft nog de JSON van platform.RegisterRoot.
- Beslissingen: logic.go (Decide, MenuFor, WantsJSON, Initial), token.go (SplitToken), app.go (sessie-info, app-bestanden).
- Geen externe hosts, geen animaties (overgangen ≤ 200 ms), alles Nederlands.
