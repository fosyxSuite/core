export type OperationStatus = "PENDING" | "RUNNING" | "DONE" | "FAILED";
export type StepStatus = OperationStatus | "SKIPPED";

export type StepView = { seq: number; name: string; status: string; resumable: boolean; lastLog: string };
export type OperationDetail = {
  id: string; clusterId: number; type: string; status: string; reason: string; progress: number;
  createdAt: string; updatedAt: string; steps: StepView[];
};
export type LogView = { id: string; stepSeq: number; level: string; message: string; createdAt: string };
export type LogPage = { items: LogView[]; next: string };
export type CurrentUser = { id: number; username: string; role: string };
export type ApiErrorBody = { error?: string };
