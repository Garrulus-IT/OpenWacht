-- SPDX-License-Identifier: AGPL-3.0-only

-- 0088: Ein ausgefallenes Gerät meldet sich einmal (1.0.22).
--
-- Fällt ein Gerät aus (Ping kritisch, Agent oder Abfrage stumm), melden seine
-- übrigen Sensoren danach nichts Eigenes mehr: Ports, Webseiten und eigene
-- OIDs, die nicht antworten, sind Folgen des Ausfalls. Bisher kamen sie
-- wenige Minuten später in einer zweiten Mail (Fall des Betreibers,
-- 16.12.2026: erst Ping und Erreichbarkeit, neun Minuten später die
-- Citrix-Ports desselben VDA). Wie bei Geräten hinter einem ausgefallenen
-- Gerät (0031) gelten sie wie in Wartung: keine neuen Alarme und keine
-- Erinnerungen, Entwarnungen gehen raus.
--
-- Ausgenommen sind die Ping-Sensoren selbst, denn sie bestimmen den Ausfall.
-- Agent und Abfrage bleiben ebenfalls ausgenommen: Ihre Meldung „stumm“
-- bestimmt den Ausfall, und solange sie stumm sind, bewertet die Zentrale ihre
-- übrigen Gegenstände ohnehin nicht.

CREATE OR REPLACE FUNCTION openwacht.dependency_suppressed() RETURNS TABLE (check_id uuid, agent_id uuid, snmp_id uuid)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    SELECT c.id, NULL::uuid, NULL::uuid FROM openwacht.checks c JOIN openwacht.devices_blocked() b ON b.device_id = c.device_id
    UNION ALL
    SELECT NULL, g.id, NULL FROM openwacht.agents g JOIN openwacht.devices_blocked() b ON b.device_id = g.device_id
    UNION ALL
    SELECT NULL, NULL, s.id FROM openwacht.snmp_sources s JOIN openwacht.devices_blocked() b ON b.device_id = s.device_id
    UNION ALL
    SELECT c.id, NULL, NULL FROM openwacht.checks c JOIN openwacht.devices_down() d ON d.device_id = c.device_id
     WHERE c.kind <> 'ping'
$$;
