export type Resource = { totaal: number; gebruikt: number; vrij: number };
export type Capaciteit = { cpu: Resource; geheugen: Resource; schijf: Resource };
export type HostView = {
  id: number;
  naam: string;
  label: string;
  node: string;
  adres: string;
  token_id: string;
  status: string;
  laatst_gezien?: string;
  capaciteit: Capaciteit;
};
export type HostOverview = { hosts: HostView[]; totalen: Capaciteit; online: number; offline: number };
export type HostCheckResult = { status: string; node: string; nodes: string[] };
export type HistoryPoint = { tijd: number; cpu: number; geheugen: number; schijf: number };
export type HostHistory = { status: string; punten: HistoryPoint[] };
export type CpuInfo = { cores: number; usage_pct: number };
export type MemInfo = { used: number; total: number };
export type StorageInfo = { name: string; used: number; total: number };
export type NetIface = { name: string; status: string; rx_bytes: number; tx_bytes: number };
export type HostDetail = HostView & { cpu: CpuInfo; memory: MemInfo; storage: StorageInfo[]; network: NetIface[] };
export type ContainerInfo = { id: number; name: string; status: string; cpu_pct: number; mem_used: number; mem_total: number };
export type HostInput = {
  naam: string; adres: string; token_id: string; token_secret: string; node?: string; label?: string;
  /** Alleen true na het vakje 'Zelfondertekend certificaat accepteren'; weglaten = certificaat controleren. */
  zelfondertekend_accepteren?: boolean;
};
export type ApiErrorBody = { error?: string; code?: string; fields?: Record<string, string> };
export type FormErrors = { top: string; fields: Record<string, string> };
export type PrivStatus = { recht: string; aanwezig: boolean };
export type PermStatus = { rol: string; rechten: PrivStatus[]; ontbrekend: string[]; compleet: boolean };
export type FixInput = { sleutel?: string; wachtwoord?: string };
/** Body van POST /api/v1/hosts/token-setup (precies één van admin_password en admin_token). */
export type TokenSetupInput = {
  host_url: string;
  admin_user?: string;
  admin_password?: string;
  admin_token?: string;
  user?: string;
  role?: string;
  token_name?: string;
  trust_fingerprint?: string;
  replace?: boolean;
};
export type TokenSetupResult = { token_id: string; token_secret: string; connection_ok: boolean };
/** Ruwe waarden van het paneel 'Token automatisch aanmaken'. */
export type TokenFormValues = {
  hostUrl: string; adminUser: string; adminSecret: string; user: string; role: string; tokenName: string;
  trust: boolean; fingerprint: string; replace: boolean;
};
