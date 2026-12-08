export const ROW_LIMIT = 1000;
export const DEFAULT_TIMEOUT = 30;
export const MAX_TIMEOUT = 300;

/** Leesbare uitvoeringstijd: onder 1000 ms "12 ms"; daarboven seconden met komma, "1,25 s". Negatief of NaN telt als 0. */
export function formatDuration(ms: number): string {
  const v = typeof ms !== "number" || Number.isNaN(ms) || ms < 0 ? 0 : ms;
  if (v < 1000) return `${Math.floor(v)} ms`;
  return `${(v / 1000).toFixed(2).replace(".", ",")} s`;
}

/** Tekst van één cel: null of undefined geeft "NULL"; boolean "true"/"false"; object JSON; anders String(waarde). */
export function formatCell(v: unknown): string {
  if (v === null || v === undefined) return "NULL";
  if (typeof v === "boolean") return v ? "true" : "false";
  if (typeof v === "object") return JSON.stringify(v);
  return String(v);
}

/** Time-out in seconden uit tekst: geen geldig getal of kleiner dan 1 geeft 30; meer dan 300 geeft 300. */
export function parseTimeout(raw: string): number {
  const n = parseInt(raw.trim(), 10);
  if (Number.isNaN(n) || n < 1) return DEFAULT_TIMEOUT;
  return Math.min(n, MAX_TIMEOUT);
}

/** Melding bij een afgekapt resultaat, anders lege tekst. */
export function truncationNotice(truncated: boolean, limit: number): string {
  return truncated ? `Resultaat afgekapt: alleen de eerste ${limit} rijen worden getoond.` : "";
}

/** Samenvatting boven de tabel: "1 rij in 12 ms" of "N rijen in 12 ms". */
export function resultSummary(rowCount: number, durationMs: number): string {
  return `${rowCount} ${rowCount === 1 ? "rij" : "rijen"} in ${formatDuration(durationMs)}`;
}

/** Nederlandse tekst bij een API-fout (geen SQL-fout), op basis van statuscode en melding van de server. */
export function consoleErrorText(status: number, msg: string): string {
  const m = msg.toLowerCase();
  if (status === 401) return "Je bent niet ingelogd.";
  if (status === 403) return "Alleen beheerders mogen de SQL-console gebruiken.";
  if (m.startsWith("sql is empty or too long")) return "De opdracht is leeg of te lang.";
  if (m.startsWith("invalid database or user")) return "Deze database of gebruiker is niet toegestaan voor dit cluster.";
  if (m.startsWith("cluster is not running")) return "Het cluster draait niet. Start het cluster en probeer opnieuw.";
  if (m.startsWith("could not connect")) return "Kon geen verbinding maken met het cluster.";
  if (status === 404) return "De sessie of het cluster bestaat niet (meer). Verbind opnieuw.";
  return `Er ging iets mis: ${msg}`;
}

/** Kort label voor een geschiedenisregel: eerste niet-lege regel, witruimte samengevoegd, max 60 tekens, "✗ " bij ERROR. */
export function historyLabel(item: { sql: string; status: string }): string {
  const first = item.sql.split(/\r?\n/).find((l) => l.trim() !== "");
  if (!first) return "(leeg)";
  const label = (item.status === "ERROR" ? "✗ " : "") + first.replace(/\s+/g, " ").trim();
  return label.length > 60 ? `${label.slice(0, 59)}…` : label;
}

/** Cursor door de geschiedenis (0 = nieuwste, -1 = geen keuze): "older" +1 tot len-1, "newer" -1 tot -1. */
export function historyStep(index: number, len: number, dir: "older" | "newer"): number {
  if (len === 0) return -1;
  if (dir === "older") return Math.min(index + 1, len - 1);
  return Math.max(index - 1, -1);
}

/** Mag de opdracht nu worden uitgevoerd: sql bevat na trim iets én het is niet bezig. */
export function canRun(sql: string, busy: boolean): boolean {
  return !busy && sql.trim().length > 0;
}

/** Een console kan alleen verbinden met een cluster dat RUNNING of DEGRADED is. */
export function isConnectable(status: string): boolean {
  return status === "RUNNING" || status === "DEGRADED";
}

/** Tekst in de clusterkeuze: "naam (RUNNING)". */
export function clusterLabel(c: { name: string; status: string }): string {
  return `${c.name} (${c.status})`;
}
