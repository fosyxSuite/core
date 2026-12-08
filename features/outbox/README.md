# outbox — betrouwbare events (kern met geheugenopslag)

- `Writer.Add` zet een event als `Item` (id = UUIDv7-tekst, tenant, topic, payload) pending in de `Outbox`.
- `MemQueue` is de geheugenopslag; tellers pending/sent/dead per tenant staan in `counters`.
- `Dispatcher.RunOnce` pakt per tenant maximaal `BatchSize` verschuldigde items en publiceert ze via een `Bus`.
- Mislukt publiceren: item blijft pending, `NextAt` = nu + `Backoff` (verdubbelt, begrensd door `MaxDelay`).
- Na `MaxAttempts` mislukte pogingen wordt het item `dead` (dode-letter-lijst).
- At-least-once: lukt publiceren maar de update niet (herstart), dan volgt een tweede publicatie met hetzelfde id.
- `GET /api/v1/outbox/stats`: alleen admin; tellers van de eigen tenant.
- Geen SQL, geen paginering met offset, geen telling over een tabel; elke lijst heeft een limiet.
- De actieve wachtrij is `CurrentQueue()`; vervangbaar met `SetQueue` (Redis volgt later).
- Nog niet gedaan: Redis-queue, NATS-bus, dispatcher als achtergrondtaak, koppeling user-/tenant-events.
