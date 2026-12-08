// Gegenereerd door DevTeam2: rad van fortuin. NIET MET DE HAND WIJZIGEN.
// Gebruik: import { mountWheel, DEFAULT_SEGMENTS } from "../../gen/wheel";
//   const wheel = mountWheel(el, { segments: [{ label: "x2", color: "#1d4ed8" }, ...] });   // el: element met vaste grootte
//   await wheel.spin(index);        // index van het vak dat onder de pijl stopt (de uitkomst van de server)
// Het rad draait 8–12 s uit (ease spinDown), de flapper tikt langs elke pin (precies synchroon, sfx.peg) en veert terug.

import { sfx, unlock } from "./sfx";

export type WheelStyle = "klassiek" | "modern";
export const WHEEL_STYLE: WheelStyle = "klassiek";
export interface WheelSegment { label: string; color?: string; text?: string }
export interface WheelOptions { segments?: WheelSegment[]; style?: WheelStyle }
export interface SpinWheelOptions { durationMs?: number; turns?: number; sound?: boolean }
export interface Wheel { spin(index: number, o?: SpinWheelOptions): Promise<void>; show(index: number): void; readonly spinning: boolean; destroy(): void }

const VALUE_COLORS: Record<string, string> = { "1": "#e9b10f", "2": "#1d4ed8", "5": "#7c3aed", "10": "#15803d", "20": "#c1121f", "40": "#111827" };
export const DEFAULT_SEGMENTS: WheelSegment[] = ["1", "2", "1", "5", "1", "2", "1", "10", "1", "2", "1", "5", "1", "2", "1", "20", "1", "2", "1", "5", "1", "2", "1", "40"]
  .map((v) => ({ label: v, color: VALUE_COLORS[v] }));
const PALETTE = ["#c1121f", "#1d4ed8", "#e9b10f", "#15803d", "#7c3aed", "#ea580c"];
const spinDown = (t: number): number => 1 - Math.pow(1 - t, 3.6);

export function mountWheel(el: HTMLElement, o: WheelOptions = {}): Wheel {
  const style: WheelStyle = o.style || WHEEL_STYLE;
  const segs = (o.segments && o.segments.length ? o.segments : DEFAULT_SEGMENTS);
  const n = segs.length, a = (Math.PI * 2) / n;
  const reduce = typeof matchMedia !== "undefined" && matchMedia("(prefers-reduced-motion: reduce)").matches;
  const canvas = document.createElement("canvas");
  canvas.style.cssText = "width:100%;height:100%;display:block";
  el.appendChild(canvas);
  const c = canvas.getContext("2d") as CanvasRenderingContext2D;
  let w = 0, h = 0, rot = 0, raf = 0, spinning = false, alive = true, glow = -1, glowT = 0, speed = 0;
  const fit = (): void => {
    const r = el.getBoundingClientRect(), dpr = Math.min(2, window.devicePixelRatio || 1);
    w = Math.max(120, r.width); h = Math.max(120, r.height);
    canvas.width = Math.round(w * dpr); canvas.height = Math.round(h * dpr); c.setTransform(dpr, 0, 0, dpr, 0, 0); draw(performance.now());
  };
  const ro = typeof ResizeObserver !== "undefined" ? new ResizeObserver(fit) : null;
  if (ro) ro.observe(el);

  function draw(now: number): void {
    if (!w) return;
    const R = Math.min(w, h * 0.92) / 2 * 0.86, cx = w / 2, cy = h / 2 + R * 0.06;
    c.clearRect(0, 0, w, h);
    // rand
    const rim = c.createRadialGradient(cx, cy, R * 0.9, cx, cy, R * 1.12);
    if (style === "modern") { rim.addColorStop(0, "#0f172a"); rim.addColorStop(1, "#020617"); } else { rim.addColorStop(0, "#7a4a1f"); rim.addColorStop(0.6, "#4a2a0e"); rim.addColorStop(1, "#2a1606"); }
    c.fillStyle = rim; c.beginPath(); c.arc(cx, cy, R * 1.12, 0, Math.PI * 2); c.fill();
    if (style === "modern") { c.strokeStyle = "#22d3ee"; c.lineWidth = 3; c.shadowColor = "#22d3ee"; c.shadowBlur = 16; c.beginPath(); c.arc(cx, cy, R * 1.1, 0, Math.PI * 2); c.stroke(); c.shadowBlur = 0; }
    else {                                                            // lampjes rond de rand, knipperen tijdens het draaien
      for (let i = 0; i < 24; i++) {
        const an = (i / 24) * Math.PI * 2, on = spinning ? ((Math.floor(now / 140) + i) % 2 === 0) : true;
        c.fillStyle = on ? "#fff3b0" : "#7a5a20"; c.shadowColor = "#ffd166"; c.shadowBlur = on ? 10 : 0;
        c.beginPath(); c.arc(cx + Math.cos(an) * R * 1.06, cy + Math.sin(an) * R * 1.06, R * 0.025, 0, Math.PI * 2); c.fill();
      }
      c.shadowBlur = 0;
    }
    // vakken
    for (let i = 0; i < n; i++) {
      const s0 = -Math.PI / 2 + rot + i * a, col = segs[i].color || PALETTE[i % PALETTE.length];
      c.beginPath(); c.moveTo(cx, cy); c.arc(cx, cy, R, s0, s0 + a); c.closePath();
      if (style === "modern") c.fillStyle = col;
      else { const g = c.createRadialGradient(cx, cy, R * 0.15, cx, cy, R); g.addColorStop(0, col); g.addColorStop(1, shade(col, -0.35)); c.fillStyle = g; }
      c.fill();
      if (i === glow) { const pulse = 0.35 + 0.35 * Math.sin((now - glowT) / 120); c.fillStyle = `rgba(255,255,255,${pulse})`; c.fill(); }
      c.strokeStyle = style === "modern" ? "#0f172a" : "#f5d98a"; c.lineWidth = style === "modern" ? 2 : 1.5; c.stroke();
      c.save(); c.translate(cx, cy); c.rotate(s0 + a / 2);
      c.font = `800 ${Math.max(10, R * Math.min(0.12, a * 0.55))}px system-ui, Arial, sans-serif`; c.textAlign = "right"; c.textBaseline = "middle";
      c.lineWidth = 3; c.strokeStyle = "#0008"; c.strokeText(segs[i].text || segs[i].label, R * 0.9, 0);
      c.fillStyle = "#fff"; c.fillText(segs[i].text || segs[i].label, R * 0.9, 0); c.restore();
    }
    // pinnen op de grenzen
    for (let i = 0; i < n; i++) {
      const an = -Math.PI / 2 + rot + i * a;
      c.fillStyle = style === "modern" ? "#e2e8f0" : "#ffd166";
      c.beginPath(); c.arc(cx + Math.cos(an) * R * 0.97, cy + Math.sin(an) * R * 0.97, Math.max(2, R * 0.022), 0, Math.PI * 2); c.fill();
    }
    // naaf
    const hub = c.createRadialGradient(cx - R * 0.04, cy - R * 0.04, 2, cx, cy, R * 0.16);
    if (style === "modern") { hub.addColorStop(0, "#334155"); hub.addColorStop(1, "#0f172a"); } else { hub.addColorStop(0, "#fff3b0"); hub.addColorStop(0.5, "#d4a017"); hub.addColorStop(1, "#6b4e0b"); }
    c.fillStyle = hub; c.beginPath(); c.arc(cx, cy, R * 0.15, 0, Math.PI * 2); c.fill();
    // flapper bovenaan: wordt door een pin opzij geduwd en veert terug
    const p = ((rot % a) + a) % a / a;                                // 0 = pin precies onder de flapper
    let defl = 0;
    if (speed > 0.05) defl = p > 0.8 ? -(p - 0.8) / 0.2 * 0.45 : p < 0.35 ? -0.45 * (1 - p / 0.35) * Math.cos(p / 0.35 * Math.PI * 1.2) : 0;
    c.save(); c.translate(cx, cy - R * 1.13); c.rotate(defl);
    c.fillStyle = style === "modern" ? "#f43f5e" : "#e5e7eb"; c.strokeStyle = "#0009"; c.lineWidth = 2;
    c.beginPath(); c.moveTo(-R * 0.06, 0); c.lineTo(R * 0.06, 0); c.lineTo(0, R * 0.2); c.closePath(); c.fill(); c.stroke();
    c.fillStyle = "#111"; c.beginPath(); c.arc(0, 0, R * 0.03, 0, Math.PI * 2); c.fill(); c.restore();
  }

  function shade(hex: string, f: number): string {
    const m = /^#?([0-9a-f]{6})$/i.exec(hex);
    if (!m) return hex;
    const v = parseInt(m[1], 16), ch = [(v >> 16) & 255, (v >> 8) & 255, v & 255].map((x) => Math.round(Math.max(0, Math.min(255, x + x * f))));
    return `rgb(${ch[0]},${ch[1]},${ch[2]})`;
  }

  function target(index: number, from: number, turns: number): number {
    const off = (Math.random() - 0.5) * a * 0.6;                     // niet altijd precies in het midden
    let t = -(index * a + a / 2) + off;
    const min = from + turns * Math.PI * 2;
    t += Math.ceil((min - t) / (Math.PI * 2)) * Math.PI * 2;
    return t;
  }

  function show(index: number): void { rot = target(index, 0, 0) % (Math.PI * 2); glow = -1; draw(performance.now()); }

  function spin(index: number, so: SpinWheelOptions = {}): Promise<void> {
    if (spinning) return Promise.resolve();
    spinning = true; glow = -1;
    const dur = (so.durationMs ?? 8500 + Math.random() * 2500) * (reduce ? 0.3 : 1);
    const from = rot, to = target(((index % n) + n) % n, from, so.turns ?? (reduce ? 1 : 4 + Math.floor(Math.random() * 2)));
    const sound = so.sound !== false;
    if (sound) { unlock(); sfx.wheelStart(); }
    const t0 = performance.now();
    let lastPeg = Math.floor(from / a), last = from;
    return new Promise<void>((done) => {
      const step = (now: number): void => {
        if (!alive) return;
        const t = Math.min(1, (now - t0) / dur);
        rot = from + (to - from) * spinDown(t);
        speed = Math.abs(rot - last); last = rot;
        const peg = Math.floor(rot / a);
        if (peg !== lastPeg && sound) { sfx.peg(0.9 + 0.2 * (1 - t)); }
        lastPeg = peg;
        draw(now);
        if (t < 1) { raf = requestAnimationFrame(step); return; }
        speed = 0; spinning = false; glow = ((index % n) + n) % n; glowT = now; done();
        const end = now + 2200;
        const shine = (n2: number): void => { if (!alive) return; draw(n2); if (n2 < end && !spinning) raf = requestAnimationFrame(shine); else if (!spinning) { glow = -1; draw(n2); } };
        raf = requestAnimationFrame(shine);
      };
      raf = requestAnimationFrame(step);
    });
  }

  fit();
  return {
    spin, show,
    get spinning() { return spinning; },
    destroy() { alive = false; cancelAnimationFrame(raf); if (ro) ro.disconnect(); canvas.remove(); },
  };
}
