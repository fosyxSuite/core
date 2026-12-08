# Onderdelen en licenties

| Onderdeel | Licentie | Opmerking |
|---|---|---|
| Fosyx-huisstijl: tokens, logo, app-iconen | Apache-2.0 | eigen werk van Fosyx |
| Roboto (zelf gehost woff2, `/assets/fonts/`) | Apache-2.0 (Apache License 2.0) | zie `features/huisstijl/assets/fonts/NOTICE.txt` |
| Iconen in `icons.ts` | Apache-2.0 | eigen SVG's, geen externe set |
| npm-afhankelijkheden (direct en transitief) | geen | `package.json` heeft lege `dependencies`; de browser levert de webcomponenten |

Toegestaan volgens de Fosyx-licentieregel: MIT, BSD, Apache 2.0, ISC, 0BSD, Zlib, Unlicense en CC0.
Een test (`features/huisstijl/menu_test.go`) bewaakt de licentie en het ontbreken van afhankelijkheden.
