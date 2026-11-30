-- SPDX-License-Identifier: AGPL-3.0-only

-- 1.0.17: Ansicht je Wandanzeige. Neben dem Sonnendiagramm gibt es Lageplan,
-- Plakat und Fokus; ein Admin wählt je Anzeige. Bestehende Anzeigen behalten
-- das Sonnendiagramm.
--
-- Meldungen: Die Anzeige läuft ohne Benutzerkonto über einen geheimen Link
-- und bekommt deshalb ab Werk nur Namen, Zustand und den Beginn des Zustands.
-- Erst wenn ein Admin „Meldungen zeigen“ einschaltet, liefert die Zentrale
-- dieser einen Anzeige auch Sensor und Meldung des auffälligen Geräts.

ALTER TABLE openwacht.displays
    ADD COLUMN view text NOT NULL DEFAULT 'sonne'
        CHECK (view IN ('sonne', 'lageplan', 'plakat', 'fokus')),
    ADD COLUMN show_messages boolean NOT NULL DEFAULT false;
GRANT SELECT (view, show_messages), INSERT (view, show_messages), UPDATE (view, show_messages)
    ON openwacht.displays TO openwacht_app;

-- Für die Anzeige selbst (ohne Benutzersitzung): nur die eigene Einstellung,
-- nie die einer anderen Anzeige (die Kennung kommt aus dem Transaktionskontext).
CREATE FUNCTION openwacht.display_view(OUT view text, OUT show_messages boolean)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    SELECT d.view, d.show_messages FROM openwacht.displays d
     WHERE d.id = openwacht.current_display_id() AND openwacht.current_user_id() IS NULL
$$;
REVOKE ALL ON FUNCTION openwacht.display_view() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.display_view() TO openwacht_app;
