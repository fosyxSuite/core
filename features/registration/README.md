# registration — module registreren bij gateway, identiteit, bus en monitoring

- `Registrar.Register(ctx, who, module)` en `Deregister` worden aangeroepen door installeren/verwijderen; er is geen eigen endpoint.
- Alleen admin: geen gebruiker -> ErrUnauthorized (401), andere rol -> ErrForbidden (403); dan gebeurt er niets.
- Vier koppelingen achter eigen interfaces: gateway (register `gateway:apps`, route /<module>/v1), identiteit (client-id = naam, rollen admin en user), bus (onderwerpen per tenant en app via events.BuildTopic), monitoring (doel).
- Modulenaam: kleine letters uit de catalogus (`BuildModule`).
- Register is idempotent: bestaande onderdelen worden niet dubbel gemaakt.
- Mislukt een stap: wat in deze aanroep is gemaakt wordt teruggedraaid; de fout is een `*StepFailure` met de koppelingsnaam.
- Deregister gaat door als een onderdeel al ontbreekt (ErrNotFound wordt genegeerd); andere fouten worden verzameld.
- Audit: `module.register` / `module.deregister`, entity `module`, entity-id de modulenaam (actor uit de context).
- Identiteit, bus en monitoring hebben voorlopig in-memory adapters (Mem*); echte adapters volgen later.
