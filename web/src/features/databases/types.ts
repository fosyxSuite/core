export type ClusterView = {
  id: number; name: string; version: string; nodeCount: number; replicationFactor: number;
  status: string; owner: string; database: string; user: string; createdAt: string;
};
export type NodeView = {
  id: number; seq: number; proxmoxNode: string; containerId: number; ip: string;
  vcpu: number; memoryMb: number; diskGb: number; status: string;
};
export type ClusterDetail = ClusterView & { nodes: NodeView[] };
export type ClusterPage = { items: ClusterView[]; next: string };
export type NodeSpec = { vcpu: number; memoryMb: number; diskGb: number };
export type StorageFree = { name: string; availGb: number };
export type HostCapacity = { cores: number; memFreeMb: number; storages: StorageFree[] };
export type NetworkInput = { bridge: string; mode: string; ips: string[]; gateway: string };
export type ProposalInput = { nodes: number; mode: string; storage: string; network: NetworkInput; host: number };
export type Proposal = {
  nodes: number; replicationFactor: number; mode: string; perNode: NodeSpec; storage: string;
  network: NetworkInput; warnings: string[]; host: HostCapacity;
};
export type ClusterInput = {
  host: number; naam: string; nodes: number; version: string; idempotency_key: string;
  storage: string; bridge: string; vcpu: number; memory_mb: number; disk_gb: number;
};
export type InstallStarted = { id: string; cluster_id: number; status: string; bestaand: boolean };
/** Ruwe invoer van de wizard (alles tekst, zoals in de velden). */
export type WizardForm = { host: string; naam: string; nodes: string; version: string };
export type InfoRow = { label: string; value: string };
export type ClusterActions = { start: boolean; stop: boolean; remove: boolean };
