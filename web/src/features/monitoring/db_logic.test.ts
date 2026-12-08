import { test, eq, ok } from "../../gen/testing";
import { aggregateTrend, clusterStatusLabel, nodeStatusLabel, sparkPoints, statusLevel } from "./db_logic";
import type { TrendPoint } from "./db_types";

const pt = (nodeId: number, at: string, cpu: number, mu: number, mt: number, du: number, dt: number): TrendPoint => ({
  nodeId, at, status: "UP", cpuPercent: cpu, memUsed: mu, memTotal: mt, diskUsed: du, diskTotal: dt, tabletLeaders: 0,
});

test("nodeStatusLabel vertaalt de nodestatussen", () => {
  eq(nodeStatusLabel("UP"), "Actief");
  eq(nodeStatusLabel("DOWN"), "Gestopt");
  eq(nodeStatusLabel("UNHEALTHY"), "Niet gezond");
  eq(nodeStatusLabel("UNKNOWN"), "Onbekend");
  eq(nodeStatusLabel("iets"), "Onbekend");
});

test("clusterStatusLabel vertaalt de clusterstatussen", () => {
  eq(clusterStatusLabel("RUNNING"), "Actief");
  eq(clusterStatusLabel("DEGRADED"), "Verminderd");
  eq(clusterStatusLabel("STOPPED"), "Gestopt");
  eq(clusterStatusLabel("???"), "Onbekend");
});

test("statusLevel kiest de badgekleur", () => {
  eq(statusLevel("UP"), "ok");
  eq(statusLevel("RUNNING"), "ok");
  eq(statusLevel("DOWN"), "bad");
  eq(statusLevel("DEGRADED"), "bad");
  eq(statusLevel("UNKNOWN"), "neutral");
  eq(statusLevel("STOPPED"), "neutral");
});

test("aggregateTrend middelt over nodes en sorteert op tijd", () => {
  const s = aggregateTrend([
    pt(1, "2026-12-08T10:15:00Z", 10, 50, 100, 10, 100),
    pt(2, "2026-12-08T10:15:00Z", 30, 150, 300, 30, 100),
    pt(1, "2026-12-08T10:00:00Z", 5, 10, 100, 20, 100),
  ]);
  eq(s.times, ["2026-12-08T10:00:00Z", "2026-12-08T10:15:00Z"]);
  eq(s.cpu, [5, 20]);
  eq(s.mem, [10, 50]);
  eq(s.disk, [20, 20]);
});

test("aggregateTrend zonder punten of met totaal 0", () => {
  eq(aggregateTrend([]), { times: [], cpu: [], mem: [], disk: [] });
  const s = aggregateTrend([pt(1, "2026-12-08T10:00:00Z", 150, 5, 0, 5, 0)]);
  eq(s.mem, [0]);
  eq(s.cpu, [100]);
});

test("sparkPoints rekent waarden om naar SVG-punten", () => {
  eq(sparkPoints([0, 100], 100, 50), "0,50 100,0");
  eq(sparkPoints([50], 100, 50), "50,25");
  eq(sparkPoints([], 100, 50), "");
  eq(sparkPoints([-5, 500], 100, 50), "0,50 100,0");
  ok(sparkPoints([10, 20, 30], 90, 40).split(" ").length === 3);
});
