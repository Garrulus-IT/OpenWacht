-- SPDX-License-Identifier: AGPL-3.0-only

-- Anleitung: eine Adresse an Sensor und Vorlage, die sagt, was bei einem Alarm
-- zu tun ist (Seite in einem Wiki, Wartungsvertrag, Handbuch). Sie steht am
-- Alarm und in der Alarm-Mail. OpenWacht ruft sie nie auf.

-- Nur http und https, ohne Zugangsdaten, Leer- und Steuerzeichen: Die Adresse
-- wird zum Anklicken angeboten.
CREATE FUNCTION openwacht.valid_anleitung(p text) RETURNS boolean
    LANGUAGE sql IMMUTABLE PARALLEL SAFE SET search_path = pg_catalog AS $$
    SELECT char_length(p) <= 500 AND p ~ '^https?://[^/?#@[:space:][:cntrl:]\\"<>]+([/?#][^[:space:][:cntrl:]\\"<>]*)?$'
$$;

ALTER TABLE openwacht.checks ADD COLUMN anleitung text CHECK (openwacht.valid_anleitung(anleitung));
GRANT SELECT (anleitung), INSERT (anleitung), UPDATE (anleitung) ON openwacht.checks TO openwacht_app;

ALTER TABLE openwacht.sensor_templates ADD COLUMN anleitung text CHECK (openwacht.valid_anleitung(anleitung));
GRANT INSERT (anleitung), UPDATE (anleitung) ON openwacht.sensor_templates TO openwacht_app;

-- Für den Alarmdurchlauf ohne Benutzerkontext, wie alert_sources (0024).
CREATE FUNCTION openwacht.alert_anleitungen(p_checks uuid[]) RETURNS TABLE (check_id uuid, anleitung text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    SELECT c.id, c.anleitung FROM openwacht.checks c
     WHERE c.id = ANY (p_checks) AND c.anleitung IS NOT NULL AND openwacht.current_user_id() IS NULL
$$;
REVOKE ALL ON FUNCTION openwacht.alert_anleitungen(uuid[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.alert_anleitungen(uuid[]) TO openwacht_app;

-- Einträge eigener Vorlagensätze dürfen „anleitung“ tragen (sonst wie 0070).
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
                      + (CASE WHEN x ? 'fehlversuche' THEN 1 ELSE 0 END) + (CASE WHEN x ? 'modelle' THEN 1 ELSE 0 END)
                      + (CASE WHEN x ? 'anleitung' THEN 1 ELSE 0 END)
               OR (x ? 'anleitung' AND (jsonb_typeof(x->'anleitung') <> 'string' OR NOT openwacht.valid_anleitung(x->>'anleitung')))
               OR (x ? 'fehlversuche' AND (jsonb_typeof(x->'fehlversuche') <> 'number'
                   OR (x->>'fehlversuche') !~ '^[0-9]{1,2}$' OR (x->>'fehlversuche')::integer NOT BETWEEN 1 AND 10))
               OR (x ? 'modelle' AND (jsonb_typeof(x->'modelle') <> 'array' OR jsonb_array_length(x->'modelle') = 0
                   OR EXISTS (SELECT 1 FROM jsonb_array_elements(x->'modelle') AS m(v)
                               WHERE jsonb_typeof(v) <> 'string' OR char_length(v #>> '{}') NOT BETWEEN 1 AND 60
                                  OR (v #>> '{}') ~ '[[:cntrl:]]')))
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

-- Beim Import wartende Einträge geben die Anleitung weiter (sonst wie 0077).
CREATE OR REPLACE FUNCTION openwacht.pending_set_apply(p_source uuid) RETURNS integer
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
DECLARE
    v_device uuid;
    v_system text;
    p        openwacht.pending_set_sensors;
    e        jsonb;
    v_ok     boolean;
    v_id     uuid;
    v_ids    uuid[] := '{}';
    v_skip   integer := 0;
BEGIN
    SELECT s.device_id, lower(btrim(concat_ws(' ', s.snapshot->'system'->>'beschreibung', s.snapshot->'system'->>'objekt_id')))
      INTO v_device, v_system
      FROM openwacht.snmp_sources s
     WHERE s.id = p_source AND s.last_error IS NULL AND s.last_ok IS NOT NULL;
    IF v_device IS NULL OR coalesce(v_system, '') = '' THEN
        RETURN 0;
    END IF;
    SELECT * INTO p FROM openwacht.pending_set_sensors WHERE device_id = v_device FOR UPDATE SKIP LOCKED;
    IF NOT FOUND THEN
        RETURN 0;
    END IF;
    FOR e IN SELECT x FROM jsonb_array_elements(p.items) AS x LOOP
        SELECT coalesce(bool_or(btrim(m) <> '' AND position(lower(btrim(m)) IN v_system) > 0), false)
          INTO v_ok FROM jsonb_array_elements_text(coalesce(e->'modelle', '[]'::jsonb)) AS m;
        IF jsonb_array_length(coalesce(e->'modelle', '[]'::jsonb)) = 0 THEN
            v_ok := true;
        END IF;
        IF NOT v_ok THEN
            v_skip := v_skip + 1;
            CONTINUE;
        END IF;
        v_id := NULL;
        INSERT INTO openwacht.checks (device_id, name, kind, target, interval_s, enabled, origin, kennfarbe_id, fail_threshold,
                                      anleitung)
        VALUES (v_device, e->>'name', e->>'typ', e->'ziel', (e->>'intervall')::integer, true, p.origin,
                CASE WHEN openwacht.kennfarbe_allowed(nullif(e->>'kennfarbe', '')::uuid, p.tenant_id)
                     THEN nullif(e->>'kennfarbe', '')::uuid END,
                nullif((e->>'fehlversuche')::smallint, 0), nullif(e->>'anleitung', ''))
        ON CONFLICT DO NOTHING RETURNING id INTO v_id;
        IF v_id IS NULL THEN
            v_skip := v_skip + 1;
        ELSE
            v_ids := v_ids || v_id;
        END IF;
    END LOOP;
    DELETE FROM openwacht.pending_set_sensors WHERE device_id = v_device;
    INSERT INTO openwacht.audit_log (tenant_id, actor_user_id, action, details)
    VALUES (p.tenant_id, p.created_by, 'vorlage.angewandt',
            jsonb_build_object('vorlage', p.origin, 'anzahl', cardinality(v_ids), 'checks', to_jsonb(v_ids[1:100]),
                               'uebersprungen', v_skip, 'nach_import', true));
    RETURN cardinality(v_ids);
END
$$;
