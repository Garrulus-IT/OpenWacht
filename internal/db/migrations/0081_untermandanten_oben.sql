-- SPDX-License-Identifier: AGPL-3.0-only
--
-- 1.0.19: Geräte von Untermandanten beim Obermandanten.
--
-- 1. Gruppe zusätzlich beim übergeordneten Mandanten (Entscheidung,
--    30.11.2026): Ein Gerät bleibt in seinem Mandanten und dort in seiner
--    Gruppe; Rechte und Alarme bleiben dort. Zusätzlich darf es in genau einer
--    Gruppe je übergeordnetem Mandanten stehen (eigene Tabelle). Welche Gruppe
--    gilt, entscheidet die Ansicht: Ansichten ab dem übergeordneten Mandanten
--    zeigen es in dessen Gruppe (einmal, nicht doppelt), Ansichten des
--    Untermandanten in seiner eigenen. Pflegen darf die Verknüpfung, wer die
--    Gruppen des übergeordneten Mandanten pflegt (Operator oder Admin dort).
--
-- 2. „hängt ab von“ über die Mandantengrenze: Ein Gerät darf von einem Gerät
--    eines übergeordneten Mandanten abhängen, nicht umgekehrt und nicht
--    seitwärts. Der Fremdschlüssel über (id, tenant_id) aus 0031 wird durch
--    einen über die ID allein ersetzt (gleicher Name, weil device_move ihn
--    über SET CONSTRAINTS anspricht); die Richtung prüft ein Trigger. Wer nur
--    den Untermandanten sieht, kann eine Abhängigkeit nach oben weder setzen
--    noch lösen und erfährt den Namen des Geräts oben nicht.
--
-- Vorhandene Migrationen bleiben unverändert.

-- ---------------------------------------------------------------------------
-- 1. Gruppe beim übergeordneten Mandanten
-- ---------------------------------------------------------------------------

CREATE TABLE openwacht.device_group_links (
    device_id  uuid NOT NULL REFERENCES openwacht.devices (id) ON DELETE CASCADE,
    -- Mandant der Gruppe (ein übergeordneter Mandant des Geräts)
    tenant_id  uuid NOT NULL,
    group_id   uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    -- höchstens eine Gruppe je übergeordnetem Mandanten
    PRIMARY KEY (device_id, tenant_id),
    FOREIGN KEY (tenant_id, group_id) REFERENCES openwacht.device_groups (tenant_id, id) ON DELETE CASCADE
);
CREATE INDEX device_group_links_group ON openwacht.device_group_links (group_id);
CREATE INDEX device_group_links_tenant ON openwacht.device_group_links (tenant_id);

-- Nur nach oben: Der Mandant der Gruppe muss echt über dem des Geräts liegen.
-- Gerät und Mandant einer Verknüpfung sind unveränderlich, nur die Gruppe
-- darf wechseln (innerhalb desselben Mandanten, Fremdschlüssel).
CREATE FUNCTION openwacht.device_group_links_check() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
DECLARE
    v_tenant uuid;
BEGIN
    IF TG_OP = 'UPDATE' AND (NEW.device_id IS DISTINCT FROM OLD.device_id OR NEW.tenant_id IS DISTINCT FROM OLD.tenant_id) THEN
        RAISE EXCEPTION 'Gerät und Mandant einer Verknüpfung sind unveränderlich.' USING ERRCODE = '23514';
    END IF;
    SELECT d.tenant_id INTO v_tenant FROM openwacht.devices d WHERE d.id = NEW.device_id;
    IF NOT FOUND OR NOT EXISTS (SELECT 1 FROM openwacht.tenant_closure c
                                 WHERE c.ancestor = NEW.tenant_id AND c.descendant = v_tenant AND c.depth > 0) THEN
        RAISE EXCEPTION 'Die Gruppe muss zu einem übergeordneten Mandanten des Geräts gehören.'
            USING ERRCODE = '23514', CONSTRAINT = 'device_group_links_oben';
    END IF;
    IF TG_OP = 'INSERT' THEN
        NEW.created_at := now();
    END IF;
    RETURN NEW;
END
$$;
REVOKE ALL ON FUNCTION openwacht.device_group_links_check() FROM PUBLIC;
CREATE TRIGGER device_group_links_check BEFORE INSERT OR UPDATE ON openwacht.device_group_links
    FOR EACH ROW EXECUTE FUNCTION openwacht.device_group_links_check();

ALTER TABLE openwacht.device_group_links ENABLE ROW LEVEL SECURITY;
GRANT SELECT (device_id, tenant_id, group_id, created_at),
      INSERT (device_id, tenant_id, group_id),
      UPDATE (group_id),
      DELETE
    ON openwacht.device_group_links TO openwacht_app;
-- Lesen: wer die Gruppe sieht (und damit auch das Gerät darunter), auch
-- Wandanzeigen. Wer nur den Untermandanten sieht, erfährt nichts davon.
CREATE POLICY device_group_links_select ON openwacht.device_group_links FOR SELECT TO openwacht_app
    USING (tenant_id IN (SELECT openwacht.visible_tenants()) OR tenant_id IN (SELECT openwacht.display_tenants()));
CREATE POLICY device_group_links_insert ON openwacht.device_group_links FOR INSERT TO openwacht_app
    WITH CHECK (tenant_id IN (SELECT openwacht.operator_tenants()));
CREATE POLICY device_group_links_update ON openwacht.device_group_links FOR UPDATE TO openwacht_app
    USING (tenant_id IN (SELECT openwacht.operator_tenants()))
    WITH CHECK (tenant_id IN (SELECT openwacht.operator_tenants()));
CREATE POLICY device_group_links_delete ON openwacht.device_group_links FOR DELETE TO openwacht_app
    USING (tenant_id IN (SELECT openwacht.operator_tenants()));

-- Zieht ein Gerät in einen anderen Mandanten um (device_move), gelten nur noch
-- Verknüpfungen zu Mandanten, die auch über dem neuen liegen.
CREATE FUNCTION openwacht.device_group_links_after_move() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
BEGIN
    DELETE FROM openwacht.device_group_links l
     WHERE l.device_id = NEW.id
       AND NOT EXISTS (SELECT 1 FROM openwacht.tenant_closure c
                        WHERE c.ancestor = l.tenant_id AND c.descendant = NEW.tenant_id AND c.depth > 0);
    RETURN NULL;
END
$$;
REVOKE ALL ON FUNCTION openwacht.device_group_links_after_move() FROM PUBLIC;
CREATE TRIGGER device_group_links_after_move AFTER UPDATE OF tenant_id ON openwacht.devices
    FOR EACH ROW WHEN (NEW.tenant_id IS DISTINCT FROM OLD.tenant_id)
    EXECUTE FUNCTION openwacht.device_group_links_after_move();

-- ---------------------------------------------------------------------------
-- 2. „hängt ab von“ über die Mandantengrenze
-- ---------------------------------------------------------------------------

ALTER TABLE openwacht.devices DROP CONSTRAINT devices_parent_fk;
ALTER TABLE openwacht.devices ADD CONSTRAINT devices_parent_fk FOREIGN KEY (parent_id)
    REFERENCES openwacht.devices (id) ON DELETE SET NULL DEFERRABLE INITIALLY IMMEDIATE;

-- Richtung und Sichtbarkeit. Ohne Benutzerkontext (Eigentümer, Hintergrund)
-- gilt nur die Richtung.
CREATE FUNCTION openwacht.devices_parent_tenant() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
DECLARE
    v_user   uuid := openwacht.current_user_id();
    v_parent uuid;
    v_old    uuid;
BEGIN
    IF TG_OP = 'UPDATE' AND NEW.parent_id IS NOT DISTINCT FROM OLD.parent_id
       AND NEW.tenant_id IS NOT DISTINCT FROM OLD.tenant_id THEN
        RETURN NEW;
    END IF;
    -- Eine Abhängigkeit nach oben löst oder ändert nur, wer das Gerät oben sieht.
    IF TG_OP = 'UPDATE' AND OLD.parent_id IS NOT NULL AND NEW.parent_id IS DISTINCT FROM OLD.parent_id
       AND v_user IS NOT NULL AND NOT openwacht.moving() THEN
        SELECT d.tenant_id INTO v_old FROM openwacht.devices d WHERE d.id = OLD.parent_id;
        IF FOUND AND v_old <> OLD.tenant_id AND v_old NOT IN (SELECT openwacht.visible_tenants()) THEN
            RAISE EXCEPTION 'Diese Abhängigkeit hat ein übergeordneter Mandant gesetzt; ändern kann sie nur, wer dessen Geräte sieht.'
                USING ERRCODE = '42501';
        END IF;
    END IF;
    IF NEW.parent_id IS NULL THEN
        RETURN NEW;
    END IF;
    SELECT d.tenant_id INTO v_parent FROM openwacht.devices d WHERE d.id = NEW.parent_id;
    IF NOT FOUND OR v_parent = NEW.tenant_id THEN
        RETURN NEW; -- fehlt es, meldet sich der Fremdschlüssel
    END IF;
    IF NOT EXISTS (SELECT 1 FROM openwacht.tenant_closure c
                    WHERE c.ancestor = v_parent AND c.descendant = NEW.tenant_id AND c.depth > 0) THEN
        RAISE EXCEPTION 'Ein Gerät kann nur von einem Gerät im eigenen oder in einem übergeordneten Mandanten abhängen.'
            USING ERRCODE = '23514', CONSTRAINT = 'devices_parent_tenant';
    END IF;
    IF v_user IS NOT NULL AND v_parent NOT IN (SELECT openwacht.visible_tenants()) THEN
        RAISE EXCEPTION 'Elterngerät nicht gefunden.' USING ERRCODE = '23514', CONSTRAINT = 'devices_parent_tenant';
    END IF;
    RETURN NEW;
END
$$;
REVOKE ALL ON FUNCTION openwacht.devices_parent_tenant() FROM PUBLIC;
CREATE TRIGGER devices_parent_tenant BEFORE INSERT OR UPDATE OF parent_id, tenant_id ON openwacht.devices
    FOR EACH ROW EXECUTE FUNCTION openwacht.devices_parent_tenant();

-- Hinweis N2 (Alarme ruhen seit 7 Tagen): Liegt das ausgefallene Gerät in
-- einem anderen Mandanten als die Geräte darunter, bleibt sein Name leer. Die
-- Zentrale setzt dann „ein Gerät des übergeordneten Mandanten“ ein; wer das
-- Gerät sieht, bekommt den Namen über die eigene Sicht nachgereicht.
CREATE OR REPLACE FUNCTION openwacht.dependency_suppression()
    RETURNS TABLE (tenant_id uuid, blocker_id uuid, blocker_name text, since timestamptz, devices bigint, names text[])
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    SELECT d.tenant_id, b.blocker_id, CASE WHEN bd.tenant_id = d.tenant_id THEN bd.name END,
           openwacht.device_down_since(b.blocker_id), count(*),
           (array_agg(d.name ORDER BY lower(d.name), d.id))[1:20]
      FROM openwacht.devices_blocked() b
      JOIN openwacht.devices d ON d.id = b.device_id
      JOIN openwacht.devices bd ON bd.id = b.blocker_id
     GROUP BY d.tenant_id, b.blocker_id, bd.name, bd.tenant_id
$$;
