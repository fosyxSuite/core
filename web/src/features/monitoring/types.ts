import type { DbCluster } from "./db_types";

export type AppStatus = {
  naam: string;
  containerstatus: string;
  gezondheid: string;
  cpu_procent: number;
  geheugen_gebruikt: number;
  geheugen_totaal: number;
  schijf_gebruikt: number;
  schijf_totaal: number;
  versie: string;
  niet_gezond: boolean;
};
export type HostMonitor = { id: number; naam: string; status: string; applicaties: AppStatus[]; databases?: DbCluster[] };
