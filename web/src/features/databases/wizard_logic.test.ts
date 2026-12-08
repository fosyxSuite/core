import { test, eq, ok } from "../../gen/testing";
import { CAPACITY_MESSAGE, NO_HOST_MESSAGE, capacityProblem, nodesDefault, resolveDefault, shortageText, validateNodes } from "./wizard_logic";
import type { HostCapacity } from "./types";

const big: HostCapacity = { cores: 16, memFreeMb: 32768, storages: [{ name: "local", availGb: 500 }] };
const tight: HostCapacity = { cores: 16, memFreeMb: 14234, storages: [{ name: "local", availGb: 500 }] };
const UITLEG = "1 node geeft geen bescherming tegen uitval; 3 nodes vragen meer geheugen.";

for (const v of ["", " ", "0", "-1", "2", "10", "abc", "1.5"]) {
  test(`aantal nodes '${v}' is ongeldig`, () => eq(validateNodes(v), "Kies 1 of 3 of meer nodes"));
}
for (const v of ["1", "3", "4", "9", " 3 "]) {
  test(`aantal nodes '${v}' is geldig`, () => eq(validateNodes(v), ""));
}

test("host met genoeg ruimte: standaard 3 zonder hint", () => {
  const d = nodesDefault(big);
  eq(d.nodes, 3);
  eq(d.hint, "");
});

test("13,9 GiB vrij: standaard 1 met exacte uitleg", () => {
  const d = nodesDefault(tight);
  eq(d.nodes, 1);
  eq(d.hint, UITLEG);
});

test("capaciteit onbekend: standaard 1", () => eq(nodesDefault(null).nodes, 1));

test("tekort geheugen in het Nederlands", () => {
  eq(shortageText(3, tight), "Er is 14 GiB geheugen nodig, er is 13,9 GiB vrij. Kies 1 node of een andere host.");
});

test("geen tekort geeft lege tekst", () => {
  eq(shortageText(3, big), "");
  eq(shortageText(1, tight), "");
});

test("capaciteitsmeldingen zijn Nederlands", () => {
  eq(capacityProblem(503), CAPACITY_MESSAGE);
  eq(capacityProblem(null), NO_HOST_MESSAGE);
  ok(!/[Nn]ot enough/.test(capacityProblem(500)));
});

test("nagebootste 503: nodes 1 en Nederlandse melding zonder technische tekst", async () => {
  const fake = async (): Promise<HostCapacity | null> => { throw Object.assign(new Error("Service Unavailable"), { status: 503 }); };
  const d = await resolveDefault("1", fake);
  eq(d.nodes, 1);
  eq(d.text, "De capaciteit van de host kan niet worden opgehaald. Probeer het later opnieuw of kies een andere host.");
  ok(!/503|Unavailable|\{/.test(d.text));
});

test("andere fout bij ophalen geeft dezelfde melding", async () => {
  const d = await resolveDefault("2", async () => { throw new Error("boom"); });
  eq(d.nodes, 1);
  eq(d.text, CAPACITY_MESSAGE);
});

test("lege hostlijst: nodes 1 en melding over koppelen", async () => {
  let called = false;
  const d = await resolveDefault("", async () => { called = true; return big; });
  eq(d.nodes, 1);
  eq(d.text, "Er is geen Proxmox-host gekoppeld. Koppel eerst een host bij Hosts.");
  eq(called, false);
});

test("ophalen lukt: 3 bij ruime host, 1 met uitleg bij krappe host", async () => {
  const a = await resolveDefault("1", async () => big);
  eq(a.nodes, 3);
  eq(a.text, "");
  const b = await resolveDefault("1", async () => tight);
  eq(b.nodes, 1);
  eq(b.text, UITLEG);
});
