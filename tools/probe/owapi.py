#!/usr/bin/env python3
# SPDX-License-Identifier: AGPL-3.0-only
#
# Hilfe für die Proben (docker.sh, update.sh, verbund): spricht mit einer
# Zentrale über dieselbe Schnittstelle wie der Browser. Nur Standardbibliothek.
#
#   owapi.py einrichten  <url> <token> <adresse> <ordner>
#       Einrichtung über die Einrichtungsseite: Zwei-Faktor, HTTPS mit eigener
#       Wurzel für <adresse>, Hauptmandant und Admin. Legt in <ordner> ab:
#       wurzel.pem, totp (Geheimnis), adresse.
#   owapi.py betriebsart <url> <ordner> <proxy-url|-> [vertraute Proxies…]
#       Anmelden (Passwort und Code) und die Betriebsart setzen ("-" = HTTPS
#       durch die Zentrale); Bestätigung mit dem nächsten Code.
#   owapi.py get <url> <ordner> <pfad>
#       Anmelden und einen Pfad der API lesen (JSON auf stdout).
#   owapi.py trap <url> <ordner> <absender> <ziel-host> <ziel-port>
#       Anmelden, Gerät mit SNMP v2c und Traps für die Adresse <absender>
#       anlegen, einen SNMPv2-Trap an <ziel-host>:<ziel-port> schicken (so oft,
#       bis der Trap-Dienst die neue Quelle geladen hat) und warten, bis er im
#       Trap-Protokoll des Geräts steht.
#
# Zugangsdaten der Probe: admin@example.com / probe-passwort-lang-1.
import base64
import hashlib
import hmac
import http.cookiejar
import json
import os
import socket
import ssl
import struct
import sys
import time
import urllib.error
import urllib.request

EMAIL = "admin@example.com"
PASSWORT = "probe-passwort-lang-1"


def totp(geheimnis, schritt):
    k = base64.b32decode(geheimnis.replace(" ", "").upper() + "=" * (-len(geheimnis.replace(" ", "")) % 8))
    h = hmac.new(k, struct.pack(">Q", schritt), hashlib.sha1).digest()
    o = h[-1] & 15
    return "%06d" % ((struct.unpack(">I", h[o:o + 4])[0] & 0x7FFFFFFF) % 1000000)


class Client:
    def __init__(self, base, cafile=None):
        self.base = base.rstrip("/")
        ctx = ssl.create_default_context(cafile=cafile) if cafile else ssl._create_unverified_context()
        self.jar = http.cookiejar.CookieJar()
        self.op = urllib.request.build_opener(urllib.request.HTTPSHandler(context=ctx),
                                              urllib.request.HTTPCookieProcessor(self.jar),
                                              urllib.request.ProxyHandler({}))
        self.csrf = ""

    def call(self, method, path, body=None, ok=(200, 201, 202, 204)):
        data = None if body is None else json.dumps(body).encode()
        req = urllib.request.Request(self.base + path, data=data, method=method)
        if data is not None:
            req.add_header("Content-Type", "application/json")
        req.add_header("Origin", self.base)
        if self.csrf and method != "GET":
            req.add_header("X-CSRF-Token", self.csrf)
        try:
            with self.op.open(req, timeout=60) as r:
                raw = r.read()
                status = r.status
        except urllib.error.HTTPError as e:
            raw, status = e.read(), e.code
        if status not in ok:
            raise SystemExit("%s %s: %d %s" % (method, path, status, raw[:400].decode(errors="replace")))
        return json.loads(raw) if raw.strip() else {}


def naechster_schritt(ordner):
    """Jeder Code gilt nur einmal: auf einen neuen 30-s-Schritt warten."""
    p = os.path.join(ordner, "totp-schritt")
    letzter = int(open(p).read()) if os.path.exists(p) else 0
    while int(time.time()) // 30 <= letzter:
        time.sleep(1)
    s = int(time.time()) // 30
    open(p, "w").write(str(s))
    return s


def code(ordner):
    g = open(os.path.join(ordner, "totp")).read().strip()
    return totp(g, naechster_schritt(ordner))


def einrichten(url, token, adresse, ordner):
    c = Client(url)
    c.call("POST", "/api/v1/einrichtung/start", {"token": token})
    r = c.call("POST", "/api/v1/einrichtung/zwei-faktor", {"email": EMAIL})
    open(os.path.join(ordner, "totp"), "w").write(r["geheimnis"])
    c.call("POST", "/api/v1/einrichtung/zwei-faktor/pruefen", {"code": code(ordner)})
    c.call("POST", "/api/v1/einrichtung/https", {"art": "eigene-ca", "adressen": [adresse]})
    r = c.call("POST", "/api/v1/einrichtung/fertig", {
        "mandant": "Beispiel GmbH",
        "admin": {"name": "Alex Admin", "email": EMAIL, "passwort": PASSWORT},
        "adressen": [adresse], "zeitzone": "Europe/Berlin", "netze": ["127.0.0.0/8", "172.16.0.0/12"],
        "sicherung": {"uhr": 0, "tage": 14},
    })
    # Die Wurzel gibt es danach öffentlich unter /openwacht-wurzel.crt; sie
    # muss den Fingerabdruck aus der Einrichtung haben.
    erwartet = r["https"]["ca_fingerabdruck"].replace(":", "").lower()
    for _ in range(60):
        try:
            with Client(url).op.open(url.rstrip("/") + "/openwacht-wurzel.crt", timeout=10) as w:
                pem = w.read().decode()
            der = ssl.PEM_cert_to_DER_cert(pem)
            if hashlib.sha256(der).hexdigest() == erwartet:
                break
        except Exception:
            pass
        time.sleep(1)
    else:
        raise SystemExit("Wurzel mit Fingerabdruck %s nicht abrufbar" % erwartet)
    open(os.path.join(ordner, "wurzel.pem"), "w").write(pem)
    open(os.path.join(ordner, "adresse"), "w").write(r["adresse"])
    print(r["adresse"])


def anmelden(url, ordner):
    ca = os.path.join(ordner, "wurzel.pem")
    c = Client(url, ca if os.path.exists(ca) else None)
    r = c.call("POST", "/api/v1/sitzung", {"email": EMAIL, "passwort": PASSWORT})
    c.csrf = r.get("csrf", "")
    r = c.call("POST", "/api/v1/sitzung/zweiter-faktor", {"code": code(ordner)})
    c.csrf = r.get("csrf", c.csrf)
    return c


def ber(tag, inhalt):
    n = len(inhalt)
    if n < 128:
        laenge = bytes([n])
    else:
        b = n.to_bytes((n.bit_length() + 7) // 8, "big")
        laenge = bytes([0x80 | len(b)]) + b
    return bytes([tag]) + laenge + inhalt


def ber_int(v):
    return ber(0x02, v.to_bytes(max(1, (v.bit_length() + 8) // 8), "big", signed=True))


def ber_oid(text):
    teile = [int(x) for x in text.split(".")]
    out = bytes([40 * teile[0] + teile[1]])
    for t in teile[2:]:
        stuecke = [t & 0x7F]
        t >>= 7
        while t:
            stuecke.insert(0, 0x80 | (t & 0x7F))
            t >>= 7
        out += bytes(stuecke)
    return ber(0x06, out)


def v2c_trap(community, req_id):
    binds = ber(0x30, ber(0x30, ber_oid("1.3.6.1.2.1.1.3.0") + ber(0x43, (12345).to_bytes(2, "big")))
                + ber(0x30, ber_oid("1.3.6.1.6.3.1.1.4.1.0") + ber_oid("1.3.6.1.6.3.1.1.5.3")))
    pdu = ber(0xA7, ber_int(req_id) + ber_int(0) + ber_int(0) + binds)
    return ber(0x30, ber_int(1) + ber(0x04, community.encode()) + pdu)


def trap(url, ordner, absender, ziel, port):
    c = anmelden(url, ordner)
    mandant = c.call("GET", "/api/v1/mandanten")["mandanten"][0]["id"]
    geraet = c.call("POST", "/api/v1/mandanten/%s/geraete" % mandant, {"name": "Probe-Switch", "adresse": absender})["id"]
    r = c.call("PUT", "/api/v1/geraete/%s/snmp" % geraet, {"version": "v2c", "adresse": absender, "port": 161,
               "community": "probe-community", "intervall_sekunden": 300, "aktiv": True, "traps": True})
    quelle = r["id"]
    sock = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    for i in range(60):
        sock.sendto(v2c_trap("probe-community", 1000 + i), (ziel, int(port)))
        time.sleep(2)
        liste = c.call("GET", "/api/v1/snmp/%s/traps" % quelle).get("traps") or []
        if liste:
            print("Trap angekommen nach %d Versuchen: %s" % (i + 1, json.dumps(liste[0])[:200]))
            return
    raise SystemExit("kein Trap im Protokoll der Quelle %s" % quelle)


def main(a):
    if a[0] == "einrichten":
        einrichten(*a[1:5])
    elif a[0] == "betriebsart":
        url, ordner, proxy = a[1], a[2], a[3]
        c = anmelden(url, ordner)
        r = c.call("PUT", "/api/v1/einstellungen/betriebsart", {
            "proxy_url": "" if proxy == "-" else proxy, "proxy_adresse": "",
            "vertraute_proxies": a[4:], "code": code(ordner)})
        print(json.dumps(r))
    elif a[0] == "trap":
        trap(*a[1:6])
    elif a[0] == "get":
        c = anmelden(a[1], a[2])
        print(json.dumps(c.call("GET", a[3])))
    else:
        raise SystemExit("unbekannt: " + a[0])


if __name__ == "__main__":
    main(sys.argv[1:])
