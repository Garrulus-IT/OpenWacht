// SPDX-License-Identifier: AGPL-3.0-only

// Prüft die Erkennung von Switchen: node --test werkzeuge/switch.test.ts

import assert from "node:assert/strict";
import { test } from "node:test";
import { istManagement, istSwitch } from "../src/switch.ts";

const ports = (n: number) => Array.from({ length: n }, (_, i) => ({ index: i + 1, typ: 6, name: `Port ${i + 1}` })) as never[];

test("Windows-Server mit 14 Ethernet-Schnittstellen ist kein Switch", () => {
  const system = {
    beschreibung: "Hardware: Intel64 Family 6 Model 85 Stepping 7 AT/AT COMPATIBLE - Software: Windows Version 6.3 (Build 17763 Multiprocessor Free)",
    objekt_id: "1.3.6.1.4.1.311.1.1.3.1.2",
  };
  assert.equal(istSwitch(system, ports(14)), false);
  assert.equal(istSwitch({ ...system, objekt_id: "" }, ports(14)), false);
});

test("Linux-Rechner mit Net-SNMP ist kein Switch", () => {
  assert.equal(istSwitch({ beschreibung: "Linux srv01 6.1.0-18-amd64 #1 SMP x86_64", objekt_id: ".1.3.6.1.4.1.8072.3.2.10" }, ports(12)), false);
});

test("Switche bleiben Switche", () => {
  assert.equal(istSwitch({ beschreibung: "LANCOM GS-3152XSP", objekt_id: "1.3.6.1.4.1.2356.14.1.10" }, ports(52)), true);
  assert.equal(istSwitch({ beschreibung: "HP J9772A 2530-48G-PoEP Switch, revision YA.16.06", objekt_id: "1.3.6.1.4.1.11.2.3.7.11.139" }, ports(52)), true);
  // Switch mit Linux darunter und Net-SNMP, aber eigener Beschreibung
  assert.equal(istSwitch({ beschreibung: "Cumulus Linux 5.9 (Linux Kernel 6.1)", objekt_id: "1.3.6.1.4.1.8072.3.2.10" }, ports(48)), true);
  assert.equal(istSwitch(undefined, ports(8)), true);
});

test("Unter acht Ports kein Bild", () => {
  assert.equal(istSwitch({ beschreibung: "Router", objekt_id: "1.3.6.1.4.1.9.1.1" }, ports(5)), false);
});

test("Management-Controller erkennen (iDRAC an der sysObjectID, andere an der Beschreibung)", () => {
  assert.equal(istManagement({ beschreibung: "", objekt_id: ".1.3.6.1.4.1.674.10892.5" }), true);
  assert.equal(istManagement({ beschreibung: "Integrated Lights-Out 5 2.72", objekt_id: "1.3.6.1.4.1.232.9.4.11" }), true);
  assert.equal(istManagement({ beschreibung: "Lenovo XClarity Controller", objekt_id: "1.3.6.1.4.1.19046.11.1" }), true);
  assert.equal(istManagement({ beschreibung: "Linux sw-01 5.10", objekt_id: "1.3.6.1.4.1.8072.3.2.10" }), false);
  assert.equal(istManagement({ beschreibung: "LANCOM GS-3652XP", objekt_id: "1.3.6.1.4.1.2356.800.3.1" }), false);
  assert.equal(istManagement({ beschreibung: "Dell PowerEdge Server", objekt_id: "1.3.6.1.4.1.674.10892.50" }), false);
  assert.equal(istSwitch({ beschreibung: "", objekt_id: "1.3.6.1.4.1.674.10892.5" }, ports(10)), false);
});
