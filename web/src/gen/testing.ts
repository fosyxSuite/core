// Gegenereerd door DevTeam2. Kleine testhulp zonder npm-pakketten: test(), eq(), ok(), rejects().
type Case = { name: string; fn: () => void | Promise<void> };
const g = globalThis as unknown as { __dt2tests?: Case[] };
const cases: Case[] = (g.__dt2tests ||= []);
export function test(name: string, fn: () => void | Promise<void>): void { cases.push({ name, fn }); }
export function eq<T>(actual: T, expected: T, msg = ""): void {
  const a = JSON.stringify(actual), e = JSON.stringify(expected);
  if (a !== e) throw new Error(`${msg ? msg + ": " : ""}verwacht ${e}, kreeg ${a}`);
}
export function ok(cond: unknown, msg = "voorwaarde is niet waar"): void { if (!cond) throw new Error(msg); }
export async function rejects(fn: () => Promise<unknown>, msg = "verwachtte een fout"): Promise<void> {
  try { await fn(); } catch { return; }
  throw new Error(msg);
}
