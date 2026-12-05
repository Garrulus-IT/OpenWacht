// SPDX-License-Identifier: AGPL-3.0-only

// Prüft die Aufteilung der Wandanzeige „Lageplan“ (Befund G1 der
// Funktionsprüfung 1.0.20): node --test werkzeuge/lageplan.test.ts

import assert from "node:assert/strict";
import { test } from "node:test";
import type { AnzeigeKnoten, AnzeigeStatus } from "../src/api.ts";
import { mindestHoehe, passend, reihen, reihenfolge, verborgen, verdeckt, type RaumInhalt } from "../src/lageplan.ts";

const RANG: Record<AnzeigeStatus, number> = { crit: 0, quittiert: 1, warn: 2, unknown: 3, wartung: 4, ok: 5 };
const g = (name: string, status: AnzeigeStatus): AnzeigeKnoten => ({ name, art: "geraet", status });
const raum = (name: string, geraete: AnzeigeKnoten[]): RaumInhalt => ({
  name,
  geraete,
  probleme: geraete.filter((x) => RANG[x.status] < 4).sort((a, b) => RANG[a.status] - RANG[b.status]),
});

// Wie im Befund: ein Raum mit sieben Geräten, fünf mit Problem, daneben vier
// Räume mit einem Gerät.
const befund = [
  raum("Serverraum", [g("srv-db-01", "crit"), g("srv-app-01", "ok"), g("sw-core-01", "warn"), g("srv-backup", "quittiert"), g("usv-01", "ok"), g("nas-01", "unknown"), g("srv-mail", "crit")]),
  raum("Feuerwehr", [g("fw-sw-01", "ok")]),
  raum("Werk Nord", [g("wn-fw-01", "ok")]),
  raum("Lager", [g("lg-ap-01", "ok")]),
  raum("Verwaltung", [g("vw-drucker", "ok")]),
];
const dreissig = [
  raum(
    "Rechenzentrum",
    Array.from({ length: 30 }, (_, i) => g(`rz-${i}`, i % 5 === 1 ? "crit" : i % 7 === 3 ? "warn" : "ok")),
  ),
  raum("Feuerwehr", [g("fw", "ok")]),
  raum("Werk Nord", [g("wn-1", "warn"), g("wn-2", "ok")]),
  raum("Kläranlage Süd", [g("ka", "ok")]),
];
const neun = [
  raum("Serverraum", Array.from({ length: 12 }, (_, i) => g(`srv-${i}`, i < 5 ? "crit" : "ok"))),
  ...["Feuerwehr", "Feuerwehr Hauptwache Nord", "Bauhof", "Rathaus", "Schule am Park", "Kita", "Kläranlage", "Bücherei"].map((n, i) => raum(n, [g(n + "-1", i === 5 ? "unknown" : "ok")])),
];

// Fläche des Lageplans: Bildschirm ohne Kopfzeile und Rand, em der Wand.
const wand1080 = { breite: 1856, hoehe: 926, em: 16 };
const wand720 = { breite: 1216, hoehe: 566, em: 16 };

test("Befund G1: bei 1920 × 1080 und 1280 × 720 bleibt kein Problem verdeckt", () => {
  for (const f of [wand1080, wand720]) {
    const rs = reihen(befund, f);
    assert.ok(verborgen(rs, f) < 1000, `verdeckte Probleme bei ${f.breite} px`);
    assert.equal(rs.flat().length, befund.length);
  }
});

test("Die Reihenfolge der Räume bleibt fest", () => {
  for (const liste of [befund, dreissig, neun]) {
    for (const f of [wand1080, wand720]) {
      assert.deepEqual(
        reihen(liste, f).flat().map((o) => o.name),
        liste.map((o) => o.name),
      );
    }
  }
});

test("Jede Reihe passt mit ihrer Mindesthöhe, keine fällt unten heraus", () => {
  for (const liste of [befund, dreissig, neun]) {
    for (const f of [wand1080, wand720]) {
      const rs = reihen(liste, f);
      const mindestens = rs.reduce((s, r) => s + mindestHoehe(r) * f.em, 0) + (rs.length - 1) * f.em;
      assert.ok(mindestens <= f.hoehe, `${liste[0]?.name}: ${rs.length} Reihen bei ${f.breite} px`);
    }
  }
});

test("30 Geräte in einem Raum: bei 1920 × 1080 alle Probleme sichtbar", () => {
  assert.ok(verborgen(reihen(dreissig, wand1080), wand1080) < 1000);
});

test("Im Raum stehen die Probleme zuerst, schlimmste vorn", () => {
  const folge = reihenfolge(befund[0]!);
  assert.deepEqual(
    folge.map((x) => x.status),
    ["crit", "crit", "quittiert", "warn", "unknown", "ok", "ok"],
  );
});

test("„+ n weitere“ nennt Zahl, Probleme und schlimmsten verdeckten Zustand", () => {
  const folge = reihenfolge(befund[0]!);
  assert.equal(verdeckt(folge, folge.length), null);
  assert.deepEqual(verdeckt(folge, 2), { zahl: 5, probleme: 3, status: "quittiert" });
  assert.deepEqual(verdeckt(folge, 5), { zahl: 2, probleme: 0, status: "ok" });
  assert.deepEqual(verdeckt(folge, 0), { zahl: 7, probleme: 5, status: "crit" });
});

test("passend zählt bis zum ersten Feld, das unten herausragt", () => {
  assert.equal(passend([100, 200, 300], 250), 2);
  assert.equal(passend([100, 200, 250.4], 250), 3);
  assert.equal(passend([], 250), 0);
  assert.equal(passend([300, 100], 250), 0);
});
