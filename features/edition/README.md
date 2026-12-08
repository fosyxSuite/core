# edition — CE of EE

- `GET /api/v1/edition` (ingelogd) geeft op een verse instantie zonder `LICENSE_KEY` CE met `cluster_mode: false`.
- `POST /api/v1/edition/activate` (admin) controleert licenties offline. Gebruik een geldig ondertekende sleutel buiten testmodus.
- Hertest op een verse CE-testinstantie met `TEST_MODE=1`, zonder `LICENSE_KEY` en met vrije clustercapaciteit.
- Post `{"key":"TEST-VALID-KEY"}` als admin. Verwacht 200, EE, Acme, 3 nodes, clustermodus en precies één kalenderjaar geldigheid. Herhaal GET en verwacht EE met clustermodus.
- Post op een verse CE-instantie `{"key":"TEST-EXPIRED-KEY"}`, `{"key":"invalid"}` of `{"key":""}` als admin. Verwacht 400 met `expired` respectievelijk `malformed`. GET blijft CE.
- Post `{"key":"TEST-VALID-KEY"}` als user. Verwacht 403 en controleer CE met GET.
- Post dezelfde sleutel als admin met `TEST_MODE=0`, zonder `APP_ENV=test` en met een geldige `LICENSE_PUBLIC_KEY`. Verwacht 400 met `malformed` en controleer CE met GET.
- De licentie staat in het geheugen. Clusteraanmeldingen worden in Redis vernieuwd en tellen na 30 s zonder heartbeat niet meer mee.
- Een volle cluster geeft EE met `cluster_mode: false`. De node probeert opnieuw bij de volgende heartbeat. Een verlopen licentie stuurt de node terug naar CE.
- Clustercapaciteit tellen en registreren zijn afzonderlijke Redis-bewerkingen.
