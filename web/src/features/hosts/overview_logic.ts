import type { Capaciteit, HostDetail } from "./types";

/**
 * Haalt het host-id uit een locatie-hash: "#/host-monitoring?id=3" geeft 3 (ook met extra parameters, bv. "?x=1&id=3").
 * Andere pagina, ontbrekend, niet-numeriek, 0 of negatief id geeft null.
 */
export function hostIdFromHash(hash: string): number | null {
  const vraag = hash.indexOf("?");
  if (vraag === -1 || hash.slice(0, vraag) !== "#/host-monitoring") return null;
  for (const deel of hash.slice(vraag + 1).split("&")) {
    if (!deel.startsWith("id=")) continue;
    const waarde = deel.slice(3);
    if (!/^\d+$/.test(waarde)) return null;
    const id = Number(waarde);
    return Number.isSafeInteger(id) && id > 0 ? id : null;
  }
  return null;
}

/**
 * Tekst met de vrije capaciteit: "Vrij: 7 kernen · 12 GB geheugen · 80 GB schijf". CPU in kernen met maximaal 1 decimaal en
 * decimale komma (7,5 kernen); geheugen en schijf met formatBytes (uit ./logic) van het veld vrij. Negatieve vrij telt als 0.
 */
export function freeLabel(c: Capaciteit): string {
  const nul = (n: number): number => (Number.isFinite(n) && n > 0 ? n : 0);
  const getal = (n: number): string => {
    const afgerond = Math.round(nul(n) * 10) / 10;
    return Number.isInteger(afgerond) ? `${afgerond}` : afgerond.toFixed(1).replace(".", ",");
  };
  const bytes = (n: number): string => {
    if (!Number.isFinite(n) || n < 0) return "0 B";
    const eenheden = ["B", "KB", "MB", "GB", "TB"];
    let waarde = n;
    let index = 0;
    while (waarde >= 1024 && index < eenheden.length - 1) {
      waarde /= 1024;
      index++;
    }
    const afgerond = Math.round(waarde * 10) / 10;
    const eenheid = eenheden[index];
    if (Number.isInteger(afgerond)) return `${afgerond} ${eenheid}`;
    return `${afgerond.toFixed(1).replace(".", ",")} ${eenheid}`;
  };
  return `Vrij: ${getal(c.cpu.vrij)} kernen · ${bytes(nul(c.geheugen.vrij))} geheugen · ${bytes(nul(c.schijf.vrij))} schijf`;
}

/**
 * Actueel gebruik in procenten (gehele getallen 0..100) uit een HostDetail: cpu = afgeronde cpu.usage_pct (begrensd),
 * mem = usagePercent(memory.used, memory.total), disk = usagePercent van de som van used en de som van total over storage.
 */
export function hostUsage(d: HostDetail): { cpu: number; mem: number; disk: number } {
  const begrens = (n: number): number => Math.min(100, Math.max(0, n));
  const usagePercent = (gebruikt: number, totaal: number): number => {
    if (!Number.isFinite(gebruikt) || !Number.isFinite(totaal) || totaal <= 0) return 0;
    return begrens(Math.round((gebruikt / totaal) * 100));
  };
  const cpu = Number.isFinite(d.cpu.usage_pct) ? begrens(Math.round(d.cpu.usage_pct)) : 0;
  const mem = usagePercent(d.memory.used, d.memory.total);
  const schijfGebruikt = d.storage.reduce((som, s) => som + s.used, 0);
  const schijfTotaal = d.storage.reduce((som, s) => som + s.total, 0);
  const disk = usagePercent(schijfGebruikt, schijfTotaal);
  return { cpu, mem, disk };
}

/**
 * SVG-punten voor een lijngrafiek van waarden in procenten (0..100) in een vlak van width x height. Waarde i staat op
 * x = i/(n-1)*width en y = height - clamp(v,0,100)/100*height, beide afgerond op 1 decimaal, als "x,y x,y". Bij één waarde
 * twee punten (x 0 en x width). Geen waarden: "".
 * Voorbeeld: chartPoints([0,100], 100, 50) === "0,50 100,0".
 */
export function chartPoints(values: number[], width: number, height: number): string {
  const n = values.length;
  if (n === 0) return "";
  const rond = (g: number): number => Math.round(g * 10) / 10;
  const begrens = (v: number): number => (Number.isFinite(v) ? Math.min(100, Math.max(0, v)) : 0);
  const yPunt = (v: number): number => rond(height - (begrens(v) / 100) * height);
  if (n === 1) {
    const y = yPunt(values[0] ?? 0);
    return `0,${y} ${rond(width)},${y}`;
  }
  return values
    .map((v, i) => `${rond((i / (n - 1)) * width)},${yPunt(v)}`)
    .join(" ");
}
