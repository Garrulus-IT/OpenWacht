-- SPDX-License-Identifier: AGPL-3.0-only

-- 0083: Auswahl je Alarmkanal (1.0.22).
--
-- Ein Kanal meldet bisher alles seines Mandanten (und der Untermandanten,
-- wenn eingeschaltet). Neu lässt sich je Kanal einschränken (Wunsch des
-- Betreibers, 16.12.2026: SMS nur bei wichtigen Geräten):
--
--   * min_status: 'warn' meldet wie bisher Warnungen und Fehler, 'crit' nur
--     kritische Probleme (und deren Entwarnung). Warnungen und „unbekannt“
--     gehen an diesen Kanal nicht.
--   * scope_limited: Ist es an, meldet der Kanal nur Geräte aus der Auswahl
--     (alert_channel_scope): einzelne Geräte und Gruppen, eine Gruppe samt
--     ihrer Untergruppen. Ist die Auswahl leer (z. B. weil das einzige Gerät
--     gelöscht wurde), meldet der Kanal keine Geräte mehr, statt plötzlich
--     alle: Lieber eine fehlende Einschränkung bemerken als 2400 SMS.
--
-- Hinweise der Zentrale über sich selbst (z. B. „SMS-Gateway nicht
-- erreichbar“) hängen an keinem Gerät und sind davon nicht betroffen.
--
-- Die Auswahl gehört zum Mandanten des Kanals (RLS wie die Empfänger). Gruppen
-- und Geräte stammen aus dem Mandanten des Kanals oder, bei einem Kanal „mit
-- Untermandanten“, aus einem Untermandanten (Trigger). Wird ein Gerät in einen
-- anderen Mandanten verschoben, fällt es aus jeder Auswahl.

ALTER TABLE openwacht.alert_channels
    ADD COLUMN min_status text NOT NULL DEFAULT 'warn' CHECK (min_status IN ('warn', 'crit')),
    ADD COLUMN scope_limited boolean NOT NULL DEFAULT false;
GRANT SELECT (min_status, scope_limited), UPDATE (min_status, scope_limited) ON openwacht.alert_channels TO openwacht_app;

CREATE TABLE openwacht.alert_channel_scope (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    channel_id  uuid NOT NULL,
    tenant_id   uuid NOT NULL, -- Mandant des Kanals (RLS)
    item_tenant uuid NOT NULL, -- Mandant der Gruppe bzw. des Geräts
    group_id    uuid,
    device_id   uuid REFERENCES openwacht.devices (id) ON DELETE CASCADE,
    CHECK ((group_id IS NULL) <> (device_id IS NULL)),
    FOREIGN KEY (channel_id, tenant_id) REFERENCES openwacht.alert_channels (id, tenant_id) ON DELETE CASCADE,
    FOREIGN KEY (item_tenant, group_id) REFERENCES openwacht.device_groups (tenant_id, id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX alert_channel_scope_group ON openwacht.alert_channel_scope (channel_id, group_id) WHERE group_id IS NOT NULL;
CREATE UNIQUE INDEX alert_channel_scope_device ON openwacht.alert_channel_scope (channel_id, device_id) WHERE device_id IS NOT NULL;
CREATE INDEX alert_channel_scope_group_id ON openwacht.alert_channel_scope (group_id) WHERE group_id IS NOT NULL;
CREATE INDEX alert_channel_scope_device_id ON openwacht.alert_channel_scope (device_id) WHERE device_id IS NOT NULL;

-- Mandanten aus Kanal und Gegenstand (nie aus der Eingabe), Grenze 500 je Kanal.
CREATE FUNCTION openwacht.alert_channel_scope_before_insert() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
DECLARE
    v_children boolean;
BEGIN
    SELECT ch.tenant_id, ch.include_children INTO NEW.tenant_id, v_children
      FROM openwacht.alert_channels ch WHERE ch.id = NEW.channel_id;
    IF NEW.tenant_id IS NULL THEN
        RAISE EXCEPTION 'Alarmkanal unbekannt.' USING ERRCODE = '23503';
    END IF;
    IF NEW.group_id IS NOT NULL THEN
        SELECT g.tenant_id INTO NEW.item_tenant FROM openwacht.device_groups g WHERE g.id = NEW.group_id;
    ELSE
        SELECT d.tenant_id INTO NEW.item_tenant FROM openwacht.devices d WHERE d.id = NEW.device_id;
    END IF;
    IF NEW.item_tenant IS NULL THEN
        RAISE EXCEPTION 'Gruppe oder Gerät unbekannt.' USING ERRCODE = '23503';
    END IF;
    IF NEW.item_tenant <> NEW.tenant_id AND NOT (v_children AND EXISTS (
           SELECT 1 FROM openwacht.tenant_closure tc
            WHERE tc.ancestor = NEW.tenant_id AND tc.descendant = NEW.item_tenant AND tc.depth > 0)) THEN
        RAISE EXCEPTION 'Gruppen und Geräte müssen zum Mandanten des Kanals gehören (oder zu einem Untermandanten, wenn der Kanal sie einschließt).'
            USING ERRCODE = '23514';
    END IF;
    IF (SELECT count(*) FROM openwacht.alert_channel_scope WHERE channel_id = NEW.channel_id) >= 500 THEN
        RAISE EXCEPTION 'Höchstens 500 Gruppen und Geräte je Kanal.' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END
$$;
REVOKE ALL ON FUNCTION openwacht.alert_channel_scope_before_insert() FROM PUBLIC;
CREATE TRIGGER alert_channel_scope_before_insert BEFORE INSERT ON openwacht.alert_channel_scope
    FOR EACH ROW EXECUTE FUNCTION openwacht.alert_channel_scope_before_insert();

ALTER TABLE openwacht.alert_channel_scope ENABLE ROW LEVEL SECURITY;
GRANT SELECT, INSERT (channel_id, group_id, device_id), DELETE ON openwacht.alert_channel_scope TO openwacht_app;
CREATE POLICY alert_channel_scope_select ON openwacht.alert_channel_scope FOR SELECT TO openwacht_app
    USING (tenant_id IN (SELECT openwacht.visible_tenants()));
-- Nur Admins des Kanals, und nur Gruppen und Geräte, die sie sehen.
CREATE POLICY alert_channel_scope_insert ON openwacht.alert_channel_scope FOR INSERT TO openwacht_app
    WITH CHECK (tenant_id IN (SELECT openwacht.admin_tenants())
                AND item_tenant IN (SELECT openwacht.visible_tenants()));
CREATE POLICY alert_channel_scope_delete ON openwacht.alert_channel_scope FOR DELETE TO openwacht_app
    USING (tenant_id IN (SELECT openwacht.admin_tenants()));

-- Gerät in einen anderen Mandanten verschoben: aus jeder Auswahl nehmen.
CREATE FUNCTION openwacht.devices_scope_after_move() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
BEGIN
    DELETE FROM openwacht.alert_channel_scope WHERE device_id = NEW.id;
    RETURN NULL;
END
$$;
REVOKE ALL ON FUNCTION openwacht.devices_scope_after_move() FROM PUBLIC;
CREATE TRIGGER devices_scope_after_move AFTER UPDATE OF tenant_id ON openwacht.devices
    FOR EACH ROW WHEN (OLD.tenant_id IS DISTINCT FROM NEW.tenant_id)
    EXECUTE FUNCTION openwacht.devices_scope_after_move();

-- Alle Geräte, die eingeschränkte Kanäle melden: direkt gewählte Geräte und
-- die Geräte gewählter Gruppen samt Untergruppen (höchstens 4 Ebenen).
CREATE FUNCTION openwacht.alert_channel_devices() RETURNS TABLE (channel_id uuid, device_id uuid)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    WITH RECURSIVE g (channel_id, group_id) AS (
        SELECT s.channel_id, s.group_id FROM openwacht.alert_channel_scope s WHERE s.group_id IS NOT NULL
        UNION
        SELECT g.channel_id, c.id FROM g JOIN openwacht.device_groups c ON c.parent_id = g.group_id
    )
    SELECT s.channel_id, s.device_id FROM openwacht.alert_channel_scope s WHERE s.device_id IS NOT NULL
    UNION
    SELECT g.channel_id, d.id FROM g JOIN openwacht.devices d ON d.group_id = g.group_id
$$;

-- Kanäle, die nur kritische Probleme melden (für den Alarmdurchlauf ohne
-- Benutzerkontext; Host- und SNMP-Befunde bewertet die Zentrale selbst).
CREATE FUNCTION openwacht.alert_channels_crit_only() RETURNS SETOF uuid
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    SELECT ch.id FROM openwacht.alert_channels ch WHERE ch.min_status = 'crit'
$$;

-- ---------------------------------------------------------------------------
-- Kandidaten wie 0069 bzw. 0031, dazu die Auswahl des Kanals
-- ---------------------------------------------------------------------------

CREATE OR REPLACE FUNCTION openwacht.alert_candidates()
 RETURNS TABLE(check_id uuid, check_tenant uuid, tenant_name text, check_name text, status text, message text, fails integer, channel_id uuid, alerted text, alerted_at timestamp with time zone, fail_threshold integer)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT c.id, c.tenant_id, t.name, openwacht.check_label(d.name, c.name), c.status, coalesce(c.message, ''), c.fails,
           ch.id, s.alerted, s.alerted_at, c.fail_threshold
      FROM openwacht.checks c
      JOIN openwacht.tenants t ON t.id = c.tenant_id
      LEFT JOIN openwacht.devices d ON d.id = c.device_id
      JOIN openwacht.tenant_closure tc ON tc.descendant = c.tenant_id
      JOIN openwacht.alert_channels ch ON ch.tenant_id = tc.ancestor AND ch.enabled
                                     AND (tc.depth = 0 OR ch.include_children)
      LEFT JOIN openwacht.alert_state s ON s.check_id = c.id AND s.channel_id = ch.id
     WHERE c.enabled AND c.status IS NOT NULL
       AND NOT (c.status = 'ok' AND s.alerted IS NOT DISTINCT FROM 'ok')
       AND NOT (c.status = 'ok' AND s.alerted IS NULL)
       AND NOT (c.status = 'warn' AND s.alerted IS NOT DISTINCT FROM 'warn')
       AND (NOT ch.scope_limited
            OR (ch.id, c.device_id) IN (SELECT x.channel_id, x.device_id FROM openwacht.alert_channel_devices() x))
     ORDER BY ch.id, c.id
$function$;

CREATE OR REPLACE FUNCTION openwacht.alert_host_candidates()
 RETURNS TABLE(agent_id uuid, agent_tenant uuid, tenant_name text, hostname text, revoked boolean, silent_s double precision, metrics jsonb, channels uuid[])
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT a.id, a.tenant_id, t.name, a.hostname, a.revoked_at IS NOT NULL,
           extract(epoch FROM now() - coalesce(a.last_seen, a.created_at))::double precision,
           openwacht.agent_alarm_metrics(a.id, a.snapshot),
           array_agg(ch.id ORDER BY ch.id)
      FROM openwacht.agents a
      JOIN openwacht.tenants t ON t.id = a.tenant_id
      JOIN openwacht.tenant_closure tc ON tc.descendant = a.tenant_id
      JOIN openwacht.alert_channels ch ON ch.tenant_id = tc.ancestor AND ch.enabled
                                     AND (tc.depth = 0 OR ch.include_children)
     WHERE (a.revoked_at IS NULL
            OR EXISTS (SELECT 1 FROM openwacht.alert_state_agents s WHERE s.agent_id = a.id))
       AND (NOT ch.scope_limited
            OR (ch.id, a.device_id) IN (SELECT x.channel_id, x.device_id FROM openwacht.alert_channel_devices() x))
     GROUP BY a.id, t.name
     ORDER BY a.id
$function$;

CREATE OR REPLACE FUNCTION openwacht.alert_snmp_candidates()
 RETURNS TABLE(snmp_id uuid, tenant_name text, name text, disabled boolean, silent_s double precision, interval_s integer, last_error text, snapshot jsonb, cpu15 double precision, rebooted_s double precision, watched text[], channels uuid[], version text, traps jsonb, collector text, collector_on boolean, collector_revoked boolean, collector_seen_s double precision)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT s.id, t.name, d.name, NOT s.enabled,
           extract(epoch FROM now() - greatest(coalesce(s.last_ok, s.changed_at), a.collector_since))::double precision,
           s.interval_s, coalesce(s.last_error, ''), s.snapshot, openwacht.snmp_cpu15(s.id),
           extract(epoch FROM now() - s.rebooted_at)::double precision, s.watched,
           array_agg(ch.id ORDER BY ch.id), s.version, openwacht.snmp_trap_states_json(s.id),
           (SELECT cd.name FROM openwacht.devices cd WHERE cd.id = a.device_id),
           jsonb_typeof(a.snapshot -> 'sammler' -> 'netze') = 'array', a.revoked_at IS NOT NULL,
           extract(epoch FROM now() - a.collector_seen_at)::double precision
      FROM openwacht.snmp_sources s
      JOIN openwacht.devices d ON d.id = s.device_id
      JOIN openwacht.tenants t ON t.id = s.tenant_id
      JOIN openwacht.tenant_closure tc ON tc.descendant = s.tenant_id
      JOIN openwacht.alert_channels ch ON ch.tenant_id = tc.ancestor AND ch.enabled
                                     AND (tc.depth = 0 OR ch.include_children)
      LEFT JOIN openwacht.agents a ON a.id = s.collector_id
     WHERE (s.enabled OR EXISTS (SELECT 1 FROM openwacht.alert_state_snmp x WHERE x.snmp_id = s.id))
       AND (NOT ch.scope_limited
            OR (ch.id, s.device_id) IN (SELECT x.channel_id, x.device_id FROM openwacht.alert_channel_devices() x))
     GROUP BY s.id, t.name, d.name, a.id
     ORDER BY s.id
$function$;

-- Eskalation: Der Zielkanal bekommt nur, was er selbst melden würde.
CREATE OR REPLACE FUNCTION openwacht.escalation_candidates()
    RETURNS TABLE (alarm_id uuid, channel_id uuid, from_channel text, tenant_name text, name text, status text,
                   message text, started_at timestamptz, check_id uuid, agent_id uuid, snmp_id uuid, subject text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    SELECT DISTINCT ON (a.id, e.id) a.id, e.id, c.name, t.name, a.name, a.status, a.message, a.started_at,
           a.check_id, a.agent_id, a.snmp_id, a.subject
      FROM openwacht.alarms a
      JOIN openwacht.tenants t ON t.id = a.tenant_id
      JOIN openwacht.alert_channels c ON c.escalate_channel_id IS NOT NULL AND c.enabled
      JOIN openwacht.alert_channels e ON e.id = c.escalate_channel_id AND e.enabled
     WHERE a.ended_at IS NULL AND a.ack_at IS NULL AND a.status IN ('crit', 'unknown', 'warn')
       AND a.started_at < now() - make_interval(mins => c.escalate_after_min)
       AND ((a.check_id IS NOT NULL AND EXISTS (SELECT 1 FROM openwacht.alert_state s
                 WHERE s.check_id = a.check_id AND s.channel_id = c.id AND s.alerted <> 'ok'))
         OR (a.agent_id IS NOT NULL AND EXISTS (SELECT 1 FROM openwacht.alert_state_agents s
                 WHERE s.agent_id = a.agent_id AND s.subject = a.subject AND s.channel_id = c.id))
         OR (a.snmp_id IS NOT NULL AND EXISTS (SELECT 1 FROM openwacht.alert_state_snmp s
                 WHERE s.snmp_id = a.snmp_id AND s.subject = a.subject AND s.channel_id = c.id)))
       AND NOT EXISTS (SELECT 1 FROM openwacht.alarm_escalations x WHERE x.alarm_id = a.id AND x.channel_id = e.id)
       AND (e.min_status = 'warn' OR a.status = 'crit')
       AND (NOT e.scope_limited OR (e.id, coalesce(
               (SELECT k.device_id FROM openwacht.checks k WHERE k.id = a.check_id),
               (SELECT g.device_id FROM openwacht.agents g WHERE g.id = a.agent_id),
               (SELECT n.device_id FROM openwacht.snmp_sources n WHERE n.id = a.snmp_id)))
            IN (SELECT x.channel_id, x.device_id FROM openwacht.alert_channel_devices() x))
     ORDER BY a.id, e.id, c.name
$$;

DO $$
DECLARE f text;
BEGIN
    FOREACH f IN ARRAY ARRAY['alert_channel_devices()', 'alert_channels_crit_only()', 'devices_scope_after_move()'] LOOP
        EXECUTE format('REVOKE ALL ON FUNCTION openwacht.%s FROM PUBLIC', f);
    END LOOP;
    FOREACH f IN ARRAY ARRAY['alert_channel_devices()', 'alert_channels_crit_only()'] LOOP
        EXECUTE format('GRANT EXECUTE ON FUNCTION openwacht.%s TO openwacht_app', f);
    END LOOP;
END $$;
