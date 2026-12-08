// Gegenereerd door DevTeam2: rollende dobbelstenen (3D). NIET MET DE HAND WIJZIGEN.
// Gebruik: import { mountDice } from "../../gen/dice";
//   const dice = mountDice(el, { count: 3 });          // el: element met vaste grootte (de tafel)
//   await dice.roll([4, 5, 6]);                         // uitkomst van de server; die ligt na de worp BOVEN
// De stenen tuimelen over de tafel, stuiteren en komen tot stilstand; het BOVENVLAK is altijd de uitkomst.

import { sfx, unlock } from "./sfx";

export type DiceStyle = "casino" | "ivoor" | "neon";
export const DICE_STYLE: DiceStyle = "casino";
export interface DiceOptions { count?: number; style?: DiceStyle }
export interface RollOptions { shake?: boolean; sound?: boolean; durationMs?: number }
export interface Dice { roll(values: number[], o?: RollOptions): Promise<void>; show(values: number[]): void; readonly rolling: boolean; destroy(): void }

// Vlak in de steen (lokaal) → draaiing die dat vlak naar boven (naar de kijker, loodrecht op de tafel) brengt.
// Vlakken: voor=1, achter=6, rechts=3, links=4, boven=2, onder=5 (overstaande vlakken samen 7).
const FACE_ROT: Record<number, [number, number]> = { 1: [0, 0], 6: [0, 180], 3: [0, -90], 4: [0, 90], 2: [-90, 0], 5: [90, 0] };
const PIPS: Record<number, number[]> = { 1: [5], 2: [1, 9], 3: [1, 5, 9], 4: [1, 3, 7, 9], 5: [1, 3, 5, 7, 9], 6: [1, 3, 4, 6, 7, 9] };
const STYLES: Record<DiceStyle, string> = {
  casino: "--f:linear-gradient(145deg,#e5383b,#9d0208);--p:#fff;--e:#6a040f;--g:0 0 0 1px #0003 inset",
  ivoor: "--f:linear-gradient(145deg,#fffdf5,#e9e2cf);--p:#1b1b1b;--e:#b9ae90;--g:0 0 0 1px #0002 inset",
  neon: "--f:linear-gradient(145deg,#1e293b,#0b1120);--p:#22d3ee;--e:#020617;--g:0 0 10px #22d3ee88 inset",
};

function css(): void {
  if (document.getElementById("dt2-dice-css")) return;
  const s = document.createElement("style"); s.id = "dt2-dice-css";
  s.textContent = `.dt2-dice{position:relative;width:100%;height:100%;perspective:900px;overflow:hidden}
.dt2-dice .tafel{position:absolute;inset:0;transform-style:preserve-3d;transform:rotateX(48deg)}
.dt2-dice .pos{position:absolute;transform-style:preserve-3d}
.dt2-dice .cube{position:absolute;inset:0;transform-style:preserve-3d}
.dt2-dice .face{position:absolute;inset:0;border-radius:16%;background:var(--f);box-shadow:var(--g);display:grid;grid-template:repeat(3,1fr)/repeat(3,1fr);padding:12%;box-sizing:border-box;backface-visibility:hidden;outline:1px solid var(--e)}
.dt2-dice .face i{width:62%;height:62%;margin:auto;border-radius:50%;background:var(--p);box-shadow:0 1px 1px #0006 inset}
.dt2-dice .shadow{position:absolute;border-radius:50%;background:radial-gradient(#0008,#0000 70%);transform:translateZ(1px)}`;
  document.head.appendChild(s);
}

export function mountDice(el: HTMLElement, o: DiceOptions = {}): Dice {
  css();
  const style: DiceStyle = o.style || DICE_STYLE;
  const n = Math.max(1, Math.min(6, o.count || 2));
  const reduce = typeof matchMedia !== "undefined" && matchMedia("(prefers-reduced-motion: reduce)").matches;
  const root = document.createElement("div"); root.className = "dt2-dice"; root.setAttribute("style", STYLES[style]);
  const table = document.createElement("div"); table.className = "tafel"; root.appendChild(table);
  el.appendChild(root);
  const dice = Array.from({ length: n }, () => {
    const pos = document.createElement("div"); pos.className = "pos";
    const sh = document.createElement("div"); sh.className = "shadow";
    const cube = document.createElement("div"); cube.className = "cube";
    pos.appendChild(sh); pos.appendChild(cube); table.appendChild(pos);
    return { pos, cube, sh, x: 0, y: 0 };
  });
  let size = 60, rolling = false;
  const faces = (cube: HTMLElement, s: number): void => {
    const h = s / 2, T: Record<number, string> = {
      1: `translateZ(${h}px)`, 6: `rotateY(180deg) translateZ(${h}px)`, 3: `rotateY(90deg) translateZ(${h}px)`,
      4: `rotateY(-90deg) translateZ(${h}px)`, 2: `rotateX(90deg) translateZ(${h}px)`, 5: `rotateX(-90deg) translateZ(${h}px)`,
    };
    cube.innerHTML = [1, 2, 3, 4, 5, 6].map((v) => `<div class="face" style="transform:${T[v]}">${
      Array.from({ length: 9 }, (_, k) => (PIPS[v].includes(k + 1) ? "<i></i>" : "<span></span>")).join("")}</div>`).join("");
  };
  const layout = (): void => {
    const r = el.getBoundingClientRect();
    size = Math.max(28, Math.min(r.width / (n + 1.6), r.height * 0.32));
    dice.forEach((d, i) => {
      d.x = r.width / 2 + (i - (n - 1) / 2) * size * 1.45 - size / 2; d.y = r.height * 0.45 - size / 2 + (i % 2 ? size * 0.35 : -size * 0.1);
      Object.assign(d.pos.style, { width: `${size}px`, height: `${size}px`, left: `${d.x}px`, top: `${d.y}px` });
      Object.assign(d.sh.style, { left: `-${size * 0.15}px`, top: `-${size * 0.15}px`, width: `${size * 1.3}px`, height: `${size * 1.3}px` });
      d.cube.style.transform = d.cube.style.transform || "translateZ(" + size / 2 + "px)";
      faces(d.cube, size);
    });
  };
  const ro = typeof ResizeObserver !== "undefined" ? new ResizeObserver(layout) : null;
  if (ro) ro.observe(el);
  layout();
  const finalT = (v: number, spin: number, extra = [0, 0]): string => {
    const [rx, ry] = FACE_ROT[v] || [0, 0];
    return `translateZ(${size / 2}px) rotateZ(${spin}deg) rotateX(${rx + extra[0]}deg) rotateY(${ry + extra[1]}deg)`;
  };

  function show(values: number[]): void {
    dice.forEach((d, i) => { d.cube.style.transform = finalT(values[i] || 1, (i * 37) % 40 - 20); d.pos.style.transform = ""; });
  }

  function roll(values: number[], ro2: RollOptions = {}): Promise<void> {
    if (rolling) return Promise.resolve();
    rolling = true;
    const sound = ro2.sound !== false, dur = (ro2.durationMs ?? 1900 + Math.random() * 500) * (reduce ? 0.35 : 1);
    const shakeMs = ro2.shake && !reduce ? 800 : 0;
    if (sound) { unlock(); if (shakeMs) sfx.diceShake(shakeMs); }
    const throwNow = (): Promise<void> => {
      if (sound) sfx.diceRoll(n);
      const anims = dice.map((d, i) => {
        const v = Math.max(1, Math.min(6, Math.round(values[i] || 1))), spin = Math.random() * 50 - 25;
        const ex = [360 * (2 + Math.floor(Math.random() * 2)), 360 * (1 + Math.floor(Math.random() * 2))];
        const from = finalT(1 + Math.floor(Math.random() * 6), spin + 180, [Math.random() * 360 - ex[0], Math.random() * 360 - ex[1]]);
        const sx = -size * (2.5 + i * 0.6), sy = size * (1.2 - i * 0.5), hz = size * 2.2;
        const pos = d.pos.animate([
          { transform: `translate3d(${sx}px,${sy}px,${hz}px)` }, { transform: `translate3d(${sx * 0.45}px,${sy * 0.45}px,0px)`, offset: 0.32 },
          { transform: `translate3d(${sx * 0.2}px,${sy * 0.2}px,${hz * 0.35}px)`, offset: 0.52 }, { transform: `translate3d(${sx * 0.06}px,${sy * 0.06}px,0px)`, offset: 0.7 },
          { transform: `translate3d(${sx * 0.02}px,0px,${hz * 0.08}px)`, offset: 0.82 }, { transform: "translate3d(0px,0px,0px)", offset: 0.9 },
          { transform: "translate3d(0px,0px,0px)" }], { duration: dur, easing: "cubic-bezier(.2,.7,.3,1)", fill: "forwards" });
        const rot = d.cube.animate([{ transform: from }, { transform: finalT(v, spin), offset: 0.9 }, { transform: finalT(v, spin) }],
          { duration: dur, easing: "cubic-bezier(.15,.6,.25,1)", fill: "forwards" });
        return Promise.all([pos.finished, rot.finished]).then(() => { d.cube.style.transform = finalT(v, spin); });
      });
      return Promise.all(anims).then(() => { rolling = false; });
    };
    if (!shakeMs) return throwNow();
    const jig = dice.map((d) => d.pos.animate([{ transform: "translate3d(0,0,20px)" }, { transform: "translate3d(6px,-4px,26px) rotate(8deg)" },
      { transform: "translate3d(-6px,3px,18px) rotate(-6deg)" }, { transform: "translate3d(0,0,20px)" }], { duration: 160, iterations: Math.ceil(shakeMs / 160) }));
    return Promise.all(jig.map((a) => a.finished)).then(throwNow);
  }

  return { roll, show, get rolling() { return rolling; }, destroy() { if (ro) ro.disconnect(); root.remove(); } };
}
