export type DbNode = { nodeId: number; seq: number; status: string };
export type DbCluster = { id: number; name: string; status: string; nodes: DbNode[] };
export type TrendPoint = {
  nodeId: number;
  at: string;
  status: string;
  cpuPercent: number;
  memUsed: number;
  memTotal: number;
  diskUsed: number;
  diskTotal: number;
  tabletLeaders: number;
};
export type TrendPage = { items: TrendPoint[]; next: string };
/** Gemiddelde reeks over alle nodes, per meettijdstip (oplopend). Waarden in procenten 0..100. */
export type TrendSeries = { times: string[]; cpu: number[]; mem: number[]; disk: number[] };
