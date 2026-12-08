# monitoring — status van Fosyx-applicaties per host

- `GET /api/v1/monitoring` (alleen admin) geeft per host (id, naam, status) de applicaties: containerstatus, gezondheid, cpu_procent, geheugen, schijf, versie, niet_gezond.
- Bronnen: hosts (hosts en containers), gateway-register (geregistreerde modules, versie) en `<upstream>/health` per draaiende, geregistreerde applicatie.
- Elke aanroep is een meting. Niet gezond = gezondheid unhealthy, of een geregistreerde applicatie waarvan de container niet draait.
- Onbereikbare host: status "onbereikbaar", geen applicaties, nooit een 5xx; andere hosts blijven zichtbaar.
- Laatste gezondheid per host+app staat in `AppState`. Alleen een overgang geeft één CloudEvent via de outbox: `fosyx.<tenant>.core.monitoring.unhealthy` of `.recovered`.
- Mislukt het publiceren, dan blijft de status ongewijzigd en probeert de volgende meting het opnieuw.
- Geen vorige status telt als "gezond": een eerste niet-gezonde meting geeft dus een event.
- Runtime (bronnen, prober, publicatie) zit in de context, zoals bij hosts; tests gebruiken nepvarianten.
