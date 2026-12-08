import type { HostCapacity } from "./types";

export const NO_HOST_MESSAGE = "Er is geen Proxmox-host gekoppeld. Koppel eerst een host bij Hosts.";
export const CAPACITY_MESSAGE =
  "De capaciteit van de host kan niet worden opgehaald. Probeer het later opnieuw of kies een andere host.";

/**
 * Controleert het veld 'Aantal nodes' (tekst). Geldig: geheel getal 1 of 3 t/m 9 (spaties rondom toegestaan).
 * Leeg, 0, negatief, 2, decimaal, tekst of > 9: geef exact "Kies 1 of 3 of meer nodes". Geldig: "".
 */
export function validateNodes(raw: string): string {
  const s = raw.trim();
  if (!/^\d+$/.test(s)) return "Kies 1 of 3 of meer nodes";
  const n = Number(s);
  if (n === 1 || (n >= 3 && n <= 9)) return "";
  return "Kies 1 of 3 of meer nodes";
}

/**
 * Standaard voor Aantal nodes bij host-capaciteit `cap` (null = onbekend/niet op te halen).
 * 3 als de host 3 nodes aankan, anders 1 (14 GiB geheugen vrij, 7 cores, 60 GB opslag). hint: bij 3 leeg; bij 1:
 * "1 node geeft geen bescherming tegen uitval; 3 nodes vragen meer geheugen."
 */
export function nodesDefault(cap: HostCapacity | null): { nodes: 1 | 3; hint: string } {
  const hint = "1 node geeft geen bescherming tegen uitval; 3 nodes vragen meer geheugen.";
  const reserveCores = 1;
  const reserveMemoryMb = 2048;
  const minVcpu = 2;
  const minMemoryMb = 4096;
  const minDiskGb = 20;
  const nodes = 3;

  if (cap === null) return { nodes: 1, hint };

  const maxAvailGb = cap.storages.reduce((m, s) => Math.max(m, s.availGb), 0);
  const cpuOk = cap.cores - reserveCores >= minVcpu * nodes;
  const memOk = cap.memFreeMb - reserveMemoryMb >= minMemoryMb * nodes;
  const diskOk = maxAvailGb >= minDiskGb * nodes;

  if (cpuOk && memOk && diskOk) return { nodes: 3, hint: "" };
  return { nodes: 1, hint };
}

/**
 * Nederlandse uitleg per tekort voor `nodes` nodes op host `cap`; "" als het past.
 */
export function shortageText(nodes: number, cap: HostCapacity): string {
  const fmtGib = (mb: number): string => {
    const r = Math.round((mb / 1024) * 10) / 10;
    return Number.isInteger(r) ? String(r) : r.toFixed(1).replace(".", ",");
  };
  const parts: string[] = [];

  const needMem = 4096 * nodes + 2048;
  if (cap.memFreeMb < needMem) {
    parts.push(`Er is ${fmtGib(needMem)} GiB geheugen nodig, er is ${fmtGib(cap.memFreeMb)} GiB vrij.`);
  }

  const needCpu = 2 * nodes + 1;
  if (cap.cores < needCpu) {
    parts.push(`Er is ${needCpu} cpu-cores nodig, er is ${cap.cores} cpu-cores vrij.`);
  }

  const maxAvailGb = cap.storages.reduce((m, s) => Math.max(m, s.availGb), 0);
  const needDisk = 20 * nodes;
  if (maxAvailGb < needDisk) {
    parts.push(`Er is ${needDisk} GB opslag nodig, er is ${maxAvailGb} GB opslag vrij.`);
  }

  if (parts.length === 0) return "";
  parts.push(nodes === 1 ? "Kies een andere host." : "Kies 1 node of een andere host.");
  return parts.join(" ");
}

/** Nederlandse melding als de capaciteit niet op te halen is: status null = geen host (NO_HOST_MESSAGE), anders CAPACITY_MESSAGE. */
export function capacityProblem(status: number | null): string {
  if (status === null) return NO_HOST_MESSAGE;
  return CAPACITY_MESSAGE;
}

/**
 * Bepaalt de standaard voor Aantal nodes voor host `hostId` ("" = geen host). `fetchCap` haalt de capaciteit op (GET sizing/host).
 * Geen host: nodes 1, text NO_HOST_MESSAGE. Fetch gooit (503 of andere fout) of geeft null: nodes 1, text CAPACITY_MESSAGE,
 * nooit technische tekst. Anders nodesDefault(cap); text is dan de hint.
 */
export async function resolveDefault(
  hostId: string,
  fetchCap: (id: number) => Promise<HostCapacity | null>,
): Promise<{ nodes: 1 | 3; text: string; cap: HostCapacity | null; failed: boolean }> {
  if (hostId === "") return { nodes: 1, text: NO_HOST_MESSAGE, cap: null, failed: true };
  let cap: HostCapacity | null = null;
  try {
    cap = await fetchCap(Number(hostId));
  } catch {
    return { nodes: 1, text: CAPACITY_MESSAGE, cap: null, failed: true };
  }
  if (!cap) return { nodes: 1, text: CAPACITY_MESSAGE, cap: null, failed: true };
  const d = nodesDefault(cap);
  return { nodes: d.nodes, text: d.hint, cap, failed: false };
}
