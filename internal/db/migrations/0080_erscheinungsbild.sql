-- SPDX-License-Identifier: AGPL-3.0-only
--
-- 1.0.18: Erscheinungsbild wie in den anderen Programmen der Familie (Modul
-- erscheinungsbild, wie OpenPforte 0.19.0).
--
-- Erscheinungsbild: Vorgabe der Installation (tenant_id NULL, nur Betreiber)
-- und je Mandant (nur Admins). Jede Speicherung ist eine Version mit
-- Audit-Eintrag; je Ebene bleiben die letzten zehn zum Zurückholen. Die
-- Daten (ohne Logo-Bytes) stehen als JSON wie in erscheinungsbild.json; Logos
-- sind schon geprüft und neu geschrieben (Modul erscheinungsbild).

CREATE TABLE openwacht.brand_versions (
    id uuid DEFAULT gen_random_uuid() NOT NULL PRIMARY KEY,
    tenant_id uuid REFERENCES openwacht.tenants (id) ON DELETE CASCADE,
    version integer NOT NULL,
    data jsonb NOT NULL,
    logo bytea,
    logo_dark bytea,
    -- weitere Dateien (Schriften, Favicon, Bild der Anmeldeseite): Name → Bytes (Base64)
    dateien jsonb DEFAULT '{}' NOT NULL,
    derivation integer NOT NULL,
    action text NOT NULL,
    restored_from integer,
    created_by uuid REFERENCES openwacht.users (id) ON DELETE SET NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT brand_versions_data_check CHECK (jsonb_typeof(data) = 'object' AND octet_length(data::text) <= 32768),
    CONSTRAINT brand_versions_dateien_check CHECK (jsonb_typeof(dateien) = 'object' AND octet_length(dateien::text) <= 4194304),
    CONSTRAINT brand_versions_logo_check CHECK (coalesce(octet_length(logo), 0) <= 524288 AND coalesce(octet_length(logo_dark), 0) <= 524288),
    CONSTRAINT brand_versions_action_check CHECK (action IN ('gespeichert', 'eingespielt', 'zurueckgeholt', 'zurueckgesetzt'))
);
CREATE UNIQUE INDEX brand_versions_scope ON openwacht.brand_versions
    (coalesce(tenant_id, '00000000-0000-0000-0000-000000000000'::uuid), version);

ALTER TABLE openwacht.brand_versions ENABLE ROW LEVEL SECURITY;
CREATE POLICY brand_versions_select ON openwacht.brand_versions FOR SELECT TO openwacht_app
    USING ((tenant_id IS NULL AND openwacht.is_platform_operator()) OR tenant_id IN (SELECT openwacht.admin_tenants()));
GRANT SELECT (id, tenant_id, version, data, derivation, action, restored_from, created_by, created_at)
    ON openwacht.brand_versions TO openwacht_app;

-- Darf die aktuelle Person die Ebene ändern? Installation: Betreiber;
-- Mandant: Admin des Mandanten.
CREATE FUNCTION openwacht.brand_may_edit(p_tenant uuid) RETURNS boolean
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'pg_catalog', 'openwacht'
    AS $$
    SELECT CASE WHEN p_tenant IS NULL THEN openwacht.is_platform_operator()
                ELSE p_tenant IN (SELECT openwacht.admin_tenants()) END
$$;
REVOKE ALL ON FUNCTION openwacht.brand_may_edit(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.brand_may_edit(uuid) TO openwacht_app;

-- Speichern: neue Version, ältere als die letzten zehn fallen weg.
CREATE FUNCTION openwacht.brand_save(p_tenant uuid, p_data jsonb, p_logo bytea, p_logo_dark bytea, p_dateien jsonb, p_derivation integer,
        p_action text, p_from integer) RETURNS integer
    LANGUAGE plpgsql SECURITY DEFINER
    SET search_path TO 'pg_catalog', 'openwacht'
    AS $$
DECLARE
    v integer;
    k uuid := coalesce(p_tenant, '00000000-0000-0000-0000-000000000000'::uuid);
BEGIN
    IF NOT openwacht.brand_may_edit(p_tenant) THEN
        RAISE EXCEPTION 'keine Berechtigung' USING ERRCODE = '42501';
    END IF;
    IF p_tenant IS NULL THEN
        PERFORM pg_advisory_xact_lock(hashtext('openwacht.brand.installation'));
    ELSE
        PERFORM pg_advisory_xact_lock(hashtext('openwacht.brand.' || p_tenant::text));
    END IF;
    SELECT coalesce(max(version), 0) + 1 INTO v FROM openwacht.brand_versions
     WHERE coalesce(tenant_id, '00000000-0000-0000-0000-000000000000'::uuid) = k;
    INSERT INTO openwacht.brand_versions (tenant_id, version, data, logo, logo_dark, dateien, derivation, action, restored_from, created_by)
    VALUES (p_tenant, v, p_data, p_logo, p_logo_dark, coalesce(p_dateien, '{}'), p_derivation, p_action, p_from, openwacht.current_user_id());
    DELETE FROM openwacht.brand_versions
     WHERE coalesce(tenant_id, '00000000-0000-0000-0000-000000000000'::uuid) = k AND version <= v - 10;
    INSERT INTO openwacht.audit_log (tenant_id, action, details)
    VALUES (p_tenant, 'erscheinungsbild.' || p_action,
        jsonb_build_object('version', v, 'von_version', p_from, 'ableitung', p_derivation,
                           'name', p_data->>'name', 'markenfarbe', p_data->>'markenfarbe',
                           'logo', p_data->'logo'->>'sha256', 'gesperrt', p_data->'gesperrt'));
    RETURN v;
END
$$;
REVOKE ALL ON FUNCTION openwacht.brand_save(uuid, jsonb, bytea, bytea, jsonb, integer, text, integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.brand_save(uuid, jsonb, bytea, bytea, jsonb, integer, text, integer) TO openwacht_app;

-- Eine ältere Version mit Logos (zum Zurückholen und für den Export).
CREATE FUNCTION openwacht.brand_version(p_tenant uuid, p_version integer) RETURNS TABLE(version integer, data jsonb, logo bytea, logo_dark bytea, dateien jsonb)
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'pg_catalog', 'openwacht'
    AS $$
    SELECT b.version, b.data, b.logo, b.logo_dark, b.dateien FROM openwacht.brand_versions b
     WHERE openwacht.brand_may_edit(p_tenant)
       AND coalesce(b.tenant_id, '00000000-0000-0000-0000-000000000000'::uuid) = coalesce(p_tenant, '00000000-0000-0000-0000-000000000000'::uuid)
       AND (p_version IS NULL OR b.version = p_version)
     ORDER BY b.version DESC LIMIT 1
$$;
REVOKE ALL ON FUNCTION openwacht.brand_version(uuid, integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.brand_version(uuid, integer) TO openwacht_app;

CREATE FUNCTION openwacht.brand_history(p_tenant uuid) RETURNS TABLE(version integer, action text, restored_from integer, by_name text, created_at timestamp with time zone)
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'pg_catalog', 'openwacht'
    AS $$
    SELECT b.version, b.action, b.restored_from, coalesce(u.display_name, ''), b.created_at
      FROM openwacht.brand_versions b LEFT JOIN openwacht.users u ON u.id = b.created_by
     WHERE openwacht.brand_may_edit(p_tenant)
       AND coalesce(b.tenant_id, '00000000-0000-0000-0000-000000000000'::uuid) = coalesce(p_tenant, '00000000-0000-0000-0000-000000000000'::uuid)
     ORDER BY b.version DESC LIMIT 10
$$;
REVOKE ALL ON FUNCTION openwacht.brand_history(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.brand_history(uuid) TO openwacht_app;

-- Kette für die Anzeige: Installation (Ebene 0), dann die Mandanten von der
-- Wurzel bis zum gefragten, je mit der neuesten Version. Ohne Mandant nur die
-- Installation (öffentlich: Anmeldeseite). Mit Mandant nur, wenn die Person
-- ihn sieht, oder ohne angemeldete Person (Hintergrund der Zentrale, Mails;
-- die Zentrale fragt dort nur Mandanten ab, die sie selbst bestimmt).
CREATE FUNCTION openwacht.brand_chain(p_tenant uuid) RETURNS TABLE(level integer, origin text, data jsonb, logo bytea, logo_dark bytea, dateien jsonb)
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'pg_catalog', 'openwacht'
    AS $$
    (SELECT 0, 'installation', b.data, b.logo, b.logo_dark, b.dateien
       FROM openwacht.brand_versions b WHERE b.tenant_id IS NULL
      ORDER BY b.version DESC LIMIT 1)
    UNION ALL
    (SELECT 1000 - c.depth, c.ancestor::text, b.data, b.logo, b.logo_dark, b.dateien
       FROM openwacht.tenant_closure c
       JOIN LATERAL (SELECT x.data, x.logo, x.logo_dark, x.dateien FROM openwacht.brand_versions x WHERE x.tenant_id = c.ancestor
                      ORDER BY x.version DESC LIMIT 1) b ON true
      WHERE p_tenant IS NOT NULL AND c.descendant = p_tenant
        AND (openwacht.current_user_id() IS NULL OR p_tenant IN (SELECT openwacht.visible_tenants())))
    ORDER BY 1
$$;
REVOKE ALL ON FUNCTION openwacht.brand_chain(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.brand_chain(uuid) TO openwacht_app;

-- Stempel der Kette (nur die Kennungen der jeweils neuesten Versionen): Der
-- Server hält das zusammengeführte Erscheinungsbild im Speicher und lädt die
-- Kette mit allen Dateien nur, wenn sich der Stempel ändert.
CREATE FUNCTION openwacht.brand_stamp(p_tenant uuid) RETURNS text
    LANGUAGE sql STABLE SECURITY DEFINER
    SET search_path TO 'pg_catalog', 'openwacht'
    AS $$
    SELECT coalesce(string_agg(k.id::text, ',' ORDER BY k.lvl), '')
      FROM ((SELECT 0 AS lvl, b.id FROM openwacht.brand_versions b WHERE b.tenant_id IS NULL
              ORDER BY b.version DESC LIMIT 1)
            UNION ALL
            (SELECT 1000 - c.depth, b.id
               FROM openwacht.tenant_closure c
               JOIN LATERAL (SELECT x.id FROM openwacht.brand_versions x WHERE x.tenant_id = c.ancestor
                              ORDER BY x.version DESC LIMIT 1) b ON true
              WHERE p_tenant IS NOT NULL AND c.descendant = p_tenant
                AND (openwacht.current_user_id() IS NULL OR p_tenant IN (SELECT openwacht.visible_tenants())))) k
$$;
REVOKE ALL ON FUNCTION openwacht.brand_stamp(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.brand_stamp(uuid) TO openwacht_app;
