// Pure logica van de instructie 'Hoe maak ik een API-token aan?' (geen DOM, geen netwerk).

/** Moet exact gelijk zijn aan RequiredPrivileges() in features/hostperms/logic.go (bewaakt door setup_sync_test.go). */
export const PRIVILEGES: string[] = [
  "Datastore.Audit", "Datastore.AllocateSpace", "Datastore.AllocateTemplate",
  "VM.Allocate", "VM.Audit", "VM.Config.Disk", "VM.Config.CPU", "VM.Config.Memory",
  "VM.Config.Network", "VM.Config.Options", "VM.PowerMgmt", "Sys.Audit",
  "Datastore.Allocate", "VM.Console", "SDN.Use",
];

export const SETUP_USER = "fosyx@pve";
export const SETUP_ROLE = "FosyxCore";
export const SETUP_TOKEN_NAME = "core";
export const SETUP_TOKEN_ID = "fosyx@pve!core";

/** Stappen in de Proxmox-webinterface (deel b). */
export const WEB_STEPS: string[] = [
  "Datacenter → Permissions → Users → Add: gebruiker fosyx, realm Proxmox VE.",
  "Permissions → Roles → Create: naam FosyxCore, met dezelfde rechten als in het commando.",
  "Permissions → Add → User Permission: pad /, gebruiker fosyx@pve, rol FosyxCore, Propagate aan.",
  "Permissions → API Tokens → Add: gebruiker fosyx@pve, Token ID core, 'Privilege Separation' UIT.",
  "Kopieer het getoonde Token-ID en Secret; het secret zie je maar één keer.",
];

/** Uitleg per veld (deel c). */
export const FIELD_HELP: string[] = [
  "Token-ID = gebruiker@realm!naam, bijvoorbeeld fosyx@pve!core.",
  "Token-geheim = de UUID die Proxmox één keer toont. Daarna is hij niet meer op te vragen; kwijt = nieuw token maken.",
];

/** Melding na kopiëren: ok geeft "Gekopieerd", anders "Kopieer handmatig". */
export function copyFeedback(ok: boolean): string {
  return ok ? "Gekopieerd" : "Kopieer handmatig";
}

/**
 * Plakbaar shell-blok voor de Proxmox-host (als root), regels gescheiden door "\n", in deze volgorde:
 * `pveum user add fosyx@pve`
 * `pveum role add FosyxCore --privs "<privs door komma's>"`
 * `pveum acl modify / --roles FosyxCore --users fosyx@pve --propagate 1`
 * `pveum user token add fosyx@pve core --privsep 0`
 * en als laatste regels `echo "Token-ID: fosyx@pve!core"` en een echo-regel die zegt dat het geheim (value) hierboven staat
 * en bewaard moet worden. Eerste regel mag "set -e" zijn. Gebruik de constanten SETUP_*; standaard privs = PRIVILEGES.
 * Geen afsluitende newline.
 */
export function buildSetupCommand(privs: string[] = PRIVILEGES): string {
  return [
    "set -e",
    `pveum user add ${SETUP_USER}`,
    `pveum role add ${SETUP_ROLE} --privs "${privs.join(",")}"`,
    `pveum acl modify / --roles ${SETUP_ROLE} --users ${SETUP_USER} --propagate 1`,
    `pveum user token add ${SETUP_USER} ${SETUP_TOKEN_NAME} --privsep 0`,
    `echo "Token-ID: ${SETUP_TOKEN_ID}"`,
    `echo "Het geheim (value) staat hierboven; bewaar het, het wordt maar één keer getoond."`,
  ].join("\n");
}

/**
 * Herstelcommando bij ontbrekende rechten: lege tekst als missing leeg is. Anders
 * `pveum role modify FosyxCore --privs "<lijst>"` waarbij lijst = privs gevolgd door de missing-rechten die er nog niet in
 * staan (geen dubbelen, volgorde behouden), door komma's gescheiden (rol modify vervangt de hele lijst).
 */
export function buildRepairCommand(missing: string[], privs: string[] = PRIVILEGES): string {
  if (missing.length === 0) return "";
  const lijst = [...privs];
  for (const m of missing) {
    if (!lijst.includes(m)) lijst.push(m);
  }
  return `pveum role modify ${SETUP_ROLE} --privs "${lijst.join(",")}"`;
}

/**
 * Duidelijke Nederlandse melding bij een mislukte verbindingstest (POST /api/v1/hosts). code is body.code of undefined.
 * "token_ongeldig" (of status 422): "Het API-token is ongeldig of heeft onvoldoende rechten."
 * "host_onbereikbaar" (of status 502): "De Proxmox-host is niet bereikbaar. Controleer het adres en of de host aanstaat."
 * "max_een_host": "Er is al een host geregistreerd."
 * anders: "De verbinding met Proxmox is mislukt."
 * Elke melding eindigt met " Zie de instructie 'Hoe maak ik een API-token aan?' hieronder." behalve max_een_host.
 * Bevat nooit invoerwaarden of geheimen.
 */
export function connectFailureHint(code: string | undefined, status: number): string {
  const verwijzing = " Zie de instructie 'Hoe maak ik een API-token aan?' hieronder.";
  if (code === "max_een_host") return "Er is al een host geregistreerd.";
  if (code === "token_ongeldig" || (code === undefined && status === 422) || status === 422) {
    return "Het API-token is ongeldig of heeft onvoldoende rechten." + verwijzing;
  }
  if (code === "host_onbereikbaar" || status === 502) {
    return "De Proxmox-host is niet bereikbaar. Controleer het adres en of de host aanstaat." + verwijzing;
  }
  return "De verbinding met Proxmox is mislukt." + verwijzing;
}
