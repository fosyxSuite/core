# moddb — eigen database en rol per module

- Bij installeren maakt Core via `SQLAdmin` (YugabyteDB, CE: één node op `MODULE_DB_ADDR`) database én rol `fosyx_<module>` aan; de DSN gaat als `DB_DSN` naar de module.
- Wachtwoord: 40 willekeurige tekens; nooit gelogd of teruggegeven door de API.
- SQL-plannen (logic.go) zijn lijsten `PlanStep{SQL, Undo}`; `execPlan` ruimt bij een fout precies op wat al gelukt was.
- CONNECT wordt voor iedereen ingetrokken (constante `pgEveryone`, nooit het losse woord in SQL-tekst) en alleen aan de eigen rol gegeven.
- Statussen: installeren → actief; bewaard (rol ingetrokken, gegevens blijven) → bij herinstallatie hergebruikt met nieuw wachtwoord.
- Een actieve database of rol wordt nooit overschreven: `ErrDatabaseExists` (409).
- `POST /api/v1/modules/{naam}/database` reserveert alleen de administratie; `DELETE …?actie=bewaren|verwijderen&bevestig=true` (zonder bevestig: 400, niets gebeurt). Alleen admin.
- Release van een verse, nooit bevestigde database verwijdert hem weer (rollback van een installatie).
- Tabel: `moddb_databases` (entiteit in spec.yaml).
