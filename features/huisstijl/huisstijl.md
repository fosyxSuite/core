# Fosyx-huisstijl

Amethist markeert de primaire actie en herkenbare links. Petroleum ondersteunt secundaire acties en koper legt nadruk. Leisteentinten houden werkoppervlakken rustig. In het donkere thema worden merk- en statuskleuren lichter zodat hun betekenis en contrast behouden blijven.

## Palet en toepassing

Voeg `--fosyx-` toe aan de tokennaam uit de tabellen om de CSS-variabele te gebruiken.

| Token | Licht | Donker | Gebruik |
| --- | --- | --- | --- |
| `color-background` | `#F4F7FA` | `#101827` | Pagina-achtergrond |
| `color-surface` | `#FFFFFF` | `#192438` | Kaart, formulier, paneel |
| `color-surface-raised` | `#E5ECF3` | `#26344B` | Inzetvlak of verhoogd paneel |
| `color-text` | `#172438` | `#F4F7FC` | Hoofdtekst en koppen op neutrale vlakken |
| `color-text-muted` | `#4F6075` | `#B7C7DA` | Bijschriften en metadata op neutrale vlakken |
| `color-primary` | `#5928A2` | `#D3B7FF` | Primaire actie als vulling, onderstreepte links op neutrale vlakken |
| `color-secondary` | `#00615A` | `#78E3D0` | Secundaire actie als vulling |
| `color-accent` | `#934017` | `#FFC095` | Vulling voor inhoud die nadruk verdient |
| `color-success` | `#176047` | `#8DE3B1` | Vulling voor een bevestiging |
| `color-warning` | `#805000` | `#FFCD75` | Vulling voor een waarschuwing |
| `color-error` | `#A12842` | `#FFA9BA` | Vulling voor een foutmelding |
| `color-info` | `#165387` | `#A5D2FF` | Vulling voor een informatieve melding |
| `color-on-fill` | `#FFFFFF` | `#101827` | Tekst op merk- en statusvullingen |
| `focus-color` | `#5928A2` | `#D3B7FF` | Toetsenbordfocus op een neutraal vlak |

### Toegestane combinaties

Elke voorgrond in een rij mag op elke achtergrond uit dezelfde rij, binnen hetzelfde thema.

| Voorgrond | Achtergrond | Minimum |
| --- | --- | --- |
| `color-text`, `color-text-muted`, `color-primary` | `color-background`, `color-surface`, `color-surface-raised` | 4,5:1 |
| `color-on-fill` | `color-primary`, `color-secondary`, `color-accent`, `color-success`, `color-warning`, `color-error`, `color-info` | 4,5:1 |
| `focus-color` | `color-background`, `color-surface`, `color-surface-raised` | 3:1 |

De tekstparen halen 4,5:1 bij alle groottes. WCAG 2.2 AA staat ook 3:1 toe vanaf 24 CSS-px, of vanaf 18⅔ CSS-px bij vet schrift. Meet de verhoudingen op de dekkende sRGB-kleuren. [WCAG 2.2, tekstcontrast](https://www.w3.org/TR/WCAG22/#contrast-minimum) · [WCAG 2.2, contrast van UI-componenten](https://www.w3.org/TR/WCAG22/#non-text-contrast)

Plaats interactieve onderdelen op een van de drie neutrale vlakken. Reserveer rondom minstens `space-2` vrije ruimte op datzelfde vlak. De positieve offset laat de achtergrond zichtbaar tussen het onderdeel en de focusrand, ook bij een gevulde knop. Houd ook de buitenzijde van de rand op dat neutrale vlak en voorkom afsnijding door een container. Geef statussen een tekstlabel zodat hun betekenis ook zonder kleur duidelijk is.

## Typografie, ruimte en vormen

Deze waarden gelden in beide thema’s. De px-equivalenten van `rem` gaan uit van een browserbasis van 16 px. Laat die basis vrij zodat de instelling van de gebruiker doorwerkt.

| Token | Waarde | Gebruik |
| --- | --- | --- |
| `font-sans` | `system-ui, sans-serif` | Interface en lopende tekst |
| `font-mono` | `ui-monospace, monospace` | Code en technische identificatoren |
| `font-size-sm` | `0.875rem` | Bijschrift, 14 px |
| `font-size-md` | `1rem` | Basis, 16 px |
| `font-size-lg` | `1.25rem` | Subkop, 20 px |
| `font-size-xl` | `1.5rem` | Sectiekop, 24 px |
| `font-size-2xl` | `2rem` | Paginatitel, 32 px |
| `line-height-tight` | `1.25` | Koppen |
| `line-height-normal` | `1.5` | Lopende tekst en bediening |
| `space-1` | `0.25rem` | Kleine tussenruimte |
| `space-2` | `0.5rem` | Ruimte rond compacte elementen |
| `space-3` | `0.75rem` | Bedieningselementen |
| `space-4` | `1rem` | Groep of compacte kaart |
| `space-6` | `1.5rem` | Binnenruimte van panelen |
| `space-8` | `2rem` | Ruimte tussen secties |
| `space-12` | `3rem` | Grote paginamarge |
| `radius-sm` | `0.25rem` | Kleine labels |
| `radius-md` | `0.5rem` | Knoppen en invoervelden |
| `radius-lg` | `0.75rem` | Kaarten en panelen |
| `radius-pill` | `999px` | Pillabels |
| `shadow-sm` | `0 1px 3px rgba(0, 0, 0, 0.16)` | Subtiele diepte |
| `shadow-md` | `0 6px 20px rgba(0, 0, 0, 0.24)` | Zwevende panelen |
| `focus-width` | `2px` | Dikte van de zichtbare focusrand |
| `focus-offset` | `2px` | Afstand tussen onderdeel en focusrand |

## Lettertypen

Fosyx gebruikt de systeemlettertype-stack (`--fosyx-font-sans`: `system-ui, sans-serif`). Er worden geen lettertypebestanden meegeleverd en er gaat geen verzoek naar een externe host (geen CDN). Laad na de tokens het stylesheet `/assets/fosyx-fonts.css`; Fosyx Core levert beide vanaf dezelfde origin.

```html
<link rel="stylesheet" href="/assets/fosyx-tokens.css">
<link rel="stylesheet" href="/assets/fosyx-fonts.css">
```

Lopende tekst gebruikt `--fosyx-font-text` en koppen (`h1`–`h6`) gebruiken `--fosyx-font-heading`; beide vallen terug op `var(--fosyx-font-sans, system-ui, sans-serif)`. Het manifest `Fonts` in `features/huisstijl/fonts.go` is leeg. Komt er later een lettertype bij, dan moet het bestand in de repo staan en echt ingebed zijn, met een toegestane licentie (Roboto 3 valt onder SIL OFL en is niet toegestaan), en moet het in deze paragraaf met naam, bestand, herkomst en licentie staan.

## Logo en iconen

Het logo bestaat uit het beeldmerk (afgeronde vierkant met uitgesneden F) en het woordmerk "Fosyx". Beide zijn getekend met SVG-paden. Er is dus geen lettertype nodig, geen extern bestand en geen script. De drie varianten hebben dezelfde vormen en verhoudingen (viewBox 336 × 96) en verschillen alleen in kleur.

| Variant | Bestand | Kleuren |
| --- | --- | --- |
| Kleur | `features/huisstijl/brand/fosyx-logo-color.svg` | Beeldmerk `#5928A2`, woordmerk `#172438` |
| Wit | `features/huisstijl/brand/fosyx-logo-white.svg` | Alles `#FFFFFF`, voor donkere vlakken |
| Zwart | `features/huisstijl/brand/fosyx-logo-black.svg` | Alles `#000000`, voor drukwerk en één kleur |

Houd rondom het logo minstens de halve hoogte van het beeldmerk vrij. Rek het niet uit en wijzig de kleuren niet.

**Favicon.** `features/huisstijl/brand/favicon.svg` toont het beeldmerk op een raster van 32 × 32 met 1 px marge. Het beeldmerk is dus ook op 16 × 16 en 32 × 32 px volledig zichtbaar. Koppel het met `<link rel="icon" type="image/svg+xml" href="/favicon.svg">`.

**App-iconen.** Elke app heeft het icoon "Fosyx" + functie, bijvoorbeeld FosyxCore en FosyxCRM. Het patroon is vast: een tegel van 128 × 128 met afgeronde hoeken in `#5928A2`, het witte beeldmerk gecentreerd, en de appnaam als `<title>`. Alleen de naam verschilt per app. Maak het icoon met `huisstijl.AppIconSVG("CRM")` (functie in `features/huisstijl/brand.go`). Een functienaam bestaat uit 1 tot 20 letters of cijfers en begint met een letter.

**Menu-iconen.** `features/huisstijl/brand/menu-icons.svg` is een sprite van 24 × 24 met lijnen van 2 px in `currentColor`, dus ze volgen de tekstkleur en het thema. Gebruik ze met `<svg><use href="/assets/menu-icons.svg#menu-home"/></svg>`.

| Icoon | Gebruik |
| --- | --- |
| `menu-home` | Startpagina |
| `menu-users` | Gebruikers en groepen |
| `menu-building` | Tenants (organisaties) |
| `menu-key` | Licenties en sleutels |
| `menu-shield` | Audit en beveiliging |
| `menu-settings` | Instellingen |
| `menu-search` | Zoeken |
| `menu-logout` | Uitloggen |
| `menu-apps` | App-menu |
| `menu-menu` | Navigatiemenu |

## Kopbalk

De kopbalk staat boven over de volle breedte. Van links naar rechts: het Fosyx-logo (link naar de startpagina) met de naam van de huidige app, daarna de knop `Apps` (het app-menu) en rechts het gebruikersmenu met de naam van de gebruiker.

Het app-menu toont alleen de apps waarvoor de ingelogde gebruiker in de actieve tenant rechten heeft, in de volgorde van het gatewayregister, elk met app-icoon en naam. Zijn er geen toegestane apps, dan staat er "Geen beschikbare apps", zonder links. Konden de rechten niet worden geladen, dan staat er "Apps konden niet worden geladen", zonder links.

## Gebruikersmenu

Het gebruikersmenu staat rechts in de kopbalk en heeft een vaste volgorde. Elk item roept de actie van de host-app aan met dezelfde id (`profile`, `language`, `timezone`, `tenant`, `logout`).

1. `Profiel`
2. `Taal`
3. `Tijdzone`
4. `Tenant`
5. `Uitloggen`

`Uitloggen` staat altijd laatst. Escape sluit het menu en zet de focus terug op de menuknop.

## Zijmenu

Het zijmenu staat links onder de kopbalk; op mobiel boven de inhoud. De items worden door de app aangeleverd (`id`, `label`, `href`); de bibliotheek wijzigt de volgorde niet. Het huidige item krijgt `aria-current="page"`. Labels zijn een Nederlands zelfstandig naamwoord met een hoofdletter, zonder werkwoord, hoogstens 24 tekens.

Aanbevolen volgorde voor beheer-apps, met het passende menu-icoon:

1. `Start` (`menu-home`)
2. `Gebruikers` (`menu-users`)
3. `Tenants` (`menu-building`)
4. `Licenties` (`menu-key`)
5. `Audit` (`menu-shield`)
6. `Instellingen` (`menu-settings`)

## Genereren en toepassen

Bewerk `features/huisstijl/tokens.json` en voer vanuit de reporoot uit:

```sh
go run ./cmd/fosyx-tokens features/huisstijl/tokens.json features/huisstijl/fosyx-tokens.css
go test ./features/huisstijl ./cmd/fosyx-tokens
```

Neem de JSON en de opnieuw gegenereerde CSS samen op in de commit. Een ongeldige invoer geeft een foutmelding en een foutstatus. Het bestaande stylesheet blijft in dat geval intact.

Neem het gegenereerde bestand op in de lokale assets van de consumerende Fosyx-app. Laad het vóór de componentstijlen:

```html
<link rel="stylesheet" href="/assets/fosyx-tokens.css">
```

Licht is standaard. Zet het attribuut op het `html`-element om het thema expliciet te kiezen. Gebruik `light` om terug te schakelen naar licht.

```html
<html lang="nl" data-fosyx-theme="dark">
```

```css
body {
  background: var(--fosyx-color-background);
  color: var(--fosyx-color-text);
  font-family: var(--fosyx-font-sans);
  font-size: var(--fosyx-font-size-md);
  line-height: var(--fosyx-line-height-normal);
}

.action-area {
  background: var(--fosyx-color-surface);
  padding: var(--fosyx-space-2);
}

.primary-button {
  background: var(--fosyx-color-primary);
  color: var(--fosyx-color-on-fill);
  border: 0;
  border-radius: var(--fosyx-radius-md);
  padding: var(--fosyx-space-2) var(--fosyx-space-4);
  font: inherit;
}

.primary-button:focus-visible {
  outline: var(--fosyx-focus-width) solid var(--fosyx-focus-color);
  outline-offset: var(--fosyx-focus-offset);
}
```

## Licenties

De generator gebruikt de Go-standaardbibliotheek. Voor externe onderdelen geldt de Fosyx-allowlist: MIT, BSD, Apache 2.0, ISC, 0BSD, Zlib, Unlicense of CC0. Kies een alternatief als de licentie niet aantoonbaar is.

| Onderdeel | Bron | Auteur | Licentie |
| --- | --- | --- | --- |
| Logo (kleur, wit, zwart) en favicon | Eigen tekeningen, `features/huisstijl/brand/` | Auteur: Fosyx | Apache License 2.0 |
| App-icoonsjabloon | Eigen tekening, `features/huisstijl/brand.go` | Auteur: Fosyx | Apache License 2.0 |
| Menu-iconen (`menu-icons.svg`) | Eigen tekeningen, `features/huisstijl/brand/menu-icons.svg` | Auteur: Fosyx | Apache License 2.0 |

Lettertypen van derden: geen (systeemlettertype-stack, zie de paragraaf Lettertypen). Het woordmerk bestaat uit getekende paden. Iconen van derden: geen. Bibliotheken van derden voor logo of iconen: geen. Komt er later een onderdeel van derden bij, noteer dan hier de bron, de licentie en de plek waar die licentie aantoonbaar staat. Is de licentie niet aantoonbaar of niet toegestaan, gebruik dan een alternatief met een toegestane licentie.
