import type { HostMonitor } from "./types";

export const REFRESH_MS = 15000;

/** Aantal applicaties met niet_gezond = true over alle hosts (onbereikbare hosts hebben geen applicaties). */
export function countUnhealthy(hosts: HostMonitor[]): number {
  let count = 0;
  for (const host of hosts) {
    for (const app of host.applicaties) {
      if (app.niet_gezond) {
        count++;
      }
    }
  }
  return count;
}

/**
 * Tekst van de melding bovenaan: 0 geeft "" ; 1 geeft "1 applicatie is niet gezond"; n > 1 geeft
 * "n applicaties zijn niet gezond".
 */
export function alertText(n: number): string {
  if (n === 0) {
    return "";
  }
  if (n === 1) {
    return "1 applicatie is niet gezond";
  }
  return `${n} applicaties zijn niet gezond`;
}

/** Nederlands label van de containerstatus: "running" -> "Draait", "stopped" -> "Gestopt", anders "Onbekend". */
export function containerLabel(status: string): string {
  switch (status) {
    case "running":
      return "Draait";
    case "stopped":
      return "Gestopt";
    default:
      return "Onbekend";
  }
}

/** Label van de gezondheid: "healthy" -> "Gezond", "unhealthy" -> "Niet gezond", anders "Onbekend". */
export function healthLabel(health: string): string {
  switch (health) {
    case "healthy":
      return "Gezond";
    case "unhealthy":
      return "Niet gezond";
    default:
      return "Onbekend";
  }
}

/** Label van de hoststatus: "online" -> "Online", "onbereikbaar" -> "Onbereikbaar", anders "Onbekend". */
export function hostStatusLabel(status: string): string {
  switch (status) {
    case "online":
      return "Online";
    case "onbereikbaar":
      return "Onbereikbaar";
    default:
      return "Onbekend";
  }
}

/** Procent met één decimaal en komma, begrensd op 0..100: 12.5 -> "12,5%", 100 -> "100%", 250 -> "100%", NaN -> "0%". */
export function formatPercent(p: number): string {
  if (Number.isNaN(p)) {
    return "0%";
  }
  const begrensd = Math.min(100, Math.max(0, p));
  const afgerond = Math.round(begrensd * 10) / 10;
  return `${String(afgerond).replace(".", ",")}%`;
}
