import { test, eq } from "../../gen/testing";
import { chartPoints, freeLabel, hostIdFromHash, hostUsage } from "./overview_logic";
import type { HostDetail } from "./types";

const GB = 1024 ** 3;
const cap = {
  cpu: { totaal: 8, gebruikt: 1, vrij: 7 },
  geheugen: { totaal: 16 * GB, gebruikt: 4 * GB, vrij: 12 * GB },
  schijf: { totaal: 100 * GB, gebruikt: 20 * GB, vrij: 80 * GB },
};

test("hostIdFromHash leest het id uit de hash", () => {
  eq(hostIdFromHash("#/host-monitoring?id=3"), 3);
  eq(hostIdFromHash("#/host-monitoring?x=1&id=12"), 12);
});

test("hostIdFromHash geeft null bij ongeldige invoer", () => {
  eq(hostIdFromHash("#/hosts"), null);
  eq(hostIdFromHash("#/host-monitoring"), null);
  eq(hostIdFromHash("#/host-monitoring?id=abc"), null);
  eq(hostIdFromHash("#/host-monitoring?id=0"), null);
  eq(hostIdFromHash("#/host-monitoring?id=-2"), null);
});

test("freeLabel toont vrije kernen, geheugen en schijf", () => {
  eq(freeLabel(cap), "Vrij: 7 kernen · 12 GB geheugen · 80 GB schijf");
  eq(freeLabel({ ...cap, cpu: { totaal: 8, gebruikt: 0.5, vrij: 7.5 } }).startsWith("Vrij: 7,5 kernen"), true);
  eq(freeLabel({ ...cap, cpu: { totaal: 8, gebruikt: 9, vrij: -1 } }).startsWith("Vrij: 0 kernen"), true);
});

test("hostUsage geeft procenten voor cpu, geheugen en schijf", () => {
  const d = {
    cpu: { cores: 8, usage_pct: 12.5 },
    memory: { used: 4 * GB, total: 16 * GB },
    storage: [{ name: "a", used: 10 * GB, total: 50 * GB }, { name: "b", used: 30 * GB, total: 50 * GB }],
  } as unknown as HostDetail;
  eq(hostUsage(d), { cpu: 13, mem: 25, disk: 40 });
  const leeg = { cpu: { cores: 0, usage_pct: 0 }, memory: { used: 0, total: 0 }, storage: [] } as unknown as HostDetail;
  eq(hostUsage(leeg), { cpu: 0, mem: 0, disk: 0 });
});

test("chartPoints maakt SVG-punten", () => {
  eq(chartPoints([0, 100], 100, 50), "0,50 100,0");
  eq(chartPoints([50, 150, -10], 100, 100), "0,50 50,0 100,100");
  eq(chartPoints([40], 100, 100), "0,60 100,60");
  eq(chartPoints([], 100, 100), "");
});
