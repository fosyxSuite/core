import { test, eq } from "../../gen/testing";
import {
  apiErrorMessage, buildClusterInput, buildProposalInput, clusterActions, clusterHostLabel, clusterStatusLabel, connectionInfo,
  failedStep, formatMb, isOperationFinished, nodeActions, totalResources, validateWizard,
} from "./logic";
import type { ClusterDetail, NodeView, Proposal } from "./types";

const node = (o: Partial<NodeView>): NodeView => ({
  id: 1, seq: 1, proxmoxNode: "pve1", containerId: 100, ip: "10.0.0.5", vcpu: 2, memoryMb: 4096, diskGb: 50, status: "RUNNING", ...o,
});
const good = { host: "1", naam: "mijn-db", nodes: "3", version: "2024.2" };

test("statuslabels", () => {
  eq(clusterStatusLabel("running"), "Actief");
  eq(clusterStatusLabel("PROVISIONING"), "Wordt aangemaakt");
  eq(clusterStatusLabel("zzz"), "Onbekend");
});
test("clusteracties per status", () => {
  eq(clusterActions("RUNNING"), { start: false, stop: true, remove: true });
  eq(clusterActions("STOPPED"), { start: true, stop: false, remove: true });
  eq(clusterActions("PROVISIONING"), { start: false, stop: false, remove: false });
});
test("nodeacties", () => {
  eq(nodeActions("RUNNING"), { start: false, stop: true });
  eq(nodeActions("stopped"), { start: true, stop: false });
});
test("hostlabel uniek", () => {
  eq(clusterHostLabel([node({ proxmoxNode: "pve1" }), node({ proxmoxNode: "pve1" }), node({ proxmoxNode: "pve2" })]), "pve1, pve2");
  eq(clusterHostLabel([]), "—");
});
test("wizard geldig", () => { eq(validateWizard(good), {}); });
test("wizard lege naam, geen host, 2 nodes", () => {
  const e = validateWizard({ host: "", naam: "  ", nodes: "2", version: "" });
  eq(e.host, "Kies een host");
  eq(e.naam, "Naam is verplicht");
  eq(e.nodes, "Kies 1 of minimaal 3 nodes");
  eq(e.version, "Kies een versie");
});
test("wizard naamtekens en nodes", () => {
  eq(validateWizard({ ...good, naam: "Mijn DB" }).naam, "Gebruik kleine letters, cijfers en streepjes");
  eq(validateWizard({ ...good, nodes: "10" }).nodes, "Maximaal 9 nodes");
  eq(validateWizard({ ...good, nodes: "abc" }).nodes, "Kies 1 of minimaal 3 nodes");
  eq(validateWizard({ ...good, nodes: "1" }), {});
});
test("proposal input", () => {
  eq(buildProposalInput(good), { host: 1, nodes: 3, mode: "auto", storage: "", network: { bridge: "", mode: "", ips: [], gateway: "" } });
});
test("cluster input uit voorstel", () => {
  const p: Proposal = {
    nodes: 3, replicationFactor: 3, mode: "auto", perNode: { vcpu: 2, memoryMb: 4096, diskGb: 40 }, storage: "local-lvm",
    network: { bridge: "vmbr0", mode: "dhcp", ips: [], gateway: "" }, warnings: [], host: { cores: 8, memFreeMb: 1, storages: [] },
  };
  const i = buildClusterInput({ ...good, naam: " Mijn-DB " }, p, "k1");
  eq(i.naam, "mijn-db");
  eq([i.host, i.nodes, i.storage, i.bridge, i.vcpu, i.memory_mb, i.disk_gb, i.idempotency_key], [1, 3, "local-lvm", "vmbr0", 2, 4096, 40, "k1"]);
});
test("foutmeldingen", () => {
  eq(apiErrorMessage(401, "x"), "Je sessie is verlopen. Log opnieuw in.");
  eq(apiErrorMessage(403, "forbidden"), "Geen toegang");
  eq(apiErrorMessage(404, "weg"), "Niet gevonden: weg");
  eq(apiErrorMessage(500, ""), "De server gaf een fout.");
  eq(apiErrorMessage(502, "host"), "De server gaf een fout: host");
  eq(apiErrorMessage(409, "invalid status transition"), "invalid status transition");
  eq(apiErrorMessage(400, ""), "Er ging iets mis. Probeer het opnieuw.");
});
test("operatie klaar", () => {
  eq(isOperationFinished("done"), true);
  eq(isOperationFinished("FAILED"), true);
  eq(isOperationFinished("RUNNING"), false);
});
test("mislukte stap", () => {
  const s = (seq: number, status: string) => ({ seq, name: `s${seq}`, status, resumable: true, lastLog: "" });
  eq(failedStep([s(1, "DONE"), s(2, "FAILED"), s(3, "PENDING")])?.seq, 2);
  eq(failedStep([s(1, "DONE")]), null);
});
test("verbindingsgegevens", () => {
  const d: ClusterDetail = {
    id: 1, name: "a", version: "v", nodeCount: 1, replicationFactor: 1, status: "RUNNING", owner: "", database: "app", user: "yb",
    createdAt: "", nodes: [node({ ip: "" }), node({ ip: "10.0.0.7" })],
  };
  eq(connectionInfo(d).map((r) => r.value), ["10.0.0.7", "5433", "app", "yb", "postgresql://yb@10.0.0.7:5433/app"]);
  eq(connectionInfo({ ...d, nodes: [], user: "" })[4]?.value, "—");
});
test("totalen en formaat", () => {
  eq(totalResources([node({}), node({ vcpu: 4, memoryMb: 1024, diskGb: 10 })]), { vcpu: 6, memoryMb: 5120, diskGb: 60 });
  eq(formatMb(512), "512 MB");
  eq(formatMb(1536), "1,5 GB");
  eq(formatMb(4096), "4 GB");
});
