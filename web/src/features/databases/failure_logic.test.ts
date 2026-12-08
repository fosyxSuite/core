import { test, eq } from "../../gen/testing";
import { failureDetail } from "./failure_logic";

const log = (stepSeq: number, level: string, message: string) => ({ id: "x", stepSeq, level, message, createdAt: "" });

test("foutmelding uit de logs van de mislukte stap", () => {
  const logs = [log(3, "info", "download"), log(3, "error", "checksum klopt niet"), log(4, "error", "andere")];
  eq(failureDetail(logs, 3, "onbekend"), "checksum klopt niet");
});

test("zonder stap-match de laatste error, zonder error de fallback", () => {
  eq(failureDetail([log(1, "ERROR", " boem ")], 9, "x"), "boem");
  eq(failureDetail([log(1, "info", "ok")], 1, "reden"), "reden");
});
