import type { ClusterActions, ClusterDetail, ClusterInput, InfoRow, NodeView, Proposal, ProposalInput, WizardForm } from "./types";
import type { StepView } from "../operations/types";

/**
 * Nederlands label van een cluster- of nodestatus (hoofdletterongevoelig): RUNNING "Actief", STOPPED "Gestopt",
 * PROVISIONING "Wordt aangemaakt", DEGRADED "Verminderd", FAILED "Mislukt", DELETING "Wordt verwijderd", anders "Onbekend".
 */
export function clusterStatusLabel(status: string): string {
  switch (status.toUpperCase()) {
    case "RUNNING":
      return "Actief";
    case "STOPPED":
      return "Gestopt";
    case "PROVISIONING":
      return "Wordt aangemaakt";
    case "DEGRADED":
      return "Verminderd";
    case "FAILED":
      return "Mislukt";
    case "DELETING":
      return "Wordt verwijderd";
    default:
      return "Onbekend";
  }
}

/**
 * Welke beheeracties zijn zinvol voor een clusterstatus (hoofdletterongevoelig)?
 * start: niet bij RUNNING, PROVISIONING of DELETING. stop: alleen bij RUNNING of DEGRADED.
 * remove: niet bij PROVISIONING of DELETING. De server blijft de eindcontrole doen.
 */
export function clusterActions(status: string): ClusterActions {
  const s = status.toUpperCase();
  return {
    start: s !== "RUNNING" && s !== "PROVISIONING" && s !== "DELETING",
    stop: s === "RUNNING" || s === "DEGRADED",
    remove: s !== "PROVISIONING" && s !== "DELETING",
  };
}

/** Start/Stop per node: start als status niet RUNNING is, stop alleen als status RUNNING is (hoofdletterongevoelig). */
export function nodeActions(status: string): { start: boolean; stop: boolean } {
  const s = status.toUpperCase();
  return {
    start: s !== "RUNNING",
    stop: s === "RUNNING",
  };
}

/** Host van een cluster: unieke proxmoxNode-namen van de nodes (volgorde van eerste voorkomen), gescheiden door ", "; geen nodes of alles leeg: "—". */
export function clusterHostLabel(nodes: NodeView[]): string {
  const names: string[] = [];
  for (const n of nodes) {
    if (n.proxmoxNode !== "" && !names.includes(n.proxmoxNode)) {
      names.push(n.proxmoxNode);
    }
  }
  return names.length > 0 ? names.join(", ") : "—";
}

/**
 * Controleert de wizardvelden. Geeft { veldnaam: melding } (leeg object = geldig). Velden: "host" (leeg of geen positief geheel getal:
 * "Kies een host"), "naam" (na trim leeg: "Naam is verplicht"; anders alleen a-z, 0-9 en - , max 63 tekens, begint met letter, anders
 * "Gebruik kleine letters, cijfers en streepjes"), "nodes" (geen geheel getal, < 1 of 2: "Kies 1 of minimaal 3 nodes"; > 9: "Maximaal 9 nodes"),
 * "version" (leeg: "Kies een versie").
 */
export function validateWizard(f: WizardForm): Record<string, string> {
  const errors: Record<string, string> = {};

  const host = f.host.trim();
  if (!/^\d+$/.test(host) || Number(host) < 1) {
    errors.host = "Kies een host";
  }

  const naam = f.naam.trim();
  if (naam === "") {
    errors.naam = "Naam is verplicht";
  } else if (!/^[a-z][a-z0-9-]{0,62}$/.test(naam)) {
    errors.naam = "Gebruik kleine letters, cijfers en streepjes";
  }

  const nodesRaw = f.nodes.trim();
  if (!/^\d+$/.test(nodesRaw)) {
    errors.nodes = "Kies 1 of minimaal 3 nodes";
  } else {
    const nodes = Number(nodesRaw);
    if (nodes > 9) {
      errors.nodes = "Maximaal 9 nodes";
    } else if (nodes < 1 || nodes === 2) {
      errors.nodes = "Kies 1 of minimaal 3 nodes";
    }
  }

  if (f.version.trim() === "") {
    errors.version = "Kies een versie";
  }

  return errors;
}

/** Body voor sizing/proposal: host en nodes als getal, mode "auto", storage "", network { bridge: "", mode: "", ips: [], gateway: "" }. */
export function buildProposalInput(f: WizardForm): ProposalInput {
  return {
    host: Number(f.host.trim()),
    nodes: Number(f.nodes.trim()),
    mode: "auto",
    storage: "",
    network: { bridge: "", mode: "", ips: [], gateway: "" },
  };
}

/**
 * Body voor POST /databases/clusters uit het formulier en het bevestigde voorstel: host, nodes (getal), naam (getrimd, kleine letters),
 * version, idempotency_key = key, storage en bridge uit het voorstel (bridge = proposal.network.bridge), vcpu/memory_mb/disk_gb uit proposal.perNode.
 */
export function buildClusterInput(f: WizardForm, p: Proposal, key: string): ClusterInput {
  return {
    host: Number(f.host.trim()),
    naam: f.naam.trim().toLowerCase(),
    nodes: Number(f.nodes.trim()),
    version: f.version,
    idempotency_key: key,
    storage: p.storage,
    bridge: p.network.bridge,
    vcpu: p.perNode.vcpu,
    memory_mb: p.perNode.memoryMb,
    disk_gb: p.perNode.diskGb,
  };
}

/**
 * Nederlandse foutmelding bij een API-fout. 401: "Je sessie is verlopen. Log opnieuw in."; 403: "Geen toegang"; 404: "Niet gevonden: " + reden;
 * status >= 500: "De server gaf een fout: " + reden (of "De server gaf een fout." zonder reden); overige: de reden, of
 * "Er ging iets mis. Probeer het opnieuw." als de reden leeg is.
 */
export function apiErrorMessage(status: number, reason: string): string {
  if (status === 401) {
    return "Je sessie is verlopen. Log opnieuw in.";
  }
  if (status === 403) {
    return "Geen toegang";
  }
  if (status === 404) {
    return "Niet gevonden: " + reason;
  }
  if (status >= 500) {
    return reason === "" ? "De server gaf een fout." : "De server gaf een fout: " + reason;
  }
  return reason === "" ? "Er ging iets mis. Probeer het opnieuw." : reason;
}

/** true als de operatiestatus (hoofdletterongevoelig) DONE of FAILED is: dan stopt het verversen. */
export function isOperationFinished(status: string): boolean {
  const s = status.toUpperCase();
  return s === "DONE" || s === "FAILED";
}

/** De eerste stap met status FAILED (hoofdletterongevoelig), of null. */
export function failedStep(steps: StepView[]): StepView | null {
  for (const step of steps) {
    if (step.status.toUpperCase() === "FAILED") {
      return step;
    }
  }
  return null;
}

/**
 * Verbindingsgegevens van een cluster als rijen {label, value}, in deze volgorde: "Host" (ip van de eerste node met ip, anders "—"),
 * "Poort" ("5433"), "Database" (detail.database of "—"), "Gebruiker" (detail.user of "—"), "Verbindings-URL"
 * (`postgresql://<user>@<ip>:5433/<database>`; "—" als ip, user of database ontbreekt). Wachtwoorden komen er nooit in.
 */
export function connectionInfo(d: ClusterDetail): InfoRow[] {
  const ip = d.nodes.find((n) => n.ip !== "")?.ip ?? "";
  const database = d.database !== "" ? d.database : "";
  const user = d.user !== "" ? d.user : "";
  const url =
    ip !== "" && user !== "" && database !== ""
      ? `postgresql://${user}@${ip}:5433/${database}`
      : "—";
  return [
    { label: "Host", value: ip !== "" ? ip : "—" },
    { label: "Poort", value: "5433" },
    { label: "Database", value: database !== "" ? database : "—" },
    { label: "Gebruiker", value: user !== "" ? user : "—" },
    { label: "Verbindings-URL", value: url },
  ];
}

/** Totale resources van een cluster: { vcpu, memoryMb, diskGb } als som over de nodes. */
export function totalResources(nodes: NodeView[]): { vcpu: number; memoryMb: number; diskGb: number } {
  let vcpu = 0;
  let memoryMb = 0;
  let diskGb = 0;
  for (const n of nodes) {
    vcpu += n.vcpu;
    memoryMb += n.memoryMb;
    diskGb += n.diskGb;
  }
  return { vcpu, memoryMb, diskGb };
}

/** Leesbare maat voor geheugen/schijf in MB: < 1024 "512 MB"; anders GB met max 1 decimaal en komma ("1,5 GB", "4 GB"). */
export function formatMb(mb: number): string {
  if (mb < 1024) {
    return `${mb} MB`;
  }
  const gb = Math.round((mb / 1024) * 10) / 10;
  return `${String(gb).replace(".", ",")} GB`;
}
