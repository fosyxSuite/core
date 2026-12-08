# Standaardmenu's van Fosyx-apps

Elke Fosyx-app gebruikt de gedeelde UI-bibliotheek (`web/src/features/huisstijl/lib`). De namen en volgorde hieronder zijn vast en gelden voor alle apps. Alleen in het zijmenu levert de app zelf de items aan.

## 1. Kopbalk (boven, over de volle breedte)

Van links naar rechts:

1. Fosyx-logo (link naar de startpagina), daarna de naam van de huidige app.
2. App-menu, knoptekst:
- `Apps`
3. Gebruikersmenu (rechts), knoptekst is de naam van de gebruiker.

## 2. App-menu (knop `Apps` in de kopbalk)

- De host-app levert het gatewayregister en de ids van de apps waarvoor de ingelogde admin of user in de actieve tenant rechten heeft.
- Alleen toegestane apps staan erin, in de volgorde van het register. Elke app heeft het app-icoon en de naam, bijvoorbeeld "Core".
- Geen toegestane of onbekende rechten: de tekst "Geen beschikbare apps", zonder links.
- Rechten konden niet worden geladen: de tekst "Apps konden niet worden geladen", zonder links, ook als een eerdere sessie of tenant wel apps toonde.

## 3. Gebruikersmenu (rechts in de kopbalk)

Vaste volgorde. Elk item roept de actie van de host-app aan met dezelfde id (`profile`, `language`, `timezone`, `tenant`, `logout`).

1. `Profiel`
2. `Taal`
3. `Tijdzone`
4. `Tenant`
5. `Uitloggen`

`Uitloggen` staat altijd laatst.

## 4. Zijmenu (links, onder de kopbalk; op mobiel boven de inhoud)

- De app levert de items (`id`, `label`, `href`). De bibliotheek wijzigt de volgorde niet.
- Naamgeving: een zelfstandig naamwoord in het Nederlands, met een hoofdletter aan het begin en zonder werkwoord. Voorbeelden: "Gebruikers", "Tenants", "Auditlog". Gebruik niet "Beheer gebruikers".
- Hoogstens 24 tekens. Een item heeft één label en één bestemming.
- Het huidige item krijgt `aria-current="page"`.

## Toetsenbord en thema

- Elk onderdeel is met Tab bereikbaar. De focusrand is 2 px (`--fosyx-focus-width`).
- Escape sluit een geopend menu en zet de focus terug op de menuknop. Pijltjes, Home en End bewegen binnen een menu.
- Licht en donker komen uit `data-fosyx-theme`. De componenten gebruiken alleen `--fosyx-*`-tokens.
