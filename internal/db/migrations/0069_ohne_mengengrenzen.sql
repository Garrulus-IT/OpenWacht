-- SPDX-License-Identifier: AGPL-3.0-only

-- 1.0.16: keine Mengengrenzen mehr (Entscheidung des Betreibers nach dem
-- ersten Einsatz: „solche Begrenzungen auf keinen Fall“). Entfernt werden die
-- Obergrenzen je Mandant, je Gerät, je Sammler und je Anbindung: Geräte,
-- SNMP-Geräte, Sensoren, SNMP-Sensoren je Gerät, Gruppen, Alarmkanäle,
-- API-Tokens, Vorlagen, Vorlagensätze, SNMP-Profile, Ausnahmen, Trap-Regeln,
-- Wartungsfenster, Kennfarben und ihre Zuordnungen, Geräte je Sammler,
-- Gruppen je Anbindung, Empfänger, Netze, Schnittstellen. Die Funktionen sind sonst unverändert (Stand nach
-- Migration 0068, mit pg_get_functiondef übernommen). Es bleiben technische
-- Grenzen: Länge von Feldern, Tiefe des Gruppenbaums (4 Ebenen) und von
-- Abhängigkeiten (gegen Kreise).

CREATE OR REPLACE FUNCTION openwacht.alert_channels_before_insert()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    NEW.created_by := openwacht.current_user_id();
    NEW.created_at := now();
    NEW.last_ok := NULL; NEW.last_error := NULL; NEW.last_error_at := NULL;
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.api_token_create(p_tenant uuid, p_name text, p_role text, p_hash bytea, p_expires timestamp with time zone)
 RETURNS uuid
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
DECLARE
    v_actor uuid := openwacht.current_user_id();
    v_id uuid := gen_random_uuid();
    v_user uuid;
BEGIN
    IF v_actor IS NULL OR p_tenant NOT IN (SELECT openwacht.admin_tenants()) THEN
        RAISE EXCEPTION 'Nur Admins des Mandanten legen API-Tokens an.' USING ERRCODE = '42501';
    END IF;
    IF EXISTS (SELECT 1 FROM openwacht.users WHERE id = v_actor AND auth_source = 'token') THEN
        RAISE EXCEPTION 'Ein API-Token legt keine Tokens an.' USING ERRCODE = '42501';
    END IF;
    IF p_role NOT IN ('leser', 'operator') THEN
        RAISE EXCEPTION 'Rolle: Leser oder Operator.' USING ERRCODE = '23514';
    END IF;
    IF p_expires <= now() OR p_expires > now() + interval '366 days' THEN
        RAISE EXCEPTION 'Ablauf: höchstens ein Jahr.' USING ERRCODE = '23514';
    END IF;
    INSERT INTO openwacht.users (tenant_id, email, display_name, password_hash, auth_source)
    VALUES (p_tenant, 'token-' || v_id || '@api-token.invalid', left('API-Token ' || btrim(p_name), 100), NULL, 'token')
    RETURNING id INTO v_user;
    PERFORM set_config('openwacht.token_role', 'an', true);
    INSERT INTO openwacht.role_assignments (user_id, tenant_id, role) VALUES (v_user, p_tenant, p_role);
    PERFORM set_config('openwacht.token_role', '', true);
    INSERT INTO openwacht.api_tokens (id, tenant_id, user_id, name, role, token_hash, expires_at, created_by)
    VALUES (v_id, p_tenant, v_user, btrim(p_name), p_role, p_hash, p_expires, v_actor);
    INSERT INTO openwacht.audit_log (tenant_id, actor_user_id, action, details)
    VALUES (p_tenant, v_actor, 'api_token.angelegt', jsonb_build_object('name', btrim(p_name), 'rolle', p_role, 'ablauf', p_expires));
    RETURN v_id;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.checks_before_insert()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    -- Mit den Rechten des Aufrufers: ein Gerät, das er nicht sieht, gibt es nicht.
    NEW.tenant_id := (SELECT d.tenant_id FROM openwacht.devices d WHERE d.id = NEW.device_id);
    IF NEW.tenant_id IS NULL THEN
        RAISE EXCEPTION 'Check: Gerät nicht gefunden.' USING ERRCODE = '23503';
    END IF;
    NEW.created_by := openwacht.current_user_id();
    NEW.revision := 1;
    NEW.next_run := now();
    NEW.status := NULL; NEW.message := NULL; NEW.metric := NULL; NEW.since := NULL;
    NEW.fails := 0; NEW.last_run := NULL;
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.checks_zz_snmp_device()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    IF NEW.kind <> 'snmp_oid' THEN
        RETURN NEW;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM openwacht.snmp_sources s
                    WHERE s.device_id = NEW.device_id AND s.tenant_id = NEW.tenant_id AND s.version IN ('1', '2c', '3')) THEN
        RAISE EXCEPTION 'SNMP-Sensoren brauchen ein Gerät mit SNMP-Abfrage.' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.device_groups_before_write()
 RETURNS trigger
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
DECLARE
    lvl    integer := 1;
    height integer := 0;
    cur    uuid;
BEGIN
    IF TG_OP = 'UPDATE' AND (NEW.id IS DISTINCT FROM OLD.id OR NEW.tenant_id IS DISTINCT FROM OLD.tenant_id) THEN
        RAISE EXCEPTION 'ID und Mandant einer Gruppe sind unveränderlich.' USING ERRCODE = '23514';
    END IF;
    IF TG_OP = 'UPDATE' AND NEW.parent_id IS NOT DISTINCT FROM OLD.parent_id THEN
        RETURN NEW; -- nur Name oder Reihenfolge
    END IF;
    -- Änderungen am Baum eines Mandanten nacheinander, sonst könnten zwei
    -- gleichzeitige Verschiebungen (A in B, B in A) einen Zyklus bauen.
    PERFORM pg_advisory_xact_lock(hashtextextended('openwacht.device_groups:' || NEW.tenant_id::text, 0));
    IF TG_OP = 'INSERT' THEN
        NEW.created_at := now();
    END IF;
    -- Ebene der Gruppe an ihrem neuen Platz; dabei auf Zyklen achten.
    cur := NEW.parent_id;
    WHILE cur IS NOT NULL LOOP
        IF cur = NEW.id THEN
            RAISE EXCEPTION 'Eine Gruppe kann nicht in sich selbst oder ihre Untergruppen verschoben werden.'
                USING ERRCODE = '23514', CONSTRAINT = 'device_groups_cycle';
        END IF;
        lvl := lvl + 1;
        IF lvl > 4 THEN
            RAISE EXCEPTION 'Höchstens 4 Ebenen.' USING ERRCODE = '23514', CONSTRAINT = 'device_groups_depth';
        END IF;
        SELECT g.parent_id INTO cur FROM openwacht.device_groups g WHERE g.id = cur;
    END LOOP;
    -- Beim Verschieben zieht der ganze Teilbaum mit.
    IF TG_OP = 'UPDATE' THEN
        WITH RECURSIVE sub(id, h) AS (
            SELECT NEW.id, 0
            UNION ALL
            SELECT g.id, s.h + 1 FROM openwacht.device_groups g JOIN sub s ON g.parent_id = s.id WHERE s.h < 4
        ) SELECT max(h) INTO height FROM sub;
        IF lvl + height > 4 THEN
            RAISE EXCEPTION 'Höchstens 4 Ebenen.' USING ERRCODE = '23514', CONSTRAINT = 'device_groups_depth';
        END IF;
    END IF;
    -- Neu oder verschoben: ans Ende der neuen Geschwister.
    SELECT coalesce(max(g.position) + 1, 0) INTO NEW.position
      FROM openwacht.device_groups g
     WHERE g.tenant_id = NEW.tenant_id AND g.parent_id IS NOT DISTINCT FROM NEW.parent_id AND g.id <> NEW.id;
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.devices_before_insert()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    NEW.created_by := openwacht.current_user_id();
    NEW.created_at := now();
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.directory_groups_check()
 RETURNS trigger
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM openwacht.tenant_closure c WHERE c.ancestor = NEW.tenant_id AND c.descendant = NEW.target_tenant) THEN
        RAISE EXCEPTION 'Der Mandant liegt nicht unter dem Mandanten der Anbindung.' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.kennfarben_before()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    IF TG_OP = 'INSERT' THEN
        NEW.created_at := now();
    ELSIF NEW.id IS DISTINCT FROM OLD.id OR NEW.tenant_id IS DISTINCT FROM OLD.tenant_id
          OR NEW.created_at IS DISTINCT FROM OLD.created_at THEN
        RAISE EXCEPTION 'ID und Mandant einer Kennfarbe sind unveränderlich.';
    END IF;
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.maintenance_windows_before()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
DECLARE
    uid uuid := openwacht.current_user_id();
BEGIN
    NEW.tenant_id := CASE
        WHEN NEW.device_id IS NOT NULL THEN (SELECT d.tenant_id FROM openwacht.devices d WHERE d.id = NEW.device_id)
        WHEN NEW.check_id IS NOT NULL THEN (SELECT c.tenant_id FROM openwacht.checks c WHERE c.id = NEW.check_id)
        ELSE (SELECT g.tenant_id FROM openwacht.device_groups g WHERE g.id = NEW.group_id) END;
    IF NEW.tenant_id IS NULL THEN
        RAISE EXCEPTION 'Wartungsfenster: Ziel nicht gefunden.' USING ERRCODE = '23503';
    END IF;
    IF TG_OP = 'INSERT' THEN
        NEW.created_by := uid;
        NEW.created_by_name := (SELECT u.display_name FROM openwacht.users u WHERE u.id = uid);
        NEW.created_at := now();
    ELSE
        NEW.id := OLD.id;
        NEW.created_by := OLD.created_by;
        NEW.created_by_name := OLD.created_by_name;
        NEW.created_at := OLD.created_at;
    END IF;
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.sensor_kennfarben_before()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    IF TG_OP = 'UPDATE' AND (NEW.id IS DISTINCT FROM OLD.id OR NEW.agent_id IS DISTINCT FROM OLD.agent_id
            OR NEW.snmp_id IS DISTINCT FROM OLD.snmp_id OR NEW.subject IS DISTINCT FROM OLD.subject) THEN
        RAISE EXCEPTION 'Nur die Kennfarbe einer Zuordnung ist änderbar.';
    END IF;
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.sensor_template_sets_before()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    IF TG_OP = 'INSERT' THEN
        NEW.created_at := now();
    ELSIF NEW.id IS DISTINCT FROM OLD.id OR NEW.tenant_id IS DISTINCT FROM OLD.tenant_id THEN
        RAISE EXCEPTION 'ID und Mandant eines Vorlagensatzes sind unveränderlich.';
    END IF;
    NEW.changed_at := now();
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.sensor_templates_before()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    IF TG_OP = 'INSERT' THEN
        NEW.created_at := now();
    ELSIF NEW.id IS DISTINCT FROM OLD.id OR NEW.tenant_id IS DISTINCT FROM OLD.tenant_id THEN
        RAISE EXCEPTION 'ID und Mandant einer Vorlage sind unveränderlich.';
    END IF;
    NEW.changed_at := now();
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.snmp_exclusions_before()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    IF TG_OP = 'INSERT' THEN
    ELSIF NEW.id IS DISTINCT FROM OLD.id OR NEW.snmp_id IS DISTINCT FROM OLD.snmp_id
          OR NEW.subject IS DISTINCT FROM OLD.subject THEN
        RAISE EXCEPTION 'Nur die Begründung einer Ausnahme ist änderbar.';
    END IF;
    NEW.created_by := openwacht.current_user_id();
    NEW.created_at := now();
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.snmp_profiles_before_write()
 RETURNS trigger
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
BEGIN
    IF TG_OP = 'UPDATE' AND (NEW.id IS DISTINCT FROM OLD.id OR NEW.tenant_id IS DISTINCT FROM OLD.tenant_id) THEN
        RAISE EXCEPTION 'ID und Mandant eines Profils sind unveränderlich.' USING ERRCODE = '23514';
    END IF;
    IF TG_OP = 'INSERT' THEN
        NEW.created_at := now();
    END IF;
    NEW.updated_at := now();
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.snmp_sources_before_insert()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    -- Mit den Rechten des Aufrufers: ein Gerät, das er nicht sieht, gibt es nicht.
    NEW.tenant_id := (SELECT d.tenant_id FROM openwacht.devices d WHERE d.id = NEW.device_id);
    IF NEW.tenant_id IS NULL THEN
        RAISE EXCEPTION 'SNMP: Gerät nicht gefunden.' USING ERRCODE = '23503';
    END IF;
    NEW.created_by := openwacht.current_user_id();
    NEW.created_at := now(); NEW.changed_at := now();
    NEW.revision := 1; NEW.next_run := now();
    NEW.last_try := NULL; NEW.last_ok := NULL; NEW.last_error := NULL;
    NEW.snapshot := NULL; NEW.rebooted_at := NULL;
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.snmp_sources_collector()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    IF NEW.collector_id IS NULL OR (TG_OP = 'UPDATE' AND NEW.collector_id IS NOT DISTINCT FROM OLD.collector_id) THEN
        RETURN NEW;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM openwacht.agents a
                    WHERE a.id = NEW.collector_id AND a.tenant_id = NEW.tenant_id AND a.revoked_at IS NULL) THEN
        RAISE EXCEPTION 'Sammler nicht gefunden oder gesperrt.' USING ERRCODE = '23503';
    END IF;
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.snmp_trap_rules_before_write()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
BEGIN
    IF TG_OP = 'UPDATE' AND (NEW.id IS DISTINCT FROM OLD.id
                             OR (NEW.tenant_id IS DISTINCT FROM OLD.tenant_id AND NOT openwacht.moving())) THEN
        RAISE EXCEPTION 'ID und Mandant einer Trap-Regel sind unveränderlich.' USING ERRCODE = '23514';
    END IF;
    IF TG_OP = 'INSERT' THEN
        PERFORM pg_advisory_xact_lock(hashtextextended('openwacht.snmp_trap_rules:' || NEW.tenant_id::text, 0));
        NEW.created_at := now();
    END IF;
    IF NEW.clears IS NOT NULL THEN
        IF NEW.clears = NEW.id THEN
            RAISE EXCEPTION 'Eine Entwarnung kann nicht sich selbst beenden.' USING ERRCODE = '23514', CONSTRAINT = 'snmp_trap_rules_clears';
        END IF;
        IF NOT openwacht.moving() AND NOT EXISTS (SELECT 1 FROM openwacht.snmp_trap_rules r
                        WHERE r.id = NEW.clears AND r.tenant_id = NEW.tenant_id AND r.action IN ('warn', 'crit')) THEN
            RAISE EXCEPTION 'Eine Entwarnung muss eine Regel mit Warnung oder Fehler desselben Mandanten beenden.'
                USING ERRCODE = '23514', CONSTRAINT = 'snmp_trap_rules_clears';
        END IF;
    END IF;
    IF TG_OP = 'UPDATE' AND NEW.action NOT IN ('warn', 'crit')
       AND EXISTS (SELECT 1 FROM openwacht.snmp_trap_rules r WHERE r.clears = NEW.id) THEN
        RAISE EXCEPTION 'Diese Regel wird von einer Entwarnung beendet und muss Warnung oder Fehler bleiben.'
            USING ERRCODE = '23514', CONSTRAINT = 'snmp_trap_rules_clears';
    END IF;
    RETURN NEW;
END
$function$;

-- Empfänger je Kanal, Verlaufsreihen je Meldung, überwachte Schnittstellen,
-- Netze, Sensoren je Vorlagensatz und Alarmziele ebenfalls ohne Obergrenze.

CREATE OR REPLACE FUNCTION openwacht.alert_channel_users_before_insert()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
DECLARE
    k text;
    tgt text;
BEGIN
    SELECT ch.tenant_id, ch.kind, ch.sms_target INTO NEW.tenant_id, k, tgt FROM openwacht.alert_channels ch WHERE ch.id = NEW.channel_id;
    IF k IS DISTINCT FROM 'mail' AND NOT (k = 'sms' AND tgt = 'benutzer') THEN
        RAISE EXCEPTION 'Empfänger gibt es nur bei Mail-Kanälen und SMS-Kanälen an Benutzer.' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.snmp_record(p_id uuid, p_revision integer, p_ok boolean, p_error text, p_snapshot jsonb, p_rebooted boolean, p_series text[], p_values double precision[])
 RETURNS boolean
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
DECLARE
    v_tenant uuid;
BEGIN
    IF cardinality(p_series) IS DISTINCT FROM cardinality(p_values) THEN
        RAISE EXCEPTION 'snmp_record: Reihen ungültig' USING ERRCODE = '22023';
    END IF;
    UPDATE openwacht.snmp_sources s
       SET last_try    = now(),
           next_run    = now() + make_interval(secs => s.interval_s),
           last_ok     = CASE WHEN p_ok THEN now() ELSE s.last_ok END,
           last_error  = CASE WHEN p_ok THEN NULL ELSE left(openwacht.alarm_clean(p_error), 300) END,
           snapshot    = CASE WHEN p_ok THEN p_snapshot ELSE s.snapshot END,
           rebooted_at = CASE WHEN p_ok AND p_rebooted THEN now() ELSE s.rebooted_at END
     WHERE s.id = p_id AND s.revision = p_revision AND s.enabled
    RETURNING s.tenant_id INTO v_tenant;
    IF NOT FOUND THEN
        RETURN false;
    END IF;
    IF p_ok AND cardinality(p_series) > 0 THEN
        BEGIN
            INSERT INTO openwacht.metrics_snmp_raw (tenant_id, snmp_id, ts, series, value)
            SELECT DISTINCT ON (x.series) v_tenant, p_id, now(), x.series, x.value
              FROM unnest(p_series, p_values) AS x(series, value);
        EXCEPTION WHEN check_violation THEN
            RAISE WARNING 'Verlauf: Messwerte von SNMP-Quelle % nicht gespeichert: %', p_id, SQLERRM;
        END;
    END IF;
    RETURN true;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.agent_report(p_agent uuid, p_serial text, p_hostname text, p_snapshot jsonb, p_series text[], p_values double precision[], p_addr inet)
 RETURNS boolean
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
DECLARE
    v_tenant uuid;
    v_count  integer;
BEGIN
    IF cardinality(p_series) IS DISTINCT FROM cardinality(p_values) THEN
        RAISE EXCEPTION 'agent_report: Reihen ungültig' USING ERRCODE = '22023';
    END IF;
    UPDATE openwacht.agents
       SET last_seen = now(), hostname = p_hostname, snapshot = p_snapshot,
           last_addr = coalesce(p_addr, last_addr),
           cert_serial_prev = CASE WHEN p_serial = cert_serial THEN NULL ELSE cert_serial_prev END,
           report_count = CASE WHEN report_window > now() - interval '1 minute' THEN least(report_count + 1, 1000000) ELSE 1 END,
           report_window = CASE WHEN report_window > now() - interval '1 minute' THEN report_window ELSE now() END
     WHERE id = p_agent AND revoked_at IS NULL
       AND p_serial IN (cert_serial, cert_serial_prev)
    RETURNING tenant_id, report_count INTO v_tenant, v_count;
    IF NOT FOUND THEN
        RETURN false;
    END IF;
    IF v_count > 20 THEN
        IF v_count = 21 THEN
            RAISE WARNING 'Verlauf: Agent % meldet zu oft, Messwerte bis zur nächsten Minute verworfen', p_agent;
        END IF;
        RETURN true;
    END IF;
    BEGIN
        INSERT INTO openwacht.metrics_host_raw (tenant_id, agent_id, ts, series, value)
        SELECT DISTINCT ON (x.series) v_tenant, p_agent, now(), x.series, x.value
          FROM unnest(p_series, p_values) AS x(series, value);
    EXCEPTION WHEN check_violation THEN
        RAISE WARNING 'Verlauf: Messwerte von Agent % nicht gespeichert: %', p_agent, SQLERRM;
    END;
    RETURN true;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.valid_watched(w text[])
 RETURNS boolean
 LANGUAGE sql
 IMMUTABLE
AS $function$
    SELECT NOT EXISTS (SELECT 1 FROM unnest(w) x WHERE x IS NULL OR char_length(x) NOT BETWEEN 1 AND 200 OR x ~ '[[:cntrl:]]')
$function$;

CREATE OR REPLACE FUNCTION openwacht.valid_nets(n cidr[])
 RETURNS boolean
 LANGUAGE sql
 IMMUTABLE
AS $function$
    SELECT n IS NULL OR array_position(n, NULL) IS NULL
$function$;

CREATE OR REPLACE FUNCTION openwacht.valid_template_set_items(items jsonb)
 RETURNS boolean
 LANGUAGE sql
 IMMUTABLE PARALLEL SAFE
 SET search_path TO 'pg_catalog'
AS $function$
    SELECT jsonb_typeof(items) = 'array'
       AND jsonb_array_length(items) >= 1
       AND octet_length(items::text) <= 16777216
       AND NOT EXISTS (
           SELECT 1 FROM jsonb_array_elements(items) AS e(x)
            WHERE jsonb_typeof(x) <> 'object'
               OR NOT (x ?& ARRAY['name', 'typ', 'ziel', 'intervall_sekunden', 'notiz'])
               OR (SELECT count(*) FROM jsonb_object_keys(x)) <> 5 + (CASE WHEN x ? 'kennfarbe' THEN 1 ELSE 0 END)
               OR (x ? 'kennfarbe' AND (jsonb_typeof(x->'kennfarbe') <> 'string'
                   OR x->>'kennfarbe' !~ '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'))
               OR jsonb_typeof(x->'name') <> 'string'
               OR char_length(x->>'name') NOT BETWEEN 1 AND 100
               OR x->>'name' ~ '[[:cntrl:]]'
               OR jsonb_typeof(x->'notiz') <> 'string'
               OR char_length(x->>'notiz') > 200
               OR x->>'notiz' ~ '[[:cntrl:]]'
               OR jsonb_typeof(x->'typ') <> 'string'
               OR NOT openwacht.is_check_kind(x->>'typ')
               OR jsonb_typeof(x->'ziel') <> 'object'
               OR jsonb_typeof(x->'intervall_sekunden') <> 'number'
               OR (x->>'intervall_sekunden') !~ '^[0-9]{1,5}$'
               OR (x->>'intervall_sekunden')::integer NOT BETWEEN 30 AND 86400
               OR (openwacht.is_agent_kind(x->>'typ') AND (x->>'intervall_sekunden')::integer < 60))
       AND (SELECT count(DISTINCT lower(e->>'name')) FROM jsonb_array_elements(items) AS a(e)) = jsonb_array_length(items)
$function$;

ALTER TABLE openwacht.settings DROP CONSTRAINT settings_alert_targets_check;
ALTER TABLE openwacht.settings ADD CONSTRAINT settings_alert_targets_check
    CHECK (alert_targets IS NULL OR array_position(alert_targets, NULL::text) IS NULL);

-- Startseite: beliebig viele Widgets und Seiten.

CREATE OR REPLACE FUNCTION openwacht.dashboard_widgets_valid(w jsonb)
 RETURNS boolean
 LANGUAGE plpgsql
 IMMUTABLE
 SET search_path TO 'pg_catalog'
AS $function$
DECLARE
    e     jsonb;
    k     text;
    typ   text;
    ids   text[] := '{}';
    uuid_re constant text := '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$';
    hat_groesse boolean;
    hat_mass    boolean;
BEGIN
    IF w IS NULL OR jsonb_typeof(w) <> 'array' OR octet_length(w::text) > 4194304 THEN
        RETURN false;
    END IF;
    FOR e IN SELECT x FROM jsonb_array_elements(w) AS t(x) LOOP
        IF jsonb_typeof(e) <> 'object' THEN
            RETURN false;
        END IF;
        FOR k IN SELECT jsonb_object_keys(e) LOOP
            IF k <> ALL (ARRAY['id', 'typ', 'groesse', 'breite', 'hoehe', 'titel', 'seite', 'mandant_id', 'geraet_id',
                               'zeitraum', 'wert', 'text', 'sensor']) THEN
                RETURN false;
            END IF;
        END LOOP;
        IF jsonb_typeof(e -> 'id') IS DISTINCT FROM 'string' OR (e ->> 'id') !~ '^[a-z0-9]{4,16}$' OR (e ->> 'id') = ANY (ids) THEN
            RETURN false;
        END IF;
        ids := ids || (e ->> 'id');
        typ := e ->> 'typ';
        IF jsonb_typeof(e -> 'typ') IS DISTINCT FROM 'string' OR typ <> ALL (ARRAY['zustand', 'alarme', 'sensoren', 'auslastung',
                'platten', 'prognose', 'alarme_je_tag', 'verfuegbarkeit', 'graph', 'sonne', 'ereignisse',
                'zertifikate', 'wartung', 'uhr', 'notiz', 'sensor']) THEN
            RETURN false;
        END IF;
        -- Größe: alt „groesse“ oder neu Breite und Höhe (beide).
        hat_groesse := e ? 'groesse' AND jsonb_typeof(e -> 'groesse') <> 'null';
        hat_mass := (e ? 'breite' AND jsonb_typeof(e -> 'breite') <> 'null') OR (e ? 'hoehe' AND jsonb_typeof(e -> 'hoehe') <> 'null');
        IF hat_groesse AND (jsonb_typeof(e -> 'groesse') <> 'string' OR (e ->> 'groesse') <> ALL (ARRAY['klein', 'breit', 'hoch'])) THEN
            RETURN false;
        END IF;
        IF hat_mass THEN
            IF jsonb_typeof(e -> 'breite') IS DISTINCT FROM 'number' OR jsonb_typeof(e -> 'hoehe') IS DISTINCT FROM 'number'
               OR (e ->> 'breite') !~ '^[0-9]{1,2}$' OR (e ->> 'hoehe') !~ '^[0-9]$'
               OR (e ->> 'breite')::int NOT BETWEEN 2 AND 12 OR (e ->> 'hoehe')::int NOT BETWEEN 1 AND 6 THEN
                RETURN false;
            END IF;
        ELSIF NOT hat_groesse THEN
            RETURN false;
        END IF;
        IF e ? 'titel' AND jsonb_typeof(e -> 'titel') <> 'null'
           AND (jsonb_typeof(e -> 'titel') <> 'string' OR char_length(e ->> 'titel') NOT BETWEEN 1 AND 60
                OR (e ->> 'titel') ~ '[[:cntrl:]]') THEN
            RETURN false;
        END IF;
        IF e ? 'seite' AND jsonb_typeof(e -> 'seite') <> 'null'
           AND (jsonb_typeof(e -> 'seite') <> 'number' OR (e ->> 'seite') !~ '^[0-9]{1,4}$') THEN
            RETURN false;
        END IF;
        IF e ? 'mandant_id' AND jsonb_typeof(e -> 'mandant_id') <> 'null'
           AND (jsonb_typeof(e -> 'mandant_id') <> 'string' OR (e ->> 'mandant_id') !~ uuid_re) THEN
            RETURN false;
        END IF;
        -- Gerät, Zeitraum und Wert nur beim Graphen; ein Gerät bestimmt den Mandanten selbst.
        IF e ? 'geraet_id' AND jsonb_typeof(e -> 'geraet_id') <> 'null' THEN
            IF typ <> 'graph' OR jsonb_typeof(e -> 'geraet_id') <> 'string' OR (e ->> 'geraet_id') !~ uuid_re
               OR (e ? 'mandant_id' AND jsonb_typeof(e -> 'mandant_id') <> 'null') THEN
                RETURN false;
            END IF;
        END IF;
        IF e ? 'zeitraum' AND jsonb_typeof(e -> 'zeitraum') <> 'null'
           AND (typ <> 'graph' OR jsonb_typeof(e -> 'zeitraum') <> 'string' OR (e ->> 'zeitraum') <> ALL (ARRAY['1h', '24h', '7t', '30t'])) THEN
            RETURN false;
        END IF;
        IF e ? 'wert' AND jsonb_typeof(e -> 'wert') <> 'null'
           AND (typ <> 'graph' OR jsonb_typeof(e -> 'wert') <> 'string' OR (e ->> 'wert') <> ALL (ARRAY['cpu', 'speicher'])) THEN
            RETURN false;
        END IF;
        -- Text nur an der Notiz (Zeilenumbrüche erlaubt, sonst keine Steuerzeichen).
        IF e ? 'text' AND jsonb_typeof(e -> 'text') <> 'null'
           AND (typ <> 'notiz' OR jsonb_typeof(e -> 'text') <> 'string' OR char_length(e ->> 'text') > 500
                OR replace(e ->> 'text', E'\n', '') ~ '[[:cntrl:]]') THEN
            RETURN false;
        END IF;
        IF e ? 'sensor' AND jsonb_typeof(e -> 'sensor') <> 'null'
           AND (typ <> 'sensor' OR jsonb_typeof(e -> 'sensor') <> 'string' OR char_length(e ->> 'sensor') NOT BETWEEN 3 AND 200
                OR (e ->> 'sensor') !~ '^[chs]:' OR (e ->> 'sensor') ~ '[[:cntrl:]]') THEN
            RETURN false;
        END IF;
    END LOOP;
    RETURN true;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.dashboard_pages_valid(p jsonb)
 RETURNS boolean
 LANGUAGE plpgsql
 IMMUTABLE
 SET search_path TO 'pg_catalog'
AS $function$
DECLARE
    e jsonb;
BEGIN
    IF p IS NULL OR jsonb_typeof(p) <> 'array' THEN
        RETURN false;
    END IF;
    FOR e IN SELECT x FROM jsonb_array_elements(p) AS t(x) LOOP
        IF jsonb_typeof(e) <> 'string' OR char_length(e #>> '{}') NOT BETWEEN 1 AND 40 OR (e #>> '{}') ~ '[[:cntrl:]]' THEN
            RETURN false;
        END IF;
    END LOOP;
    RETURN true;
END
$function$;

-- Interne Höchstzahlen in Abfragen (LIMIT) der Alarme, Wartung, Traps, Sammler
-- und Sensorlisten der Agents entfallen: Bei mehr Geräten blieben sonst Alarme
-- still aus. Agents vor 1.0.16 bekommen höchstens 200 Sensoren und 500
-- Geräte (ihre eigene Grenze); das kürzt die Zentrale.

CREATE OR REPLACE FUNCTION openwacht.alarm_host_sources()
 RETURNS TABLE(agent_id uuid, hostname text, silent_s double precision, metrics jsonb)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT a.id, a.hostname,
           extract(epoch FROM now() - coalesce(a.last_seen, a.created_at))::double precision,
           openwacht.agent_alarm_metrics(a.id, a.snapshot)
      FROM openwacht.agents a
     WHERE a.revoked_at IS NULL
     ORDER BY a.id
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
     WHERE a.revoked_at IS NULL
        OR EXISTS (SELECT 1 FROM openwacht.alert_state_agents s WHERE s.agent_id = a.id)
     GROUP BY a.id, t.name
     ORDER BY a.id
$function$;

CREATE OR REPLACE FUNCTION openwacht.alert_host_states()
 RETURNS TABLE(agent_id uuid, channel_id uuid, subject text, alerted text, alerted_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT s.agent_id, s.channel_id, s.subject, s.alerted, s.alerted_at
      FROM openwacht.alert_state_agents s
     ORDER BY s.channel_id, s.agent_id, s.subject
$function$;

CREATE OR REPLACE FUNCTION openwacht.alert_snmp_states()
 RETURNS TABLE(snmp_id uuid, channel_id uuid, subject text, alerted text, alerted_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT s.snmp_id, s.channel_id, s.subject, s.alerted, s.alerted_at
      FROM openwacht.alert_state_snmp s
     ORDER BY s.channel_id, s.snmp_id, s.subject
$function$;

CREATE OR REPLACE FUNCTION openwacht.alarm_open()
 RETURNS TABLE(check_id uuid, agent_id uuid, snmp_id uuid, subject text, name text, status text, message text, acknowledged boolean)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT a.check_id, a.agent_id, a.snmp_id, a.subject, a.name, a.status, a.message, a.ack_at IS NOT NULL
      FROM openwacht.alarms a
     WHERE a.ended_at IS NULL
     ORDER BY a.started_at
$function$;

CREATE OR REPLACE FUNCTION openwacht.snmp_oid_checks(p_sources uuid[])
 RETURNS TABLE(source_id uuid, id uuid, revision integer, target jsonb)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT s.id, c.id, c.revision, c.target
      FROM openwacht.snmp_sources s
      JOIN openwacht.checks c ON c.device_id = s.device_id AND c.tenant_id = s.tenant_id
     WHERE s.id = ANY (p_sources) AND s.version IN ('1', '2c', '3')
       AND c.kind = 'snmp_oid' AND c.enabled
     ORDER BY s.id, c.created_at, c.id
$function$;

CREATE OR REPLACE FUNCTION openwacht.traps_sources()
 RETURNS TABLE(id uuid, tenant_id uuid, device_id uuid, device_name text, version text, host text, port integer, trap_secret_enc bytea, tenants uuid[], groups uuid[])
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT s.id, s.tenant_id, s.device_id, d.name, s.version, s.host, s.port, s.trap_secret_enc,
           (SELECT array_agg(tc.ancestor ORDER BY tc.depth) FROM openwacht.tenant_closure tc WHERE tc.descendant = s.tenant_id),
           (WITH RECURSIVE up(id, parent_id, lvl) AS (
                SELECT g.id, g.parent_id, 0 FROM openwacht.device_groups g WHERE g.id = d.group_id
                UNION ALL
                SELECT g.id, g.parent_id, up.lvl + 1 FROM openwacht.device_groups g JOIN up ON g.id = up.parent_id
                 WHERE up.lvl < 8)
            SELECT coalesce(array_agg(up.id ORDER BY up.lvl), '{}') FROM up)
      FROM openwacht.snmp_sources s JOIN openwacht.devices d ON d.id = s.device_id
     WHERE s.traps AND s.enabled AND s.trap_secret_enc IS NOT NULL AND s.version IN ('1', '2c', '3')
     ORDER BY s.id
$function$;

CREATE OR REPLACE FUNCTION openwacht.traps_rules()
 RETURNS TABLE(id uuid, tenant_id uuid, pos integer, name text, group_id uuid, device_id uuid, trap_oid text, vb_oid text, vb_op text, vb_value text, action text, key_oid text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT r.id, r.tenant_id, r.position, r.name, r.group_id, r.device_id, r.trap_oid, r.vb_oid, r.vb_op, r.vb_value,
           r.action, r.key_oid
      FROM openwacht.snmp_trap_rules r
     WHERE r.enabled
     ORDER BY r.tenant_id, r.position, r.created_at, r.id
$function$;

CREATE OR REPLACE FUNCTION openwacht.traps_engines()
 RETURNS TABLE(source_id uuid, engine_id bytea, boots integer, engine_time integer, seen_at timestamp with time zone)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT e.source_id, e.engine_id, e.boots, e.engine_time, e.seen_at FROM openwacht.snmp_trap_engines e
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
     WHERE s.enabled OR EXISTS (SELECT 1 FROM openwacht.alert_state_snmp x WHERE x.snmp_id = s.id)
     GROUP BY s.id, t.name, d.name, a.id
     ORDER BY s.id
$function$;

CREATE OR REPLACE FUNCTION openwacht.alarm_snmp_sources()
 RETURNS TABLE(snmp_id uuid, name text, silent_s double precision, interval_s integer, last_error text, snapshot jsonb, cpu15 double precision, rebooted_s double precision, watched text[], version text, traps jsonb, collector text, collector_on boolean, collector_revoked boolean, collector_seen_s double precision)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT s.id, d.name,
           extract(epoch FROM now() - greatest(coalesce(s.last_ok, s.changed_at), a.collector_since))::double precision,
           s.interval_s, coalesce(s.last_error, ''), s.snapshot, openwacht.snmp_cpu15(s.id),
           extract(epoch FROM now() - s.rebooted_at)::double precision, s.watched, s.version,
           openwacht.snmp_trap_states_json(s.id),
           (SELECT cd.name FROM openwacht.devices cd WHERE cd.id = a.device_id),
           jsonb_typeof(a.snapshot -> 'sammler' -> 'netze') = 'array', a.revoked_at IS NOT NULL,
           extract(epoch FROM now() - a.collector_seen_at)::double precision
      FROM openwacht.snmp_sources s JOIN openwacht.devices d ON d.id = s.device_id
      LEFT JOIN openwacht.agents a ON a.id = s.collector_id
     WHERE s.enabled
     ORDER BY s.id
$function$;

CREATE OR REPLACE FUNCTION openwacht.settings_tenants()
 RETURNS TABLE(id uuid, parent_id uuid, name text)
 LANGUAGE plpgsql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
BEGIN
    IF NOT openwacht.is_platform_operator() THEN
        RAISE EXCEPTION 'Nur für Betreiber.' USING ERRCODE = '42501';
    END IF;
    RETURN QUERY SELECT t.id, t.parent_id, t.name FROM openwacht.tenants t ORDER BY lower(t.name);
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.disk_forecasts_sys(p_devices uuid[], p_window interval, p_drop double precision)
 RETURNS TABLE(art text, quelle uuid, device_id uuid, platte text, slope_day double precision, points bigint, span_days double precision, current double precision, after_drop boolean)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
WITH w AS (
    SELECT done_1h, now() - p_window AS von FROM openwacht.metrics_watermarks()
), src AS (
    SELECT 'host'::text AS art, a.id AS quelle, a.device_id, m.series, m.bucket AS t, m.avg AS v
      FROM openwacht.metrics_host_1h m JOIN openwacht.agents a ON a.id = m.agent_id, w
     WHERE a.revoked_at IS NULL AND m.series LIKE 'platte:%' AND m.bucket >= w.von AND m.bucket < w.done_1h
       AND (p_devices IS NULL OR a.device_id = ANY (p_devices))
    UNION ALL
    SELECT 'host', a.id, a.device_id, r.series, date_bin('1 hour', r.ts, timestamptz 'epoch'), avg(r.value)
      FROM openwacht.metrics_host_raw r JOIN openwacht.agents a ON a.id = r.agent_id, w
     WHERE a.revoked_at IS NULL AND r.series LIKE 'platte:%' AND r.ts >= greatest(w.von, w.done_1h)
       AND (p_devices IS NULL OR a.device_id = ANY (p_devices))
     GROUP BY 1, 2, 3, 4, 5
    UNION ALL
    SELECT 'snmp', q.id, q.device_id, m.series, m.bucket, m.avg
      FROM openwacht.metrics_snmp_1h m JOIN openwacht.snmp_sources q ON q.id = m.snmp_id, w
     WHERE q.enabled AND m.series LIKE 'platte:%' AND m.bucket >= w.von AND m.bucket < w.done_1h
       AND (p_devices IS NULL OR q.device_id = ANY (p_devices))
    UNION ALL
    SELECT 'snmp', q.id, q.device_id, r.series, date_bin('1 hour', r.ts, timestamptz 'epoch'), avg(r.value)
      FROM openwacht.metrics_snmp_raw r JOIN openwacht.snmp_sources q ON q.id = r.snmp_id, w
     WHERE q.enabled AND r.series LIKE 'platte:%' AND r.ts >= greatest(w.von, w.done_1h)
       AND (p_devices IS NULL OR q.device_id = ANY (p_devices))
     GROUP BY 1, 2, 3, 4, 5
), d AS (
    SELECT src.*, lag(v) OVER (PARTITION BY art, quelle, series ORDER BY t) AS prev FROM src
), cut AS (
    SELECT art, quelle, series, max(t) FILTER (WHERE prev - v >= p_drop) AS c FROM d GROUP BY 1, 2, 3
), seg AS (
    SELECT d.*, cut.c FROM d JOIN cut USING (art, quelle, series) WHERE cut.c IS NULL OR d.t >= cut.c
)
SELECT seg.art, seg.quelle, seg.device_id, substr(seg.series, 8),
       coalesce(regr_slope(seg.v, extract(epoch FROM seg.t)) * 86400, 'NaN'::double precision),
       count(*), extract(epoch FROM max(seg.t) - min(seg.t))::double precision / 86400,
       (array_agg(seg.v ORDER BY seg.t DESC))[1], bool_or(seg.c IS NOT NULL)
  FROM seg
 GROUP BY seg.art, seg.quelle, seg.device_id, seg.series
HAVING max(seg.t) >= now() - interval '1 day'
 ORDER BY 1, 2, 4
$function$;

CREATE OR REPLACE FUNCTION openwacht.maintenance_windows_all()
 RETURNS TABLE(id uuid, repeat text, starts_at timestamp with time zone, ends_at timestamp with time zone, weekdays smallint, nth smallint, weekday smallint, offset_days smallint, start_time time without time zone, duration_min integer, tz text)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT w.id, w.repeat, w.starts_at, w.ends_at, w.weekdays, w.nth, w.weekday, w.offset_days, w.start_time,
           w.duration_min, w.tz
      FROM openwacht.maintenance_windows w WHERE w.enabled ORDER BY w.id
$function$;

CREATE OR REPLACE FUNCTION openwacht.maintenance_active()
 RETURNS TABLE(check_id uuid, agent_id uuid, snmp_id uuid, ends_at timestamp with time zone)
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
BEGIN
    DELETE FROM openwacht.maintenance m WHERE m.ends_at <= now();
    DELETE FROM openwacht.maintenance_window_done x WHERE x.until <= now();
    RETURN QUERY
        SELECT m.check_id, NULL::uuid, NULL::uuid, m.ends_at FROM openwacht.maintenance m WHERE m.check_id IS NOT NULL
        UNION ALL
        SELECT c.id, NULL::uuid, NULL::uuid, m.ends_at FROM openwacht.maintenance m JOIN openwacht.checks c ON c.device_id = m.device_id
        UNION ALL
        SELECT NULL::uuid, a.id, NULL::uuid, m.ends_at FROM openwacht.maintenance m JOIN openwacht.agents a ON a.device_id = m.device_id
        UNION ALL
        SELECT NULL::uuid, NULL::uuid, s.id, m.ends_at FROM openwacht.maintenance m JOIN openwacht.snmp_sources s ON s.device_id = m.device_id;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.snmp_trap_states_json(p_source uuid)
 RETURNS jsonb
 LANGUAGE sql
 STABLE
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT coalesce(jsonb_agg(jsonb_build_object(
               'regel', t.rule_id, 'name', t.rule_name, 'instanz', t.instance, 'status', t.status,
               'meldung', t.message, 'bestaetigt', t.authentic, 'seit', t.since, 'zuletzt', t.last_at,
               'anzahl', t.hits, 'bis', t.expires_at,
               'kennfarbe', openwacht.kennfarbe_json(openwacht.trap_rule_kennfarbe(t.rule_id)))
             ORDER BY t.rule_name, t.instance), '[]'::jsonb)
      FROM (SELECT * FROM openwacht.snmp_trap_state x
             WHERE x.source_id = p_source AND (x.expires_at IS NULL OR x.expires_at > now())
             ORDER BY x.rule_name, x.instance) t
$function$;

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
     ORDER BY ch.id, c.id
$function$;

CREATE OR REPLACE FUNCTION openwacht.alarm_check_sources()
 RETURNS TABLE(check_id uuid, name text, status text, message text, fails integer, fail_threshold integer)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT c.id, openwacht.check_label(d.name, c.name), c.status, coalesce(c.message, ''), c.fails, c.fail_threshold
      FROM openwacht.checks c
      LEFT JOIN openwacht.devices d ON d.id = c.device_id
     WHERE c.enabled AND c.status IS NOT NULL AND c.status <> 'ok'
     ORDER BY c.id
$function$;

CREATE OR REPLACE FUNCTION openwacht.collector_jobs(p_agent uuid, p_serial text, p_gap_s double precision)
 RETURNS TABLE(id uuid, tenant_id uuid, version text, host text, port integer, secret_enc bytea, revision integer, interval_s integer, due boolean, last_try_s double precision, nets jsonb)
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
#variable_conflict use_column
DECLARE
    v_nets jsonb;
BEGIN
    UPDATE openwacht.agents a
       SET collector_since = CASE WHEN a.collector_seen_at IS NULL OR a.collector_seen_at < now() - make_interval(secs => p_gap_s)
                                  THEN now() ELSE a.collector_since END,
           collector_seen_at = now()
     WHERE a.id = p_agent AND a.revoked_at IS NULL AND p_serial IN (a.cert_serial, a.cert_serial_prev)
       AND jsonb_typeof(a.snapshot -> 'sammler' -> 'netze') = 'array'
    RETURNING a.snapshot -> 'sammler' -> 'netze' INTO v_nets;
    IF NOT FOUND THEN
        RETURN;
    END IF;
    RETURN QUERY
    SELECT s.id, s.tenant_id, s.version, s.host, s.port, s.secret_enc, s.revision, s.interval_s,
           coalesce(s.poll_requested_at > coalesce(s.last_try, '-infinity'::timestamptz), false),
           extract(epoch FROM now() - s.last_try)::double precision, v_nets
      FROM openwacht.snmp_sources s
     WHERE s.collector_id = p_agent AND s.enabled
     ORDER BY s.id;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.agent_sensor_jobs(p_agent uuid, p_serial text)
 RETURNS TABLE(id uuid, kind text, target jsonb, revision integer, interval_s integer, due boolean)
 LANGUAGE sql
 STABLE SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
    SELECT c.id, c.kind, c.target, c.revision, c.interval_s,
           c.next_run <= now()
      FROM openwacht.checks c
      JOIN openwacht.agents a ON a.device_id = c.device_id AND a.tenant_id = c.tenant_id
     WHERE a.id = p_agent AND a.revoked_at IS NULL AND p_serial IN (a.cert_serial, a.cert_serial_prev)
       AND c.enabled AND openwacht.is_agent_kind(c.kind)
     ORDER BY c.id
$function$;

-- Messwerte eines SNMP-Geräts: 32 MiB statt 512 KiB, damit beliebig viele
-- eigene OIDs, Spalten und Schnittstellen passen.
ALTER TABLE openwacht.snmp_sources DROP CONSTRAINT snmp_sources_snapshot_check;
ALTER TABLE openwacht.snmp_sources ADD CONSTRAINT snmp_sources_snapshot_check
    CHECK (jsonb_typeof(snapshot) = 'object' AND octet_length(snapshot::text) <= 33554432);
