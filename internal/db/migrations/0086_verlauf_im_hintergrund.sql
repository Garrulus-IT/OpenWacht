-- SPDX-License-Identifier: AGPL-3.0-only

-- 0086: Verlauf gelöschter Sensoren im Hintergrund löschen (1.0.22).
--
-- Bis 1.0.21 fiel beim Löschen eines Geräts (oder Sensors, Agents, einer
-- Abfrage) der ganze Verlauf per ON DELETE CASCADE in derselben Anfrage, Zeile
-- für Zeile: Ein Switch mit 12 Sensoren und einem Jahr Verlauf brauchte länger,
-- als die Zentrale auf die Antwort wartet; die Oberfläche meldete „Zentrale
-- nicht erreichbar“, und über 60 s rollte die Datenbank alles zurück.
--
-- Jetzt: Gerät, Sensoren, Agent und Abfrage verschwinden sofort. Die
-- Verlaufstabellen hängen nicht mehr per Fremdschlüssel daran; ein Trigger
-- merkt sich jede gelöschte ID in history_purge, und die Zentrale löscht den
-- Verlauf dazu in Portionen (history_purge_step). Ein Eintrag bleibt einige
-- Stunden stehen, damit auch Zeilen fallen, die die Verdichtung noch aus
-- Rohdaten nachgeschoben hat.
--
-- Den Verlauf sieht ohnehin niemand mehr: Abfragen der Oberfläche gehen immer
-- über einen vorhandenen Sensor; die Zeilenrechte (tenant_id) bleiben.
--
-- Dazu Indizes für ON DELETE SET NULL im Alarmprotokoll (bisher nur für offene
-- Alarme, also ein Durchlauf über alle Alarme je gelöschtem Sensor).

DO $$
DECLARE
    r record;
BEGIN
    FOR r IN
        SELECT c.conname, c.conrelid::regclass AS tbl
          FROM pg_constraint c
         WHERE c.contype = 'f' AND c.conparentid = 0
           AND c.conrelid IN ('openwacht.metrics_host_raw'::regclass, 'openwacht.metrics_host_5m'::regclass,
                              'openwacht.metrics_host_1h'::regclass, 'openwacht.metrics_check_raw'::regclass,
                              'openwacht.metrics_check_5m'::regclass, 'openwacht.metrics_check_1h'::regclass,
                              'openwacht.check_transitions'::regclass, 'openwacht.metrics_snmp_raw'::regclass,
                              'openwacht.metrics_snmp_5m'::regclass, 'openwacht.metrics_snmp_1h'::regclass)
           AND c.confrelid IN ('openwacht.agents'::regclass, 'openwacht.checks'::regclass, 'openwacht.snmp_sources'::regclass)
    LOOP
        EXECUTE format('ALTER TABLE %s DROP CONSTRAINT %I', r.tbl, r.conname);
    END LOOP;
END $$;

-- Für die Portionen reichen die vorhandenen Indizes (ID vorn in Index bzw.
-- Primärschlüssel jeder Verlaufstabelle).

CREATE INDEX alarms_check_id ON openwacht.alarms (check_id) WHERE check_id IS NOT NULL;
CREATE INDEX alarms_agent_id ON openwacht.alarms (agent_id) WHERE agent_id IS NOT NULL;
CREATE INDEX alarms_snmp_id ON openwacht.alarms (snmp_id) WHERE snmp_id IS NOT NULL;

CREATE TABLE openwacht.history_purge (
    kind       text NOT NULL CHECK (kind IN ('agent', 'check', 'snmp')),
    id         uuid NOT NULL,
    queued_at  timestamptz NOT NULL DEFAULT now(),
    -- zuletzt ohne Fund geprüft (NULL = noch Verlauf da oder nie geprüft)
    checked_at timestamptz,
    PRIMARY KEY (kind, id)
);
CREATE INDEX history_purge_checked ON openwacht.history_purge (checked_at NULLS FIRST, queued_at);
-- Nur die Zentrale über die Funktionen unten; die Anwendung sieht nichts.
REVOKE ALL ON openwacht.history_purge FROM openwacht_app;

CREATE FUNCTION openwacht.history_purge_queue() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
BEGIN
    INSERT INTO openwacht.history_purge (kind, id)
    SELECT TG_ARGV[0], o.id FROM old_rows o
    ON CONFLICT (kind, id) DO UPDATE SET queued_at = now(), checked_at = NULL;
    RETURN NULL;
END
$$;
REVOKE ALL ON FUNCTION openwacht.history_purge_queue() FROM PUBLIC;
CREATE TRIGGER agents_history_purge AFTER DELETE ON openwacht.agents
    REFERENCING OLD TABLE AS old_rows FOR EACH STATEMENT EXECUTE FUNCTION openwacht.history_purge_queue('agent');
CREATE TRIGGER checks_history_purge AFTER DELETE ON openwacht.checks
    REFERENCING OLD TABLE AS old_rows FOR EACH STATEMENT EXECUTE FUNCTION openwacht.history_purge_queue('check');
CREATE TRIGGER snmp_sources_history_purge AFTER DELETE ON openwacht.snmp_sources
    REFERENCING OLD TABLE AS old_rows FOR EACH STATEMENT EXECUTE FUNCTION openwacht.history_purge_queue('snmp');

-- Ein Schritt: höchstens 50 Einträge, die noch Verlauf haben oder länger als
-- p_recheck nicht geprüft wurden; je Eintrag und Tabelle höchstens p_limit
-- Zeilen. Ein Eintrag ohne Fund bekommt checked_at und kommt erst nach
-- p_recheck wieder dran; ist er älter als p_grace, fällt er heraus. Liefert
-- gelöschte Zeilen und bearbeitete Einträge; 0 Einträge heißt: für jetzt fertig.
CREATE FUNCTION openwacht.history_purge_step(p_limit integer, p_grace interval, p_recheck interval)
    RETURNS TABLE (deleted bigint, processed integer)
    LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
DECLARE
    q       record;
    t       text;
    n       bigint;
    found   bigint;
    tables  text[];
    col     text;
BEGIN
    deleted := 0;
    processed := 0;
    FOR q IN SELECT h.kind, h.id, h.queued_at FROM openwacht.history_purge h
              WHERE h.checked_at IS NULL OR h.checked_at < now() - p_recheck
              ORDER BY h.checked_at NULLS FIRST, h.queued_at LIMIT 50 LOOP
        CASE q.kind
            WHEN 'check' THEN
                tables := ARRAY['metrics_check_raw', 'metrics_check_5m', 'metrics_check_1h', 'check_transitions'];
                col := 'check_id';
            WHEN 'snmp' THEN
                tables := ARRAY['metrics_snmp_raw', 'metrics_snmp_5m', 'metrics_snmp_1h'];
                col := 'snmp_id';
            ELSE
                tables := ARRAY['metrics_host_raw', 'metrics_host_5m', 'metrics_host_1h'];
                col := 'agent_id';
        END CASE;
        found := 0;
        FOREACH t IN ARRAY tables LOOP
            EXECUTE format('DELETE FROM openwacht.%I x WHERE (x.tableoid, x.ctid) IN
                              (SELECT y.tableoid, y.ctid FROM openwacht.%I y WHERE y.%I = $1 LIMIT $2)', t, t, col)
                USING q.id, p_limit;
            GET DIAGNOSTICS n = ROW_COUNT;
            found := found + n;
        END LOOP;
        deleted := deleted + found;
        processed := processed + 1;
        IF found = 0 THEN
            IF q.queued_at < now() - p_grace THEN
                DELETE FROM openwacht.history_purge h WHERE h.kind = q.kind AND h.id = q.id AND h.queued_at = q.queued_at;
            ELSE
                UPDATE openwacht.history_purge h SET checked_at = clock_timestamp() WHERE h.kind = q.kind AND h.id = q.id;
            END IF;
        END IF;
    END LOOP;
    RETURN NEXT;
END
$$;
REVOKE ALL ON FUNCTION openwacht.history_purge_step(integer, interval, interval) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.history_purge_step(integer, interval, interval) TO openwacht_app;

-- Zahl der wartenden Einträge (Selbstüberwachung, Tests).
CREATE FUNCTION openwacht.history_purge_pending() RETURNS bigint
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    SELECT count(*) FROM openwacht.history_purge
$$;
REVOKE ALL ON FUNCTION openwacht.history_purge_pending() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.history_purge_pending() TO openwacht_app;
