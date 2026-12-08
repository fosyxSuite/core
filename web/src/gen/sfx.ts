// Gegenereerd door DevTeam2: geluidsengine (Web Audio, echte opnames; synthese als reserve). NIET MET DE HAND WIJZIGEN.
// Gebruik: import { sfx, ease, unlock, backgroundOn, setBackgroundOn, onBackgroundChange } from "../../gen/sfx";
// Effecten klinken altijd; de SFEERMUZIEK (gekozen muziekkanaal) speelt in de hele app en is dempbaar.
// Instellingen: mountSoundSettings(el) = kanaal kiezen, muziek aan/uit, volume muziek en spelgeluiden.
// Synchroon met een animatie: sfx.ticksFor(ease.outCubic, 7000, aantalVakjes * omwentelingen) — één tik per vakje.

import { SOUNDS } from "./sounds";
import { MUSIC, SCOPE } from "./music";
export { CREDITS } from "./sounds";   // tonen op de info-/over-pagina of in de voettekst (licentie geluiden)

type Wave = "sine" | "square" | "sawtooth" | "triangle";
export interface Playing { stop(fadeMs?: number): void; slow?(factor: number, ms?: number): void }
export interface SoundEvent { name: string; t: number; muted: boolean }

const KEY = "dt2_sound";
let ctx: AudioContext | null = null;
let master: GainNode | null = null;
let comp: DynamicsCompressorNode | null = null;
let noiseBuf: AudioBuffer | null = null;
let bg: GainNode | null = null;                    // muziekkanaal (dempbaar, eigen volume)
let fx: GainNode | null = null;                    // geluiden van het spel (eigen volume)
let volume = 0.8;
const MKEY = "dt2_music_channel", MVKEY = "dt2_music_volume", FXKEY = "dt2_fx_volume";
let musicEl: HTMLAudioElement | null = null;
let reelLoop: Playing | null = null;                // draaiende rollen: vertragen bij elke stoppende rol
let musicGain: GainNode | null = null;
const musicListeners: Array<() => void> = [];
const BGKEY = "dt2_bg";
let bgState: boolean | null = null;                // keuze in het geheugen (ook als opslaan niet mag)
const listeners: Array<(on: boolean) => void> = [];
const bgListeners: Array<(on: boolean) => void> = [];
const events: SoundEvent[] = [];
const samples = new Map<string, AudioBuffer[]>();   // echte opnames (CC0), per soort met varianten
let loading = false;

/** Opnames laden en decoderen (gebeurt automatisch bij het eerste geluid of unlock()). */
export function preload(): void {
  const c = ac(); if (!c || loading) return; loading = true;
  Object.entries(SOUNDS).forEach(([name, url]) => {
    const group = name.replace(/_\d+$/, "");
    void fetch(url).then((r) => r.arrayBuffer()).then((b) => c.decodeAudioData(b)).then((buf) => {
      const list = samples.get(group) || []; list.push(buf); samples.set(group, list);
    }).catch(() => { /* deze opname overslaan */ });
  });
}

/** Een echte opname als naadloze lus (rollend balletje, draaiende rollen, zaalsfeer). null = (nog) niet geladen.
 *  Met durMs lopen afspeelsnelheid en volume in die tijd lineair naar endRate/endGain (afremmen). */
type LoopOpts = { gain?: number; rate?: number; background?: boolean; fadeIn?: number; durMs?: number; endRate?: number; endGain?: number; which?: number; layers?: boolean };
function sampleLoop(group: string, opts: LoopOpts = {}): Playing | null {
  const c = ac(); const o = out(!!opts.background); const list = samples.get(group);
  if (!c || !o || !list || !list.length) { preload(); return null; }
  const buf = opts.which !== undefined ? list[opts.which] : list[Math.floor(Math.random() * list.length)];
  if (!buf) return null;
  const src = c.createBufferSource(); src.buffer = buf; src.loop = true;
  const edge = Math.min(0.03, buf.duration / 10);   // mp3-randen (stilte van de encoder) overslaan: geen tik in de lus
  src.loopStart = edge; src.loopEnd = buf.duration - edge;
  const t = c.currentTime; const gain = opts.gain ?? 0.7; const fadeIn = opts.fadeIn ?? 0.08;
  src.playbackRate.setValueAtTime(opts.rate ?? 1, t);
  const g = c.createGain(); g.gain.setValueAtTime(0.0001, t); g.gain.exponentialRampToValueAtTime(gain, t + fadeIn);
  if (opts.durMs && opts.durMs / 1000 > fadeIn) {
    const end = t + opts.durMs / 1000;
    src.playbackRate.linearRampToValueAtTime(opts.endRate ?? opts.rate ?? 1, end);
    g.gain.linearRampToValueAtTime(Math.max(0.0001, gain * (opts.endGain ?? 1)), end);
  }
  src.connect(g); g.connect(o);
  src.start(t, edge + Math.random() * (buf.duration - 2 * edge) * 0.5);
  let done = false;
  return {
    stop(fadeMs = 200) {
      if (done) return; done = true;
      const n = c.currentTime;
      g.gain.cancelScheduledValues(n); g.gain.setValueAtTime(Math.max(0.0001, g.gain.value), n);
      g.gain.exponentialRampToValueAtTime(0.0001, n + fadeMs / 1000);
      try { src.stop(n + fadeMs / 1000 + 0.05); } catch { /* al gestopt */ }
    },
    /** vertragen: afspeelsnelheid × factor en zachter (bv. als een rol stopt draaien de andere hoorbaar trager) */
    slow(factor: number, ms = 350) {
      if (done) return;
      const n = c.currentTime, e = n + ms / 1000;
      src.playbackRate.cancelScheduledValues(n); src.playbackRate.setValueAtTime(src.playbackRate.value, n);
      src.playbackRate.linearRampToValueAtTime(Math.max(0.3, src.playbackRate.value * factor), e);
      g.gain.cancelScheduledValues(n); g.gain.setValueAtTime(Math.max(0.0001, g.gain.value), n);
      g.gain.linearRampToValueAtTime(Math.max(0.0001, g.gain.value * Math.pow(factor, 1.6)), e);
    },
  };
}

/** Alle opnames van een soort tegelijk als lussen van verschillende lengte (bv. 10, 13 en 17 s): samen herhaalt het
 *  geheel zich pas na het kleinste gemene veelvoud (hier ~37 minuten). null tot alle opnames geladen zijn. */
function layered(group: string, opts: LoopOpts): Playing | null {
  const want = Object.keys(SOUNDS).filter((k) => k.replace(/_\d+$/, "") === group).length;
  const list = samples.get(group);
  if (!list || list.length < Math.max(1, want)) { preload(); return null; }
  const gain = (opts.gain ?? 0.7) / Math.sqrt(list.length);
  const ps = list.map((_, i) => sampleLoop(group, { ...opts, gain, which: i })).filter((p): p is Playing => !!p);
  return { stop(ms?: number) { ps.forEach((p) => p.stop(ms)); } };
}

/** Lus van een opname; is die nog niet geladen, dan wachten (hooguit waitMs) en anders de synthese als reserve. */
function loopOr(group: string, opts: LoopOpts, fallback: () => Playing, waitMs = 0): Playing {
  const startNow = (): Playing | null => (opts.layers ? layered(group, opts) : sampleLoop(group, opts));
  const now = startNow();
  if (now || waitMs <= 0) return now || fallback();
  let cur: Playing | null = null; let stopped = false; const t0 = Date.now();
  const timer = setInterval(() => {
    if (stopped) { clearInterval(timer); return; }
    const p = startNow();
    if (p || Date.now() - t0 > waitMs) { clearInterval(timer); cur = p || fallback(); }
  }, 100);
  return { stop(ms?: number) { stopped = true; clearInterval(timer); if (cur) cur.stop(ms); },
           slow(f: number, ms?: number) { if (cur && cur.slow) cur.slow(f, ms); } };
}

/** Aantal geladen opnames (voor tests). */
export function loadedSounds(): number { let n = 0; samples.forEach((l) => { n += l.length; }); return n; }

/** Een echte opname afspelen (willekeurige variant, kleine toonhoogte- en volumevariatie). false = (nog) niet geladen. */
function sample(group: string, opts: { gain?: number; at?: number; pan?: number; rate?: number; exact?: boolean } = {}): boolean {
  const c = ac(); const o = out(); const list = samples.get(group);
  if (!c || !o || !list || !list.length) { preload(); return false; }
  const buf = list[Math.floor(Math.random() * list.length)];
  if (!buf) return false;
  const src = c.createBufferSource(); src.buffer = buf;
  src.playbackRate.value = (opts.rate ?? 1) * (opts.exact ? 1 : 0.96 + Math.random() * 0.08);
  const g = c.createGain(); g.gain.value = (opts.gain ?? 0.8) * (0.85 + Math.random() * 0.3);
  let node: AudioNode = g;
  if (opts.pan) { const p = c.createStereoPanner(); p.pan.value = opts.pan; g.connect(p); node = p; }
  src.connect(g); node.connect(o);
  src.start(c.currentTime + (opts.at || 0));
  return true;
}

export function soundOn(): boolean {
  try { return typeof localStorage === "undefined" || localStorage.getItem(KEY) !== "0"; } catch { return true; }
}

export function setSoundOn(on: boolean): void {
  try { localStorage.setItem(KEY, on ? "1" : "0"); } catch { /* privémodus */ }
  if (master && ctx) master.gain.setTargetAtTime(on ? volume : 0, ctx.currentTime, 0.03);
  listeners.forEach((f) => f(on));
}

export function setVolume(v: number): void {
  volume = Math.max(0, Math.min(1, v));
  if (master && ctx && soundOn()) master.gain.setTargetAtTime(volume, ctx.currentTime, 0.03);
}

export function onSoundChange(f: (on: boolean) => void): void { listeners.push(f); }

/** Staat het achtergrondgeluid (zaalsfeer, muziek) aan? Standaard aan; de speler kan het met één knop dempen. */
export function backgroundOn(): boolean {
  if (bgState !== null) return bgState;
  try { return typeof localStorage === "undefined" || localStorage.getItem(BGKEY) !== "0"; } catch { return true; }
}

export function setBackgroundOn(on: boolean): void {
  bgState = on;
  try { localStorage.setItem(BGKEY, on ? "1" : "0"); } catch { /* privémodus */ }
  if (bg && ctx) bg.gain.setTargetAtTime(on ? musicVolume() : 0, ctx.currentTime, 0.25);
  if (on) startMusic();
  bgListeners.forEach((f) => f(on));
}

export function onBackgroundChange(f: (on: boolean) => void): void { bgListeners.push(f); }

/** Laatst afgespeelde geluiden (voor tests en de acceptatietest). */
export function soundLog(): SoundEvent[] { return events.slice(); }

function mark(name: string): void {
  events.push({ name, t: Date.now(), muted: !soundOn() });
  if (events.length > 80) events.shift();
  if (typeof window !== "undefined") (window as unknown as { __dt2Sounds: SoundEvent[] }).__dt2Sounds = events.slice();
}

function ac(): AudioContext | null {
  if (typeof window === "undefined") return null;
  if (ctx) return ctx;
  const W = window as unknown as { AudioContext?: typeof AudioContext; webkitAudioContext?: typeof AudioContext };
  const C = W.AudioContext || W.webkitAudioContext;
  if (!C) return null;
  ctx = new C();
  comp = ctx.createDynamicsCompressor();
  comp.threshold.value = -14; comp.ratio.value = 4;
  master = ctx.createGain();
  master.gain.value = soundOn() ? volume : 0;
  master.connect(comp); comp.connect(ctx.destination);
  bg = ctx.createGain(); bg.gain.value = backgroundOn() ? musicVolume() : 0; bg.connect(master);
  fx = ctx.createGain(); fx.gain.value = SCOPE.sfx ? effectsVolume() : 0; fx.connect(master);   // scope: geen spelgeluiden
  const unlock = (): void => { if (ctx && ctx.state !== "running") void ctx.resume(); };
  ["pointerdown", "keydown", "touchstart"].forEach((e) => window.addEventListener(e, unlock, { passive: true }));
  return ctx;
}

/** Na de eerste klik of tik (browserregel): geluid aanzetten. Roep aan in een klik-handler. */
export function unlock(): void { const c = ac(); if (c && c.state !== "running") void c.resume(); preload(); }

function noise(c: AudioContext): AudioBuffer {
  if (noiseBuf) return noiseBuf;
  noiseBuf = c.createBuffer(1, c.sampleRate * 2, c.sampleRate);
  const d = noiseBuf.getChannelData(0);
  let b0 = 0, b1 = 0, b2 = 0;                       // roze ruis: natuurlijker dan wit
  for (let i = 0; i < d.length; i++) {
    const w = Math.random() * 2 - 1;
    b0 = 0.99765 * b0 + w * 0.099046; b1 = 0.963 * b1 + w * 0.2965164; b2 = 0.57 * b2 + w * 1.0526913;
    d[i] = (b0 + b1 + b2 + w * 0.1848) * 0.2;
  }
  return noiseBuf;
}

function env(c: AudioContext, g: GainNode, at: number, peak: number, attack: number, decay: number): void {
  g.gain.setValueAtTime(0.0001, at);
  g.gain.exponentialRampToValueAtTime(Math.max(0.0002, peak), at + attack);
  g.gain.exponentialRampToValueAtTime(0.0001, at + attack + decay);
}

function out(background = false): AudioNode | null { return background ? bg : fx; }

function num(key: string, def: number): number {
  try { const v = typeof localStorage === "undefined" ? null : localStorage.getItem(key); return v === null ? def : Math.max(0, Math.min(1, Number(v))); } catch { return def; }
}
function save(key: string, v: string): void { try { localStorage.setItem(key, v); } catch { /* privémodus */ } }

/** Volume van de spelgeluiden (0..1), onthouden. */
export function effectsVolume(): number { return num(FXKEY, 0.8); }
export function setEffectsVolume(v: number): void {
  save(FXKEY, String(Math.max(0, Math.min(1, v))));
  if (fx && ctx) fx.gain.setTargetAtTime(SCOPE.sfx ? effectsVolume() : 0, ctx.currentTime, 0.05);
  musicListeners.forEach((f) => f());
}

/** Volume van het muziekkanaal (0..1), onthouden. */
export function musicVolume(): number { return num(MVKEY, 0.35); }
export function setMusicVolume(v: number): void {
  save(MVKEY, String(Math.max(0, Math.min(1, v))));
  if (bg && ctx && backgroundOn()) bg.gain.setTargetAtTime(musicVolume(), ctx.currentTime, 0.1);
  musicListeners.forEach((f) => f());
}

/** De muziekkanalen van de app (sfeermuziek, elk een naadloze lus van minstens 15 minuten). */
export function musicChannels(): Array<{ id: string; name: string }> { return MUSIC.map((m) => ({ id: m.id, name: m.name })); }
export function musicChannel(): string {
  let id = ""; try { id = (typeof localStorage === "undefined" ? null : localStorage.getItem(MKEY)) || ""; } catch { /* privémodus */ }
  return MUSIC.some((m) => m.id === id) ? id : (MUSIC[0]?.id ?? "");
}
export function onMusicChange(f: () => void): void { musicListeners.push(f); }

/** Ander muziekkanaal kiezen: de muziek vloeit over naar het nieuwe kanaal. */
export function setMusicChannel(id: string): void {
  save(MKEY, id);
  if (musicEl) { stopMusic(1200); startMusic(); }
  musicListeners.forEach((f) => f());
}

/** Sfeermuziek van het gekozen kanaal: speelt in de HELE app (lobby én spellen), één keer, start na de eerste klik. */
export function startMusic(): void {
  const c = ac(); const o = out(true);
  const m = MUSIC.find((x) => x.id === musicChannel());
  if (!c || !o || !m || musicEl || typeof Audio === "undefined") return;
  const el = new Audio(); el.src = m.url; el.loop = true; el.preload = "auto";
  const g = c.createGain(); g.gain.setValueAtTime(0.0001, c.currentTime); g.gain.exponentialRampToValueAtTime(1, c.currentTime + 2); g.connect(o);
  try { c.createMediaElementSource(el).connect(g); } catch { /* al gekoppeld */ }
  musicEl = el; musicGain = g;
  void el.play().catch(() => { musicEl = null; musicGain = null; g.disconnect(); });   // nog geen klik: later opnieuw
}

function stopMusic(ms = 800): void {
  const el = musicEl; const g = musicGain; musicEl = null; musicGain = null;
  if (!el || !g || !ctx) return;
  const t = ctx.currentTime; g.gain.setValueAtTime(Math.max(0.0001, g.gain.value), t); g.gain.exponentialRampToValueAtTime(0.0001, t + ms / 1000);
  setTimeout(() => { el.pause(); el.removeAttribute("src"); el.load(); g.disconnect(); }, ms + 50);
}

if (typeof window !== "undefined") {
  ["pointerdown", "keydown", "touchstart"].forEach((e) => window.addEventListener(e, () => { unlock(); startMusic(); }, { passive: true }));
}

/** Kant-en-klaar paneel voor een instellingenpagina: muziekkanaal kiezen, muziek aan/uit, volume muziek en spelgeluiden. */
export function mountSoundSettings(el: HTMLElement): void {
  el.classList.add("dt2-sound-settings");
  const chans = musicChannels();
  const opts = chans.map((m) => `<option value="${m.id}">${m.name}</option>`).join("");
  el.innerHTML =
    (chans.length ? `<label class="dt2-row"><span>Muziekkanaal</span><select data-k="ch">${opts}</select></label>` : "") +
    (chans.length ? `<label class="dt2-row"><span>Muziek</span><input type="checkbox" data-k="on"> <em>aan</em></label>` +
      `<label class="dt2-row"><span>Volume muziek</span><input type="range" min="0" max="100" data-k="mv"></label>` : "") +
    (SCOPE.sfx ? `<label class="dt2-row"><span>Volume spelgeluiden</span><input type="range" min="0" max="100" data-k="fv"></label>` : "");
  const q = <T extends HTMLElement>(k: string): T | null => el.querySelector<T>(`[data-k="${k}"]`);
  const ch = q<HTMLSelectElement>("ch"), on = q<HTMLInputElement>("on"), mv = q<HTMLInputElement>("mv"), fv = q<HTMLInputElement>("fv");
  const sync = (): void => {
    if (ch) ch.value = musicChannel();
    if (on) on.checked = backgroundOn();
    if (mv) mv.value = String(Math.round(musicVolume() * 100));
    if (fv) fv.value = String(Math.round(effectsVolume() * 100));
  };
  sync();
  if (ch) ch.addEventListener("change", () => { unlock(); setMusicChannel(ch.value); });
  if (on) on.addEventListener("change", () => { unlock(); setBackgroundOn(on.checked); });
  if (mv) mv.addEventListener("input", () => { unlock(); setMusicVolume(Number(mv.value) / 100); });
  if (fv) fv.addEventListener("input", () => { unlock(); setEffectsVolume(Number(fv.value) / 100); sfx.chip(); });
  onBackgroundChange(sync); onMusicChange(sync);
}

function tone(freq: number, dur: number, opts: { type?: Wave; gain?: number; at?: number; attack?: number; to?: number; pan?: number; bg?: boolean } = {}): void {
  const c = ac(); const o = out(!!opts.bg); if (!c || !o) return;
  const at = c.currentTime + (opts.at || 0);
  const osc = c.createOscillator(); const g = c.createGain();
  osc.type = opts.type || "sine";
  osc.frequency.setValueAtTime(freq, at);
  if (opts.to) osc.frequency.exponentialRampToValueAtTime(opts.to, at + dur);
  env(c, g, at, opts.gain ?? 0.3, opts.attack ?? 0.004, dur);
  let node: AudioNode = g;
  if (opts.pan) { const p = c.createStereoPanner(); p.pan.value = opts.pan; g.connect(p); node = p; }
  osc.connect(g); node.connect(o);
  osc.start(at); osc.stop(at + (opts.attack ?? 0.004) + dur + 0.05);
}

function burst(dur: number, opts: { type?: BiquadFilterType; freq?: number; q?: number; gain?: number; at?: number; attack?: number; to?: number; pan?: number } = {}): void {
  const c = ac(); const o = out(); if (!c || !o) return;
  const at = c.currentTime + (opts.at || 0);
  const src = c.createBufferSource(); src.buffer = noise(c);
  const f = c.createBiquadFilter(); f.type = opts.type || "bandpass";
  f.frequency.setValueAtTime(opts.freq || 2000, at);
  if (opts.to) f.frequency.exponentialRampToValueAtTime(opts.to, at + dur);
  f.Q.value = opts.q ?? 1;
  const g = c.createGain(); env(c, g, at, opts.gain ?? 0.3, opts.attack ?? 0.002, dur);
  let node: AudioNode = g;
  if (opts.pan) { const p = c.createStereoPanner(); p.pan.value = opts.pan; g.connect(p); node = p; }
  src.connect(f); f.connect(g); node.connect(o);
  src.start(at, Math.random() * 1.5); src.stop(at + dur + 0.1);
}

function loop(build: (c: AudioContext, o: AudioNode, g: GainNode) => AudioScheduledSourceNode[], fadeIn = 0.15, background = false): Playing {
  const c = ac(); const o = out(background);
  if (!c || !o) return { stop() { /* geen audio */ } };
  const g = c.createGain(); g.gain.setValueAtTime(0.0001, c.currentTime);
  g.gain.exponentialRampToValueAtTime(1, c.currentTime + fadeIn); g.connect(o);
  const srcs = build(c, g, g);
  let done = false;
  return {
    stop(fadeMs = 200) {
      if (done || !ctx) return; done = true;
      const t = ctx.currentTime;
      g.gain.cancelScheduledValues(t); g.gain.setValueAtTime(Math.max(0.0001, g.gain.value), t);
      g.gain.exponentialRampToValueAtTime(0.0001, t + fadeMs / 1000);
      srcs.forEach((s) => { try { s.stop(t + fadeMs / 1000 + 0.05); } catch { /* al gestopt */ } });
    },
    slow(factor: number, ms = 350) {
      if (done || !ctx) return;
      const t = ctx.currentTime;
      g.gain.cancelScheduledValues(t); g.gain.setValueAtTime(Math.max(0.0001, g.gain.value), t);
      g.gain.linearRampToValueAtTime(Math.max(0.0001, g.gain.value * factor), t + ms / 1000);
    },
  };
}

/** Voortgangsfuncties (0..1 → 0..1) voor animatie én geluid; gebruik in beide dezelfde. */
export const ease = {
  linear: (t: number): number => t,
  outCubic: (t: number): number => 1 - Math.pow(1 - t, 3),
  outQuart: (t: number): number => 1 - Math.pow(1 - t, 4),
  outQuint: (t: number): number => 1 - Math.pow(1 - t, 5),
  inOutCubic: (t: number): number => (t < 0.5 ? 4 * t * t * t : 1 - Math.pow(-2 * t + 2, 3) / 2),
  /** realistisch uitlopen van een zwaar wiel: snel, dan lang en langzaam tot stilstand */
  spinDown: (t: number): number => 1 - Math.pow(1 - t, 3.6),
};

/** Tijdstippen (ms) waarop een animatie met voortgang `fn` over `durMs` een van `count` gelijke grenzen passeert. */
export function crossings(fn: (t: number) => number, durMs: number, count: number): number[] {
  const out: number[] = []; let next = 1; const steps = Math.max(200, count * 8);
  for (let i = 1; i <= steps && next <= count; i++) {
    const p = fn(i / steps) * count;
    while (next <= p && next <= count) { out.push((i / steps) * durMs); next++; }
  }
  return out;
}

export const sfx = {
  /** UI-tik voor knoppen */
  tap(): void { mark("tap"); if (!sample("tick", { gain: 0.35 })) burst(0.03, { freq: 3500, q: 2, gain: 0.12 }); },
  /** croupier (Franse stem): "faites_vos_jeux" (inzetten open), "rien_ne_va_plus" (inzetten dicht), "les_jeux_sont_faits" */
  croupier(phrase: "faites_vos_jeux" | "rien_ne_va_plus" | "les_jeux_sont_faits"): void {
    mark("croupier: " + phrase.replace(/_/g, " ")); sample("voice_" + phrase, { gain: 0.95, exact: true });
  },
  /** croupier roept het getal uit, bv. 17 → "17, noir, impair et manque" (0 = "Zéro") */
  announce(n: number): void { mark("croupier: " + n); sample(`voice_n${Math.round(n)}`, { gain: 0.95, exact: true }); },
  /** één tik van de flapper langs een pin van een rad (gekozen rad-tik, anders hout) */
  peg(pitch = 1): void { if (!sample("wheel_tick", { gain: 0.6, rate: pitch })) sfx.tick(0, pitch, "wood"); },
  /** het rad begint te draaien (voor de acceptatietest; de tikken volgen via peg) */
  wheelStart(): void { mark("rad draait"); mark("ratel"); },
  /** één mechanische tik (ratel, pijl langs een pin) */
  tick(at = 0, pitch = 1, kind: "click" | "wood" | "metal" = "click"): void {
    const g = kind === "wood" ? "wood_light" : kind === "metal" ? "metal_light" : "click";
    if (!sample(g, { gain: kind === "click" ? 0.55 : 0.4, at, rate: pitch })) { burst(0.025, { freq: 4200 * pitch, q: 6, gain: 0.35, at }); tone(1800 * pitch, 0.02, { type: "triangle", gain: 0.08, at }); }
  },
  /** ratel die precies meeloopt met een animatie: één tik per passage (bv. pinnen van een rad) */
  ticksFor(fn: (t: number) => number, durMs: number, count: number, pitch = 1, kind: "click" | "wood" | "metal" = "click"): void {
    mark("ratel");
    crossings(fn, durMs, count).forEach((ms) => { if (!sample("wheel_tick", { gain: 0.6, at: ms / 1000, rate: pitch })) sfx.tick(ms / 1000, pitch, kind); });
  },
  /** balletje dat rond rolt; zachter en lager naarmate het afremt. stop() als het valt */
  ballRoll(durMs: number): Playing {
    mark("balletje rolt");
    return loopOr("ball_roll", { gain: 0.75, rate: 1.1, durMs, endRate: 0.55, endGain: 0.3 }, () => loop((c, o) => {
      const src = c.createBufferSource(); src.buffer = noise(c); src.loop = true;
      const f = c.createBiquadFilter(); f.type = "bandpass"; f.Q.value = 3;
      const t = c.currentTime, d = durMs / 1000;
      f.frequency.setValueAtTime(2600, t); f.frequency.exponentialRampToValueAtTime(700, t + d);
      const g = c.createGain(); g.gain.setValueAtTime(0.5, t); g.gain.linearRampToValueAtTime(0.18, t + d);
      const lfo = c.createOscillator(); lfo.frequency.setValueAtTime(14, t); lfo.frequency.linearRampToValueAtTime(3, t + d);
      const lg = c.createGain(); lg.gain.value = 0.2; lfo.connect(lg); lg.connect(g.gain);
      src.connect(f); f.connect(g); g.connect(o); src.start(); lfo.start();
      return [src, lfo];
    }));
  },
  /** balletje dat stuitert en in een vakje valt */
  ballBounce(n = 5): void {
    mark("balletje stuitert");
    let t = 0, gap = 0.16, g = 0.5;
    for (let i = 0; i < n; i++) {
      if (!sample("ball_bounce", { gain: g, at: t, rate: 1.1 - i * 0.04 }) && !sample("metal_light", { gain: g, at: t, rate: 1.4 - i * 0.05 })) { burst(0.03, { freq: 2800 - i * 150, q: 8, gain: g, at: t }); tone(900 - i * 60, 0.04, { type: "triangle", gain: g * 0.4, at: t }); }
      t += gap; gap *= 0.72; g *= 0.7;
    }
    if (!sample("ball_drop", { gain: 0.5, at: t }) && !sample("plate_light", { gain: 0.3, at: t, rate: 1.6 })) burst(0.08, { freq: 1200, q: 2, gain: 0.25, at: t });   // valt in het vak
  },
  /** rollen van een gokautomaat: mechanisch zoemen met tikken; stop() per rol of in één keer */
  reelSpin(): Playing {
    mark("rollen draaien");
    return reelLoop = loopOr("reel_spin", { gain: 0.6 }, () => loop((c, o) => {
      const src = c.createBufferSource(); src.buffer = noise(c); src.loop = true;
      const f = c.createBiquadFilter(); f.type = "lowpass"; f.frequency.value = 900;
      const g = c.createGain(); g.gain.value = 0.25;
      const hum = c.createOscillator(); hum.type = "sawtooth"; hum.frequency.value = 55;
      const hg = c.createGain(); hg.gain.value = 0.05;
      const am = c.createOscillator(); am.frequency.value = 18;            // tikkende symbolen
      const ag = c.createGain(); ag.gain.value = 0.12; am.connect(ag); ag.connect(g.gain);
      src.connect(f); f.connect(g); g.connect(o); hum.connect(hg); hg.connect(o);
      src.start(); hum.start(); am.start();
      return [src, hum, am];
    }));
  },
  /** één rol komt tot stilstand (klonk) */
  reelStop(index = 0): void {
    mark("rol stopt");
    if (reelLoop && reelLoop.slow) reelLoop.slow(0.8);     // de overige rollen draaien hoorbaar trager en zachter
    const pan = (index - 2) * 0.25;
    if (sample("reel_stop", { gain: 0.75, pan })) return;
    tone(110, 0.16, { gain: 0.35, to: 60, pan });
    if (!sample("metal_click", { gain: 0.7, pan })) burst(0.05, { freq: 1500, q: 1.5, gain: 0.35, pan });
  },
  /** hendel overhalen */
  lever(): void { mark("hendel"); if (sample("lever", { gain: 0.8 })) return; if (!sample("metal_latch", { gain: 0.8 })) { for (let i = 0; i < 6; i++) sfx.tick(i * 0.045, 0.6); } sample("metal_click", { gain: 0.6, at: 0.35 }); },
  /** kaart uit de schoen schuiven */
  cardDeal(pan = 0): void { mark("kaart gedeeld"); if (!sample("card_slide", { gain: 0.8, pan })) burst(0.12, { type: "highpass", freq: 1800, to: 5000, gain: 0.28, pan }); },
  /** kaart op het vilt leggen */
  cardPlace(pan = 0): void { mark("kaart neergelegd"); if (!sample("card_place", { gain: 0.9, pan })) { burst(0.05, { freq: 900, q: 1.2, gain: 0.45, pan }); burst(0.02, { freq: 3500, q: 3, gain: 0.15, pan, at: 0.005 }); } },
  /** kaart omdraaien */
  cardFlip(pan = 0): void { mark("kaart omgedraaid"); if (!sample("card_shove", { gain: 0.8, pan })) { burst(0.06, { type: "highpass", freq: 2500, to: 6000, gain: 0.25, pan }); burst(0.03, { freq: 1100, q: 2, gain: 0.3, pan, at: 0.07 }); } },
  /** kaarten in een waaier uitspreiden */
  cardFan(): void { mark("kaarten uitspreiden"); if (!sample("card_fan", { gain: 0.8 })) sfx.shuffle(); },
  /** schudden van de kaarten */
  shuffle(): void { mark("schudden"); if (!sample("card_shuffle", { gain: 0.8 })) for (let i = 0; i < 18; i++) burst(0.03, { freq: 2500 + Math.random() * 1500, q: 2, gain: 0.12, at: i * 0.04 }); },
  /** één fiche op het vilt of op een stapel */
  chip(pan = 0): void { mark("fiche"); if (!sample("chip_lay", { gain: 0.9, pan })) { tone(2400 + Math.random() * 300, 0.09, { gain: 0.18, pan }); tone(3300, 0.06, { gain: 0.1, pan, at: 0.004 }); burst(0.02, { freq: 5000, q: 4, gain: 0.15, pan }); } },
  /** stapel fiches (uitbetaling, inzet verplaatsen) */
  chips(n = 5, pan = 0): void {
    mark("fiches");
    if (!sample(n > 3 ? "chips_stack" : "chips_collide", { gain: 0.9, pan })) for (let i = 0; i < n; i++) setTimeout(() => sfx.chip(pan), i * (55 + Math.random() * 30));
  },
  /** munten (uitbetaling gokautomaat) */
  coins(n = 8): void {
    mark("munten");
    const rounds = Math.max(1, Math.round(n / 8));
    let ok = true;
    for (let r = 0; r < rounds; r++) ok = sample("coins", { gain: 0.8, at: r * 0.45 }) && ok;
    if (!ok) for (let i = 0; i < n; i++) { tone(3200 + Math.random() * 900, 0.25, { gain: 0.1, at: i * 0.07 }); tone(5200, 0.12, { gain: 0.05, at: i * 0.07 + 0.01 }); }
  },
  /** dobbelstenen schudden in een beker */
  diceShake(ms = 900): void {
    mark("dobbelstenen schudden");
    let ok = true;
    for (let t = 0; t < ms / 1000; t += 0.55) ok = sample("dice_shake", { gain: 0.8, at: t }) && ok;
    if (!ok) for (let t = 0; t < ms / 1000; t += 0.05) burst(0.03, { freq: 1500 + Math.random() * 800, q: 3, gain: 0.2, at: t });
  },
  /** dobbelstenen rollen en stuiteren */
  diceRoll(n = 2): void {
    mark("dobbelstenen rollen");
    if (sample(n > 1 ? "dice_throw" : "die_throw", { gain: 0.9 })) return;
    for (let d = 0; d < n; d++) { let t = d * 0.03, gap = 0.12, g = 0.4; for (let i = 0; i < 6; i++) { burst(0.025, { freq: 1800, q: 5, gain: g, at: t, pan: d % 2 ? 0.3 : -0.3 }); t += gap; gap *= 0.75; g *= 0.72; } }
  },
  /** winst: 1 = klein, 2 = groot, 3 = jackpot */
  win(level = 1): void {
    mark(level >= 3 ? "jackpot" : level === 2 ? "grote winst" : "winst");
    if (sample(`win_${Math.max(1, Math.min(3, Math.round(level)))}`, { gain: level >= 3 ? 0.85 : 0.7 })) return;
    const notes = [523.25, 659.25, 783.99, 1046.5, 1318.5, 1568];
    const n = level >= 3 ? 6 : level === 2 ? 5 : 3;
    for (let r = 0; r < (level >= 3 ? 3 : 1); r++)
      for (let i = 0; i < n; i++) { tone(notes[i] ?? 1046.5, 0.35, { type: "triangle", gain: 0.18, at: r * 0.6 + i * 0.09 }); tone((notes[i] ?? 1046.5) * 2, 0.2, { gain: 0.05, at: r * 0.6 + i * 0.09 }); }
    if (level >= 2) sfx.coins(level >= 3 ? 24 : 10);
  },
  /** verlies: rustig en kort */
  lose(): void { mark("verlies"); if (sample("lose", { gain: 0.55 })) return; tone(330, 0.3, { type: "triangle", gain: 0.12, to: 220 }); },
  /** sfeer: de sfeermuziek van het gekozen muziekkanaal (geen geroezemoes). De muziek loopt door in de hele app;
   *  stop() doet daarom niets. Dempen kan alleen met setBackgroundOn (achtergrondknop / instellingen). */
  ambience(): Playing {
    mark("sfeer");
    startMusic();
    return { stop() { /* muziek van het app-kanaal loopt door */ } };
  },
  /** muziek of jingle uit een bestand (GELUID-blok), bv. import thema from "./assets/thema.mp3".
   *  Muziek in een lus is achtergrondgeluid (dempbaar met setBackgroundOn); een jingle (geen lus) klinkt altijd. */
  playUrl(url: string, opts: { loop?: boolean; gain?: number; background?: boolean } = {}): Playing {
    mark("muziek");
    if (opts.loop && !SCOPE.music) return { stop() { /* scope: geen muziekachtergrond */ } };
    if (opts.loop && MUSIC.length) {                 // spellen hebben geen eigen muziek: het app-muziekkanaal speelt
      startMusic();
      return { stop() { /* muziek van het app-kanaal loopt door */ } };
    }
    const c = ac(); const o = out(opts.background ?? !!opts.loop);
    if (!c || !o) return { stop() { /* geen audio */ } };
    const g = c.createGain(); g.gain.value = opts.gain ?? 0.5; g.connect(o);
    if (opts.loop && typeof Audio !== "undefined") {
      // Muziek in een lus (minuten lang) streamen via een audio-element: niet in één keer decoderen (geheugen).
      const el = new Audio(); el.src = url; el.loop = true; el.preload = "auto";
      let gone = false;
      try { c.createMediaElementSource(el).connect(g); } catch { /* al gekoppeld */ }
      const play = (): void => { if (!gone) void el.play().catch(() => { /* wacht op de eerste klik */ }); };
      play();
      ["pointerdown", "keydown", "touchstart"].forEach((e) => window.addEventListener(e, play, { once: true, passive: true }));
      return {
        stop(ms = 600) {
          gone = true; const t = c.currentTime;
          g.gain.setValueAtTime(g.gain.value, t); g.gain.linearRampToValueAtTime(0, t + ms / 1000);
          setTimeout(() => { el.pause(); el.removeAttribute("src"); el.load(); }, ms + 50);
        },
      };
    }
    let src: AudioBufferSourceNode | null = null; let stopped = false;
    void fetch(url).then((r) => r.arrayBuffer()).then((b) => c.decodeAudioData(b)).then((buf) => {
      if (stopped) return;
      src = c.createBufferSource(); src.buffer = buf; src.loop = !!opts.loop; src.connect(g); src.start();
    }).catch(() => { /* afspelen mislukt: stil verder */ });
    return {
      stop(ms = 400) {
        stopped = true; const t = c.currentTime;
        g.gain.setValueAtTime(g.gain.value, t); g.gain.linearRampToValueAtTime(0, t + ms / 1000);
        if (src) { try { src.stop(t + ms / 1000 + 0.05); } catch { /* al gestopt */ } }
      },
    };
  },
};
