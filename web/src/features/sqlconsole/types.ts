export type ClusterOption = { id: number; name: string; status: string };
export type ClusterPageDto = { items: ClusterOption[]; next: string };
export type OpenInput = { cluster_id: number; database: string; user: string };
export type SessionView = { id: string; cluster_id: number; database: string; user: string; expires_at: string };
export type QueryInput = { sql: string; limit: number; timeout_seconds: number };
export type QueryResult = {
  status: string;
  columns: string[];
  rows: unknown[][];
  row_count: number;
  truncated: boolean;
  message: string;
  error: string;
  duration_ms: number;
};
export type HistoryItem = {
  id: number;
  database: string;
  user: string;
  sql: string;
  status: string;
  rows: number;
  duration_ms: number;
  created_at: string;
};
export type HistoryPage = { items: HistoryItem[]; next: string };
export type ApiErrorBody = { error?: string };
