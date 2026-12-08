import { test, eq, ok } from "../../gen/testing";
import { isFailedStatus, operationFailed, operationFinished, stepStatusLabel } from "./steps_logic";

test("FAILED is Mislukt, nooit In uitvoering", () => {
  eq(stepStatusLabel("FAILED"), "Mislukt");
  eq(stepStatusLabel("failed"), "Mislukt");
  eq(stepStatusLabel("RUNNING"), "In uitvoering");
  eq(stepStatusLabel("DONE"), "Voltooid");
});

test("mislukte stap bij lopende operatie telt als mislukt en klaar", () => {
  const op = { status: "RUNNING", steps: [{ seq: 1, name: "a", status: "failed", resumable: true, lastLog: "" }] };
  ok(operationFailed(op));
  ok(operationFinished(op));
  ok(isFailedStatus("FAILED"));
});

test("lopende operatie is niet klaar", () => {
  ok(!operationFinished({ status: "RUNNING", steps: [] }));
  ok(operationFinished({ status: "DONE", steps: [] }));
});
