# licensecheck

Controleert licenties van afhankelijkheden met een allowlist.

- Toegestaan: MIT, BSD-2-Clause, BSD-3-Clause, Apache-2.0, ISC, 0BSD, Zlib, PostgreSQL, Unlicense, CC0-1.0.
- Alles anders (GPL, LGPL, AGPL, MPL, EPL, CDDL, EUPL, SSPL, BUSL, Elastic) is geblokkeerd: exit 1.
- Eigen beslissing: LGPL en MPL zijn niet toegestaan, tenzij een uitzondering in `config/licenses.yaml` staat.
- Geen of onherkenbare licentie: waarschuwing; met `--strict` exit 1.
- Uitzondering (reden en datum verplicht): niet geblokkeerd, wel gerapporteerd.
- Vlaggen: `--sbom bestand` (CycloneDX JSON, npm en container-images), `--gomod go.mod`, `--modcache dir`, `--config bestand`, `--strict`.
- Expressies: `A OR B` is toegestaan als één kant toegestaan is; `A AND B` alleen als beide toegestaan zijn.
- Aangesloten op `make ci` en `.github/workflows/ci.yml`.
