# settings — platform-instellingen (alleen admin)
- GET/PUT /api/v1/settings/platform: {local_storage, local_logging, edition}; één rij in platform_settings (id=1).
- Standaard: local_storage=true, local_logging=true, edition=community.
- PUT is een gedeeltelijke update: velden die ontbreken blijven gelijk. Ongeldig type/waarde: 400.
- Community: een vinkje uit zetten kan alleen als de module (FosyxStorage / FosyxLog) geïnstalleerd is, anders 409 '<module> ontbreekt'.
- Enterprise: local_storage/local_logging=true geeft 409 (alleen community).
- edition=enterprise vereist beide modules (anders 409); dan roept Mount de Mover aan.
  Slaagt die: enterprise en beide vinkjes false. Mislukt hij: 503, niets opgeslagen.
- In de echte Mount is de mover `unavailableMover` ('overzetten nog niet beschikbaar'); nooit paniek.
- Pure logica in logic.go; handlers/Mount in mount.go; opslag in store.go.
- NodesFor: community is altijd 1 node (installs gebruikt dit later).
