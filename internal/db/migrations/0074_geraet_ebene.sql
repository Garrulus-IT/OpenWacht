-- SPDX-License-Identifier: AGPL-3.0-only

-- 1.0.17: Ebene eines Geräts im Schichtenplan der Topologie (Internet, Kern,
-- Verteilung, Access, Endgerät). NULL heißt automatisch: Die Oberfläche
-- bestimmt die Ebene aus „hängt ab von“ und den LLDP-Nachbarn. Ein Wert
-- überschreibt die Automatik für dieses eine Gerät.

ALTER TABLE openwacht.devices
    ADD COLUMN layer text
        CHECK (layer IN ('internet', 'kern', 'verteilung', 'access', 'endgeraet'));
GRANT SELECT (layer), INSERT (layer), UPDATE (layer) ON openwacht.devices TO openwacht_app;
