// Gegenereerd door DevTeam2: draaiende rollen van een gokautomaat. NIET MET DE HAND WIJZIGEN.
// Gebruik: import { mountReels, CLASSIC_SYMBOLS } from "../../gen/reels";
//   const reels = mountReels(el, { symbols: CLASSIC_SYMBOLS });      // el: een element met een vaste grootte
//   await reels.spin(["seven", "bar", "cherry"], { lever: true });    // uitkomst per rol (middelste rij = winlijn)
// Eigen beelden: symbols: [{ id: "seven", img: zevenUrl }, ...]. Stijl kiest de opdrachtgever (Ontwerp → Animaties).

import { sfx, unlock, type Playing } from "./sfx";

export type ReelStyle = "klassiek" | "vlak" | "retro";
export const REEL_STYLE: ReelStyle = "klassiek";
export interface ReelSymbol { id: string; img?: string; label?: string }
export interface ReelsOptions { symbols?: ReelSymbol[]; reels?: number; rows?: number; style?: ReelStyle; strips?: string[][] }
export interface SpinOptions { firstStopMs?: number; gapMs?: number; sound?: boolean; lever?: boolean }
export interface Reels { spin(result: string[], opts?: SpinOptions): Promise<void>; show(result: string[]): void; readonly spinning: boolean; destroy(): void }

export const CLASSIC_SYMBOLS: ReelSymbol[] = ["cherry", "lemon", "orange", "plum", "bell", "bar", "bar2", "bar3", "seven"].map((id) => ({ id }));

type Ctx = CanvasRenderingContext2D;

function blob(c: Ctx, x: number, y: number, rx: number, ry: number, fill: string, shade: string): void {
  const g = c.createRadialGradient(x - rx * 0.35, y - ry * 0.4, rx * 0.1, x, y, Math.max(rx, ry));
  g.addColorStop(0, "#fff8"); g.addColorStop(0.25, fill); g.addColorStop(1, shade);
  c.fillStyle = g; c.beginPath(); c.ellipse(x, y, rx, ry, 0, 0, Math.PI * 2); c.fill();
}
function leaf(c: Ctx, x: number, y: number, s: number, a: number): void {
  c.save(); c.translate(x, y); c.rotate(a); c.fillStyle = "#2f8f3a";
  c.beginPath(); c.moveTo(0, 0); c.quadraticCurveTo(s * 0.5, -s * 0.35, s, 0); c.quadraticCurveTo(s * 0.5, s * 0.35, 0, 0); c.fill(); c.restore();
}
function bars(c: Ctx, x: number, y: number, s: number, n: number): void {
  const h = s * (n === 1 ? 0.42 : n === 2 ? 0.3 : 0.24), w = s * 1.5, gap = s * 0.06, tot = n * h + (n - 1) * gap;
  for (let i = 0; i < n; i++) {
    const yy = y - tot / 2 + i * (h + gap);
    c.fillStyle = "#111"; c.strokeStyle = "#e9c46a"; c.lineWidth = Math.max(1, s * 0.035);
    c.beginPath(); c.roundRect(x - w / 2, yy, w, h, h * 0.25); c.fill(); c.stroke();
    c.fillStyle = "#fff"; c.font = `900 ${h * 0.72}px Arial Black, Impact, sans-serif`; c.textAlign = "center"; c.textBaseline = "middle";
    c.fillText("BAR", x, yy + h / 2 + h * 0.04);
  }
}
/** Ingebouwde klassieke symbolen (vector), gecentreerd op x,y binnen een vak van s. */
function drawBuiltin(c: Ctx, id: string, x: number, y: number, s: number): void {
  const r = s * 0.36;
  switch (id) {
    case "cherry":
      c.strokeStyle = "#3a7d2c"; c.lineWidth = s * 0.05; c.beginPath();
      c.moveTo(x - r * 0.55, y + r * 0.2); c.quadraticCurveTo(x - r * 0.2, y - r * 0.9, x + r * 0.35, y - r * 1.05);
      c.moveTo(x + r * 0.5, y + r * 0.35); c.quadraticCurveTo(x + r * 0.45, y - r * 0.6, x + r * 0.35, y - r * 1.05); c.stroke();
      leaf(c, x + r * 0.35, y - r * 1.05, r * 0.8, -0.3);
      blob(c, x - r * 0.55, y + r * 0.45, r * 0.5, r * 0.5, "#d62828", "#6a040f"); blob(c, x + r * 0.5, y + r * 0.6, r * 0.5, r * 0.5, "#e63946", "#6a040f");
      break;
    case "lemon":
      blob(c, x, y, r * 1.1, r * 0.78, "#ffd60a", "#b08900");
      c.fillStyle = "#e0b800"; c.beginPath(); c.ellipse(x - r * 1.08, y, r * 0.14, r * 0.1, 0, 0, Math.PI * 2); c.ellipse(x + r * 1.08, y, r * 0.14, r * 0.1, 0, 0, Math.PI * 2); c.fill();
      break;
    case "orange":
      blob(c, x, y + r * 0.05, r * 0.95, r * 0.95, "#fb8500", "#9c4a00");
      c.fillStyle = "#0002"; for (let i = 0; i < 14; i++) { const a = i * 2.4, d = r * 0.6 * ((i % 5) / 5 + 0.2); c.beginPath(); c.arc(x + Math.cos(a) * d, y + Math.sin(a) * d, s * 0.012, 0, Math.PI * 2); c.fill(); }
      leaf(c, x + r * 0.05, y - r * 0.88, r * 0.7, -0.5); c.fillStyle = "#5a3d1e"; c.fillRect(x - s * 0.015, y - r * 1.02, s * 0.03, r * 0.2);
      break;
    case "plum":
      blob(c, x, y, r * 0.85, r * 1.0, "#7b2cbf", "#2d0a4e"); leaf(c, x, y - r * 0.95, r * 0.6, -0.8);
      break;
    case "bell": {
      const g = c.createLinearGradient(x - r, y, x + r, y); g.addColorStop(0, "#9c6b00"); g.addColorStop(0.35, "#ffd166"); g.addColorStop(1, "#7a5200");
      c.fillStyle = g; c.beginPath(); c.moveTo(x - r * 0.95, y + r * 0.6); c.quadraticCurveTo(x - r * 0.75, y - r * 0.1, x - r * 0.6, y - r * 0.55);
      c.quadraticCurveTo(x, y - r * 1.25, x + r * 0.6, y - r * 0.55); c.quadraticCurveTo(x + r * 0.75, y - r * 0.1, x + r * 0.95, y + r * 0.6); c.closePath(); c.fill();
      c.fillStyle = "#7a5200"; c.fillRect(x - r, y + r * 0.55, r * 2, r * 0.16); blob(c, x, y + r * 0.82, r * 0.18, r * 0.18, "#ffd166", "#7a5200");
      break;
    }
    case "bar": bars(c, x, y, s, 1); break;
    case "bar2": bars(c, x, y, s, 2); break;
    case "bar3": bars(c, x, y, s, 3); break;
    case "seven": default:
      c.font = `900 ${s * 0.82}px Georgia, 'Times New Roman', serif`; c.textAlign = "center"; c.textBaseline = "middle";
      c.lineWidth = s * 0.07; c.strokeStyle = "#1b0a0a"; c.strokeText(id === "seven" ? "7" : id.slice(0, 3).toUpperCase(), x, y + s * 0.04);
      c.fillStyle = id === "seven" ? "#e5383b" : "#e9c46a"; c.fillText(id === "seven" ? "7" : id.slice(0, 3).toUpperCase(), x, y + s * 0.04);
  }
}

const ease = { outBack: (t: number): number => { const k = 1.4; return 1 + (k + 1) * Math.pow(t - 1, 3) + k * Math.pow(t - 1, 2); } };

interface Reel { strip: string[]; pos: number; speed: number; from: number; to: number; t0: number; dur: number; state: "rust" | "kick" | "draait" | "stopt"; stopAt: number }

export function mountReels(el: HTMLElement, o: ReelsOptions = {}): Reels {
  const style: ReelStyle = o.style || REEL_STYLE;
  const symbols = (o.symbols && o.symbols.length ? o.symbols : CLASSIC_SYMBOLS);
  const n = o.reels || 3, rows = o.rows || 3;
  const reduce = typeof matchMedia !== "undefined" && matchMedia("(prefers-reduced-motion: reduce)").matches;
  const imgs = new Map<string, HTMLImageElement>();
  symbols.forEach((s) => { if (s.img) { const im = new Image(); im.src = s.img; imgs.set(s.id, im); } });
  const canvas = document.createElement("canvas");
  canvas.style.cssText = "width:100%;height:100%;display:block";
  el.appendChild(canvas);
  const c = canvas.getContext("2d") as Ctx;
  const ids = symbols.map((s) => s.id);
  const reels: Reel[] = Array.from({ length: n }, (_, i) => {
    const strip = o.strips?.[i] || [...ids, ...ids, ...ids].map((v, k, a) => a[(k * 7 + i * 5) % a.length]);
    return { strip, pos: (i * 4) % strip.length, speed: 0, from: 0, to: 0, t0: 0, dur: 0, state: "rust", stopAt: 0 };
  });
  let w = 0, h = 0, raf = 0, spinning = false, alive = true;
  const fit = (): void => {
    const r = el.getBoundingClientRect(), dpr = Math.min(2, window.devicePixelRatio || 1);
    w = Math.max(120, r.width); h = Math.max(80, r.height);
    canvas.width = Math.round(w * dpr); canvas.height = Math.round(h * dpr); c.setTransform(dpr, 0, 0, dpr, 0, 0); draw();
  };
  const ro = typeof ResizeObserver !== "undefined" ? new ResizeObserver(fit) : null;
  if (ro) ro.observe(el);

  const sym = (id: string, x: number, y: number, s: number, sx = 1, sy = 1, alpha = 1): void => {
    c.save(); c.globalAlpha *= alpha; c.translate(x, y); c.scale(sx, sy);
    const im = imgs.get(id);
    if (im && im.complete && im.naturalWidth) { const k = Math.min(s * 0.86 / im.naturalWidth, s * 0.86 / im.naturalHeight); c.drawImage(im, -im.naturalWidth * k / 2, -im.naturalHeight * k / 2, im.naturalWidth * k, im.naturalHeight * k); }
    else drawBuiltin(c, id, 0, 0, s);
    c.restore();
  };

  function draw(): void {
    if (!w) return;
    const pad = Math.min(w, h) * 0.06, gap = pad * 0.6;
    const rw = (w - pad * 2 - gap * (n - 1)) / n, rh = h - pad * 2, cell = rh / rows;
    // kast
    const bg = c.createLinearGradient(0, 0, 0, h);
    if (style === "retro") { bg.addColorStop(0, "#d9d9d9"); bg.addColorStop(0.5, "#7d7d7d"); bg.addColorStop(1, "#e6e6e6"); }
    else if (style === "vlak") { bg.addColorStop(0, "#1d2433"); bg.addColorStop(1, "#141925"); }
    else { bg.addColorStop(0, "#5a0d0d"); bg.addColorStop(1, "#2b0505"); }
    c.fillStyle = bg; c.fillRect(0, 0, w, h);
    reels.forEach((r, i) => {
      const x0 = pad + i * (rw + gap), y0 = pad;
      c.save(); c.beginPath(); c.roundRect(x0, y0, rw, rh, style === "vlak" ? 10 : 6); c.clip();
      c.fillStyle = style === "vlak" ? "#f7f7fb" : "#fbf6e9"; c.fillRect(x0, y0, rw, rh);
      const L = r.strip.length, base = Math.floor(r.pos), frac = r.pos - base;
      const blur = reduce || style === "vlak" ? Math.min(0.15, r.speed / 60) : Math.min(style === "retro" ? 0.9 : 0.6, r.speed / 25);
      const s = Math.min(rw, cell) * 0.92;
      for (let k = -1; k <= rows; k++) {
        const id = r.strip[((base + k) % L + L) % L];
        const yc = y0 + (k - frac + 0.5) * cell;                      // middelpunt van het vak
        const cx = x0 + rw / 2;
        if (style === "vlak") { sym(id, cx, yc, s); if (blur > 0.02) sym(id, cx, yc - cell * 0.15, s, 1, 1, blur); continue; }
        const rel = (yc - (y0 + rh / 2)) / (rh / 2);                   // -1..1 van midden naar rand
        const th = Math.max(-1.35, Math.min(1.35, rel * 1.15));
        const yy = y0 + rh / 2 + Math.sin(th) * rh / 2 / Math.sin(1.15);
        const sq = Math.max(0.15, Math.cos(th));
        for (let gh = blur > 0.05 ? 3 : 0; gh > 0; gh--) sym(id, cx, yy - gh * cell * 0.12 * blur, s, 1, sq * (1 + blur * 0.6), 0.22 * blur);
        sym(id, cx, yy, s, 1, sq * (1 + blur * 0.35), 1 - blur * 0.25);
      }
      if (style !== "vlak") {                                         // rondingsschaduw en glas
        const sh = c.createLinearGradient(0, y0, 0, y0 + rh);
        sh.addColorStop(0, "#000a"); sh.addColorStop(0.22, "#0000"); sh.addColorStop(0.78, "#0000"); sh.addColorStop(1, "#000a");
        c.fillStyle = sh; c.fillRect(x0, y0, rw, rh);
        const gl = c.createLinearGradient(x0, 0, x0 + rw, 0); gl.addColorStop(0, "#fff0"); gl.addColorStop(0.3, "#ffffff22"); gl.addColorStop(0.45, "#fff0");
        c.fillStyle = gl; c.fillRect(x0, y0, rw, rh);
      }
      c.restore();
      c.lineWidth = style === "retro" ? pad * 0.35 : 2;
      c.strokeStyle = style === "retro" ? "#bfbfbf" : style === "vlak" ? "#2e3a52" : "#c9a227";
      c.beginPath(); c.roundRect(x0, y0, rw, rh, style === "vlak" ? 10 : 6); c.stroke();
    });
    c.strokeStyle = style === "vlak" ? "#ff4d6d" : "#e63946"; c.lineWidth = 2; c.globalAlpha = 0.7;  // winlijn
    c.beginPath(); c.moveTo(pad * 0.5, h / 2); c.lineTo(w - pad * 0.5, h / 2); c.stroke(); c.globalAlpha = 1;
  }

  function targetFor(r: Reel, id: string, minAhead: number): number {
    const L = r.strip.length; let t = Math.ceil(r.pos + minAhead);
    const mid = Math.floor(rows / 2);
    for (let k = 0; k < L * 2; k++, t++) if (r.strip[((t + mid) % L + L) % L] === id) return t;
    return t;
  }

  function show(result: string[]): void {
    reels.forEach((r, i) => { const t = targetFor(r, result[i] ?? r.strip[0], 0); r.pos = t % r.strip.length; r.state = "rust"; r.speed = 0; });
    draw();
  }

  function spin(result: string[], so: SpinOptions = {}): Promise<void> {
    if (spinning) return Promise.resolve();
    spinning = true;
    const k = reduce ? 0.35 : 1;
    const first = (so.firstStopMs ?? 1600) * k, gapMs = (so.gapMs ?? 550) * k, sound = so.sound !== false;
    let hum: Playing | null = null;
    return new Promise<void>((done) => {
      const go = (): void => {
        if (sound) { unlock(); hum = sfx.reelSpin(); }
        const t0 = performance.now();
        reels.forEach((r, i) => { r.state = "kick"; r.t0 = t0 + i * 90; r.from = r.pos; r.stopAt = t0 + first + i * gapMs; });
        let last = t0;
        const step = (now: number): void => {
          if (!alive) return;
          const dt = Math.min(0.05, (now - last) / 1000); last = now;
          let busy = false;
          reels.forEach((r, i) => {
            if (r.state === "kick") {                                   // korte terugslag, dan op snelheid
              const t = (now - r.t0) / 140;
              if (t >= 0) { r.pos = r.from - 0.18 * Math.sin(Math.min(1, t) * Math.PI); if (t >= 1) { r.state = "draait"; r.speed = 4; } }
              busy = true;
            } else if (r.state === "draait") {
              r.speed = Math.min(22, r.speed + dt * 60); r.pos += r.speed * dt;
              if (now >= r.stopAt) { r.state = "stopt"; r.from = r.pos; r.to = targetFor(r, result[i] ?? r.strip[0], 2.2); r.t0 = now; r.dur = 520 * Math.max(0.6, k); }
              busy = true;
            } else if (r.state === "stopt") {
              const t = Math.min(1, (now - r.t0) / r.dur);
              r.pos = r.from + (r.to - r.from) * ease.outBack(t); r.speed = (1 - t) * 14;
              if (t >= 1) { r.state = "rust"; r.speed = 0; r.pos = r.to % r.strip.length; if (sound) sfx.reelStop(i); } else busy = true;
            }
          });
          draw();
          if (busy) raf = requestAnimationFrame(step);
          else { spinning = false; if (hum) hum.stop(300); done(); }
        };
        raf = requestAnimationFrame(step);
      };
      if (so.lever && sound) { unlock(); sfx.lever(); setTimeout(go, reduce ? 100 : 420); } else go();
    });
  }

  fit();
  return {
    spin, show,
    get spinning() { return spinning; },
    destroy() { alive = false; cancelAnimationFrame(raf); if (ro) ro.disconnect(); canvas.remove(); },
  };
}
