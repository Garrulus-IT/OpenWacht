#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-only
#
# Verbundprobe: OpenWacht und OpenPforte je in eigenem Ordner mit eigener
# compose.yaml auf einem Docker-Host, ohne gemeinsames Netz oder Volume.
# Einrichtung und Verbindungen nur über die Schnittstellen (wie im Browser).
#
#   A  Beide Programme starten und einrichten (eigene Wurzel je Programm).
#   B  OpenPforte: Eingang für OpenWacht. OpenWacht: Wurzel von OpenPforte
#      unter „Eigene Wurzeln“, Adresse als Alarmziel, Webhook-Kanal; das
#      Geheimnis von OpenWacht kommt an den Eingang. „Test senden“.
#   C  Kritischer Alarm in OpenWacht (TCP-Sensor auf einen geschlossenen Port)
#      öffnet ein Ticket in OpenPforte (Herkunft OpenWacht); die Entwarnung
#      löst es (Sensor auf einen offenen Port, Name bleibt: OpenPforte ordnet
#      nach Gerät und Sensorname zu).
#   D  Ausfall der Gegenseite: OpenPforte angehalten, neuer Alarm. OpenWacht
#      bleibt gesund und stellt nach dem Start von OpenPforte nach.
#   E  Erscheinungsbild: in OpenPforte gestalten, als erscheinungsbild.json in
#      OpenWacht einspielen (Vorgabe der Installation, mit Code).
#
# Vorbereitung: in beiden Repositories nebeneinander
#   go run ./tools/build -ziele linux/amd64
# Aufruf im Repository von OpenWacht:
#   python3 tools/probe/verbund/verbund.py <Adresse des Docker-Hosts>
# Die Adresse muss aus den Containern erreichbar sein (nicht 127.0.0.1), etwa
# die erste von `hostname -I`. Umgebung: VERBUND_REPOS (Ordner mit den
# Repositories, Vorgabe ..), VERBUND_ORDNER (Vorgabe /tmp/verbund),
# PROBE_PG_ABBILD (anderes PostgreSQL-Abbild).
import json
import os
import subprocess
import sys
import time

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), ".."))
import owapi  # noqa: E402

HOST = sys.argv[1] if len(sys.argv) > 1 else ""
if not HOST or HOST.startswith("127."):
    raise SystemExit("Adresse des Docker-Hosts angeben, die aus den Containern erreichbar ist (nicht 127.0.0.1)")
D = os.environ.get("VERBUND_ORDNER", "/tmp/verbund")
R = os.environ.get("VERBUND_REPOS", "..")
PROGS = {
    "ow": {"name": "openwacht-zentrale", "dienst": "zentrale", "repo": R + "/openwacht", "port": 9743, "env": "OPENWACHT"},
    "op": {"name": "openpforte", "dienst": "openpforte", "repo": R + "/openpforte", "port": 9443, "env": "OPENPFORTE"},
}
# Ein geschlossener Port auf dem Docker-Host: Der Sensor darauf wird kritisch.
ZU = 9
PW_OP = "verbund-passwort-lang-1"


def schritt(t):
    print("\n=== " + t, flush=True)


def dc(k, *args, check=True):
    p = PROGS[k]
    env = dict(os.environ)
    env[p["env"] + "_PORT"] = str(p["port"])
    env[p["env"] + "_PROXY_PORT"] = "127.0.0.1:%d" % (p["port"] + 2)
    env[p["env"] + "_NAMEN"] = HOST
    if k == "ow":
        env["OPENWACHT_AGENT_PORT"] = str(p["port"] + 1)
        env["OPENWACHT_TRAP_PORT"] = str(p["port"] + 3)
    return subprocess.run(["docker", "compose", *args], cwd=f"{D}/{k}", env=env, check=check, capture_output=True, text=True)


def warten(pruefung, was, sekunden=180):
    for _ in range(sekunden):
        try:
            if pruefung():
                return
        except (Exception, SystemExit):
            pass
        time.sleep(1)
    raise SystemExit("Zeit abgelaufen: " + was)


class Pforte(owapi.Client):
    """OpenPforte: dieselbe Art Schnittstelle, eigene Einrichtung und Anmeldung."""

    def __init__(self, base):
        super().__init__(base)
        self.ordner = f"{D}/op"

    def einrichten(self):
        logs = dc("op", "logs", "openpforte").stdout
        token = [z.split("#", 1)[1].strip() for z in logs.splitlines() if "/einrichtung#" in z][-1]
        self.call("POST", "/api/v1/einrichtung/start", {"token": token})
        self.call("POST", "/api/v1/einrichtung/https", {"art": "eigene-ca", "adressen": [HOST]})
        f = self.call("POST", "/api/v1/einrichtung/fertig", {"mandant": "Beispiel GmbH", "sprache": "de", "adressen": [HOST],
                      "admin": {"name": "Alex Admin", "email": "admin@example.com", "passwort": PW_OP}})
        ca = f"{self.ordner}/wurzel.pem"
        open(ca, "w").write(f["https"]["wurzel_pem"])
        owapi.Client.__init__(self, self.base, ca)
        warten(lambda: self.call("GET", "/api/v1/gesund", ok=(200,)).get("zustand") == "ok", "OpenPforte gesund")
        return ca

    def anmelden(self):
        self.call("POST", "/api/v1/sitzung", {"email": "admin@example.com", "passwort": PW_OP})
        self.csrf = self.call("GET", "/api/v1/ich").get("csrf", "")
        b = self.call("POST", "/api/v1/zwei-faktor/einrichten", {})
        open(f"{self.ordner}/totp", "w").write(b["geheimnis"])
        self.call("POST", "/api/v1/zwei-faktor/bestaetigen", {"code": owapi.code(self.ordner)})
        self.ich = self.call("GET", "/api/v1/ich")
        self.csrf = self.ich.get("csrf", self.csrf)

    def code(self):
        return owapi.code(self.ordner)

    def mandant(self):
        for m in self.ich.get("mandanten", []):
            if m.get("uebergeordnet_id") in (None, ""):
                return m["id"]
        return self.ich["mandanten"][0]["id"]

    def tickets(self, ansicht):
        r = self.call("GET", "/api/v1/tickets?ansicht=" + ansicht)
        return [t for t in r.get("tickets", []) if t.get("herkunft", "").lower() == "openwacht"]


def main():
    pg = os.environ.get("PROBE_PG_ABBILD", "")
    schritt("A: Zwei Programme, je eigener Ordner mit eigener compose.yaml")
    for k, p in PROGS.items():
        os.makedirs(f"{D}/{k}", exist_ok=True)
        dc(k, "down", "-v", check=False)
        for f in os.listdir(f"{D}/{k}"):
            os.remove(f"{D}/{k}/{f}")
        subprocess.run(["cp", f"{p['repo']}/deploy/docker/compose.yaml", f"{D}/{k}/"], check=True)
        if pg:
            open(f"{D}/{k}/compose.override.yaml", "w").write(f"services:\n  db:\n    image: {pg}\n")
        tar = subprocess.run(f"ls {p['repo']}/dist/linux/{p['name']}_*_amd64.oci.tar {p['repo']}/dist/{p['name']}_*_amd64.oci.tar 2>/dev/null",
                             shell=True, capture_output=True, text=True).stdout.split()[0]
        subprocess.run(["docker", "load", "-i", tar], check=True, capture_output=True)
        dc(k, "up", "-d", "--pull", "never")
    for k, p in PROGS.items():
        warten(lambda: "/einrichtung#" in dc(k, "logs", p["dienst"]).stdout, k + ": Einmal-Link")
    ow_url = "https://%s:%d" % (HOST, PROGS["ow"]["port"])
    token = [z.split("#", 1)[1].strip() for z in dc("ow", "logs", "zentrale").stdout.splitlines() if "/einrichtung#" in z][-1]
    adresse = subprocess.run([sys.executable, owapi.__file__, "einrichten", ow_url, token, HOST, f"{D}/ow"],
                             check=True, capture_output=True, text=True).stdout.strip()
    assert adresse == ow_url, adresse
    ow = owapi.anmelden(ow_url, f"{D}/ow")
    print("OpenWacht eingerichtet unter", ow_url)
    op = Pforte("https://%s:%d" % (HOST, PROGS["op"]["port"]))
    ca_op = op.einrichten()
    op.anmelden()
    print("OpenPforte eingerichtet unter", op.base)
    netze = {}
    for k in PROGS:
        for c in dc(k, "ps", "-q").stdout.split():
            netze.setdefault(k, set()).update(subprocess.run(
                ["docker", "inspect", "-f", "{{range $k, $v := .NetworkSettings.Networks}}{{$k}} {{end}}", c],
                capture_output=True, text=True, check=True).stdout.split())
        print(f"{k}: Netze {sorted(netze[k])}")
    assert not netze["ow"] & netze["op"], "gemeinsames Netz"

    schritt("B: Eingang in OpenPforte, Wurzel, Alarmziel und Webhook in OpenWacht")
    pm = op.mandant()
    teams = op.call("GET", f"/api/v1/mandanten/{pm}/teams")
    teams = teams.get("teams", teams) if isinstance(teams, dict) else teams
    team = next((x for x in teams if x.get("name") == "Eingang"), None) or op.call("POST", f"/api/v1/mandanten/{pm}/teams", {"name": "Eingang"})
    hook = op.call("POST", f"/api/v1/mandanten/{pm}/eingaenge", {"name": "OpenWacht", "team_id": team["id"],
                   "absender": "it@example.com", "warnungen": False, "entwarnung_loest": True, "aktiv": True, "code": op.code()})
    print("Eingang:", hook["adresse"])
    ow.call("PUT", "/api/v1/einstellungen/wurzeln", {"pem": open(ca_op).read(), "code": owapi.code(f"{D}/ow")})
    ow.call("PUT", "/api/v1/einstellungen", {"alarmziele": [op.base], "netze": ["127.0.0.0/8", "172.16.0.0/12", HOST + "/32"],
            "code": owapi.code(f"{D}/ow")})
    om = ow.call("GET", "/api/v1/mandanten")["mandanten"][0]["id"]
    kanal = ow.call("POST", f"/api/v1/mandanten/{om}/alarm-kanaele", {"art": "webhook", "name": "OpenPforte", "url": hook["adresse"], "aktiv": True})
    op.call("PUT", f"/api/v1/eingaenge/{hook['id']}", {"name": "OpenWacht", "team_id": team["id"], "absender": "it@example.com",
            "geheimnis": kanal["geheimnis"], "warnungen": False, "entwarnung_loest": True, "aktiv": True, "code": op.code()})
    ow.call("POST", f"/api/v1/alarm-kanaele/{kanal['id']}/test", {})
    print("Test senden: angenommen (Wurzel von OpenPforte gilt in OpenWacht ohne Neustart)")

    schritt("C: Kritischer Alarm öffnet ein Ticket, die Entwarnung löst es")
    geraet = ow.call("POST", f"/api/v1/mandanten/{om}/geraete", {"name": "srv-verbund", "adresse": HOST})["id"]
    sensor = ow.call("POST", f"/api/v1/geraete/{geraet}/checks", {"name": "Dienst", "typ": "tcp",
                     "ziel": {"host": HOST, "port": ZU}, "intervall_sekunden": 30, "aktiv": True, "fehlversuche": 1})["id"]
    warten(lambda: op.tickets("offen"), "Ticket aus OpenWacht", 240)
    t = op.tickets("offen")[0]
    print("Ticket #%s: %s (Priorität %s, Herkunft %s)" % (t["nummer"], t["betreff"], t["prioritaet"], t["herkunft"]))
    ow.call("PUT", f"/api/v1/checks/{sensor}", {"name": "Dienst", "typ": "tcp",
            "ziel": {"host": HOST, "port": PROGS["op"]["port"]}, "intervall_sekunden": 30, "aktiv": True})
    warten(lambda: any(x["id"] == t["id"] for x in op.tickets("geloest")), "Entwarnung löst das Ticket", 240)
    print("Entwarnung: Ticket #%s gelöst" % t["nummer"])

    schritt("D: Ausfall der Gegenseite")
    dc("op", "stop", "openpforte")
    ow.call("PUT", f"/api/v1/checks/{sensor}", {"name": "Dienst", "typ": "tcp",
            "ziel": {"host": HOST, "port": ZU}, "intervall_sekunden": 30, "aktiv": True})
    time.sleep(90)
    g = ow.call("GET", "/api/v1/gesund")
    assert g.get("status") == "ok" and g.get("datenbank") == "ok", g
    print("OpenPforte angehalten, OpenWacht bleibt gesund; der Alarm wartet auf Zustellung")
    dc("op", "start", "openpforte")
    warten(lambda: op.call("GET", "/api/v1/gesund", ok=(200,)).get("zustand") == "ok", "OpenPforte wieder da")
    warten(lambda: op.tickets("offen"), "nachgestellter Alarm als Ticket", 300)
    print("Nach dem Start von OpenPforte: Ticket #%s aus dem nachgestellten Alarm" % op.tickets("offen")[0]["nummer"])

    schritt("E: Erscheinungsbild aus OpenPforte in OpenWacht einspielen")
    op.call("PUT", "/api/v1/erscheinungsbild/installation", {"schema": 1, "name": "Beispiel IT-Dienste", "markenfarbe": "#0b6e4f",
            "code": op.code()})
    datei = op.call("GET", "/api/v1/erscheinungsbild/installation/export")
    open(f"{D}/erscheinungsbild.json", "w").write(json.dumps(datei))
    ow.call("POST", "/api/v1/erscheinungsbild/installation/import", {"datei": datei, "code": owapi.code(f"{D}/ow")})
    m = ow.call("GET", "/api/v1/marke")
    assert m.get("name") == "Beispiel IT-Dienste", m
    with ow.op.open(ow.base + "/api/v1/marke.css", timeout=30) as r:
        css = r.read().decode()
    assert "#0b6e4f" in css.lower(), css[:300]
    print("Name und Farbe aus OpenPforte gelten jetzt in OpenWacht (auch auf der Anmeldeseite)")
    print("\nVerbundprobe bestanden.")


main()
