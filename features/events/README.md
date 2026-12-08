# events — CloudEvents-formaat en onderwerpnamen

Gedeelde, pure Go-bibliotheek (alleen stdlib): geen database, geen endpoints.

- Event = CloudEvents 1.0 JSON: specversion "1.0", id, source, type, subject, time, datacontenttype, data en extensie tenantid.
- NewEvent(in, now, id) vult specversion, id, time en tenantid; zonder type, source of tenantid volgt een fout (ErrInvalid).
- NewEventID(reader) maakt een willekeurig id (32 hex-tekens) uit een bron van bytes.
- Onderwerp: fosyx.<tenant>.<app>.<entiteit>.<actie>; BuildTopic bouwt, ParseTopic parset terug.
- Elk deel mag alleen a-z, 0-9 en '-' bevatten (niet leeg, geen punt, spatie of hoofdletter).
- Tijd en id komen van buiten (geen time.Now of willekeur in logic.go).
- MarshalEvent/UnmarshalEvent valideren ook bij het lezen van JSON.
