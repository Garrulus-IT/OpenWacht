# Bilder der Setup-Programme

Erzeugt vom gemeinsamen Generator der Produktfamilie (`werkzeuge/logos/bauen.py`
im Repository der Website), nicht von Hand gezeichnet oder verändert. Die SVG-
Vorlagen liegen in `docs/design/marke/setup/`. Windows kann kein SVG zeichnen,
deshalb liegen die Bilder hier als PNG für 100, 150 und 200 % Skalierung; das
Setup rechnet Zwischenstufen (125 %, 175 %) aus der nächstgrößeren herunter.

| Dateien | Einsatz | Größe (geräteunabhängig) |
| --- | --- | --- |
| `seite-agent-<p>.png` | Seitenbild des Agent-Setups (Willkommen, Fertig) | 164 × 352 |
| `seite-desktop-<p>.png` | Seitenbild des Desktop-Setups (Willkommen, Fertig) | 164 × 352 |
| `kopf-<p>.png` | Zeichen im Kopf der übrigen Seiten | 32 × 32 |
| `setup-symbol-<px>.png` | Programmsymbol beider Setups (vom Build als Icon-Ressource in die exe geschrieben) | 16 bis 256 |

Neu erzeugen und verteilen (im Ordner der Website):

    python3 werkzeuge/logos/bauen.py --repo openwacht=<pfad zu OpenWacht>
