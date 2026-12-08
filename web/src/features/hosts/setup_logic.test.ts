import { test, eq, ok } from "../../gen/testing";
import {
  FIELD_HELP, PRIVILEGES, WEB_STEPS, buildRepairCommand, buildSetupCommand, connectFailureHint, copyFeedback,
} from "./setup_logic";

test("rechtenlijst bevat minstens de rechten uit de story", () => {
  for (const p of ["VM.Allocate", "VM.Audit", "VM.Console", "VM.PowerMgmt", "VM.Config.CPU", "VM.Config.Memory",
    "VM.Config.Disk", "VM.Config.Network", "VM.Config.Options", "Datastore.Allocate", "Datastore.AllocateSpace",
    "Datastore.AllocateTemplate", "Datastore.Audit", "Sys.Audit", "SDN.Use"]) {
    ok(PRIVILEGES.includes(p), p);
  }
});

test("setupcommando bevat alle pveum-stappen in volgorde", () => {
  const c = buildSetupCommand();
  const parts = [
    "pveum user add fosyx@pve",
    'pveum role add FosyxCore --privs "' + PRIVILEGES.join(",") + '"',
    "pveum acl modify / --roles FosyxCore --users fosyx@pve --propagate 1",
    "pveum user token add fosyx@pve core --privsep 0",
    "Token-ID: fosyx@pve!core",
  ];
  let at = -1;
  for (const p of parts) {
    const i = c.indexOf(p);
    ok(i > at, p);
    at = i;
  }
  ok(!c.endsWith("\n"));
});

test("setupcommando gebruikt meegegeven rechten", () => {
  ok(buildSetupCommand(["A.B", "C.D"]).includes('--privs "A.B,C.D"'));
});

test("herstelcommando is leeg zonder ontbrekende rechten", () => {
  eq(buildRepairCommand([]), "");
});

test("herstelcommando bevat de volledige lijst", () => {
  eq(buildRepairCommand(["SDN.Use"]), 'pveum role modify FosyxCore --privs "' + PRIVILEGES.join(",") + '"');
});

test("herstelcommando voegt onbekende ontbrekende rechten achteraan toe zonder dubbelen", () => {
  eq(buildRepairCommand(["X.Y", "A.B"], ["A.B"]), 'pveum role modify FosyxCore --privs "A.B,X.Y"');
});

test("foutmelding bij ongeldig token verwijst naar de instructie", () => {
  const m = connectFailureHint("token_ongeldig", 422);
  ok(m.includes("ongeldig of heeft onvoldoende rechten"));
  ok(m.includes("Hoe maak ik een API-token aan?"));
});

test("foutmelding bij onbereikbare host", () => {
  const m = connectFailureHint("host_onbereikbaar", 502);
  ok(m.includes("niet bereikbaar"));
  ok(m.includes("Hoe maak ik een API-token aan?"));
});

test("overige fout en max een host", () => {
  ok(connectFailureHint(undefined, 500).startsWith("De verbinding met Proxmox is mislukt."));
  ok(!connectFailureHint("max_een_host", 409).includes("instructie"));
});

test("kopieermelding", () => {
  eq(copyFeedback(true), "Gekopieerd");
  eq(copyFeedback(false), "Kopieer handmatig");
});

test("webstappen en veldhulp", () => {
  ok(WEB_STEPS.length >= 5 && WEB_STEPS.length <= 8);
  ok(WEB_STEPS[3]!.includes("Privilege Separation"));
  ok(FIELD_HELP[0]!.includes("gebruiker@realm!naam"));
  ok(FIELD_HELP[1]!.includes("UUID"));
});
