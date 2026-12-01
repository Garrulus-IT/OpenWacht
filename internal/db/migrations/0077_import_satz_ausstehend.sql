-- SPDX-License-Identifier: AGPL-3.0-only

-- 1.0.17: Vorlagensätze im Geräte-Import. Einträge, die nur für bestimmte
-- Modelle gelten, kann der Import noch nicht anlegen: Das neue Gerät hat noch
-- keine SNMP-Abfrage mit Systemdaten. Sie warten hier (vom Import geprüft,
-- Ziel schon mit Adresse) und werden nach der ersten erfolgreichen Abfrage
-- angelegt, soweit das Modell passt; danach ist die Zeile weg.

CREATE TABLE openwacht.pending_set_sensors (
    device_id  uuid PRIMARY KEY REFERENCES openwacht.devices (id) ON DELETE CASCADE,
    tenant_id  uuid NOT NULL REFERENCES openwacht.tenants (id) ON DELETE CASCADE,
    origin     text NOT NULL CHECK (char_length(origin) BETWEEN 1 AND 100 AND origin !~ '[[:cntrl:]]'),
    items      jsonb NOT NULL CHECK (jsonb_typeof(items) = 'array' AND octet_length(items::text) <= 262144),
    created_by uuid,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE FUNCTION openwacht.pending_set_sensors_before_insert() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM openwacht.devices d WHERE d.id = NEW.device_id AND d.tenant_id = NEW.tenant_id) THEN
        RAISE EXCEPTION 'Gerät und Mandant passen nicht zusammen.' USING ERRCODE = '23514';
    END IF;
    NEW.created_by := openwacht.current_user_id();
    NEW.created_at := now();
    RETURN NEW;
END
$$;
REVOKE ALL ON FUNCTION openwacht.pending_set_sensors_before_insert() FROM PUBLIC;
CREATE TRIGGER pending_set_sensors_before_insert BEFORE INSERT ON openwacht.pending_set_sensors
    FOR EACH ROW EXECUTE FUNCTION openwacht.pending_set_sensors_before_insert();

ALTER TABLE openwacht.pending_set_sensors ENABLE ROW LEVEL SECURITY;
REVOKE ALL ON openwacht.pending_set_sensors FROM PUBLIC;
GRANT SELECT, INSERT (device_id, tenant_id, origin, items), DELETE ON openwacht.pending_set_sensors TO openwacht_app;
CREATE POLICY pending_set_sensors_select ON openwacht.pending_set_sensors FOR SELECT TO openwacht_app
    USING (tenant_id IN (SELECT openwacht.visible_tenants()));
CREATE POLICY pending_set_sensors_insert ON openwacht.pending_set_sensors FOR INSERT TO openwacht_app
    WITH CHECK (tenant_id IN (SELECT openwacht.operator_tenants()));
CREATE POLICY pending_set_sensors_delete ON openwacht.pending_set_sensors FOR DELETE TO openwacht_app
    USING (tenant_id IN (SELECT openwacht.operator_tenants()));

-- Nach einer erfolgreichen SNMP-Abfrage: wartende Einträge des Geräts
-- anlegen, deren Modell zur Systembeschreibung oder sysObjectID passt
-- (Teiltext, ohne Groß/klein, wie beim Anwenden). Ohne Systemdaten bleibt
-- alles stehen. Rückgabe: Zahl der angelegten Sensoren.
CREATE FUNCTION openwacht.pending_set_apply(p_source uuid) RETURNS integer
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
        INSERT INTO openwacht.checks (device_id, name, kind, target, interval_s, enabled, origin, kennfarbe_id, fail_threshold)
        VALUES (v_device, e->>'name', e->>'typ', e->'ziel', (e->>'intervall')::integer, true, p.origin,
                CASE WHEN openwacht.kennfarbe_allowed(nullif(e->>'kennfarbe', '')::uuid, p.tenant_id)
                     THEN nullif(e->>'kennfarbe', '')::uuid END,
                nullif((e->>'fehlversuche')::smallint, 0))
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
REVOKE ALL ON FUNCTION openwacht.pending_set_apply(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.pending_set_apply(uuid) TO openwacht_app;
