-- SPDX-License-Identifier: AGPL-3.0-only

-- 0085: Die Adresse gehört zum Gerät (1.0.22, Wunsch des Betreibers).
--
-- Bisher hatten Gerät (devices.address, nur Vorschlag) und Abfrage
-- (snmp_sources.host) je eine eigene Adresse; änderte man sie an einer Stelle,
-- blieb die andere stehen. Jetzt gilt:
--
--   * Eine Abfrage (SNMP, Proxmox, vCenter, FRITZ!Box, NetApp, XenServer,
--     Citrix) schreibt ihre Adresse ins Gerät, beim Anlegen und Ändern
--     (Trigger). Das Gerät zeigt so immer die Adresse, unter der es abgefragt
--     wird.
--   * Ändert jemand die Adresse am Gerät, ziehen Abfragen und Sensoren mit, die
--     bisher dieselbe Adresse hatten (device_set_address; die Zugangsdaten
--     verschlüsselt die Zentrale dafür neu, weil die Adresse in deren
--     Zusatzdaten steht). Abfragen gehören Admins: Hat das Gerät welche, darf
--     nur ein Admin die Adresse ändern.
--
-- Bestand: Hat ein Gerät Abfragen mit genau einer Adresse, übernimmt das Gerät
-- diese (sie ist die, unter der es tatsächlich überwacht wird). Geräte mit
-- Abfragen unter verschiedenen Adressen bleiben, wie sie sind.

-- Bestand angleichen
UPDATE openwacht.devices d
   SET address = x.host
  FROM (SELECT s.device_id, min(s.host) AS host
          FROM openwacht.snmp_sources s
         GROUP BY s.device_id
        HAVING count(DISTINCT s.host) = 1) x
 WHERE d.id = x.device_id
   AND d.address IS DISTINCT FROM x.host
   AND char_length(x.host) BETWEEN 1 AND 253 AND x.host ~ '^[A-Za-z0-9.:-]+$';

-- Abfrage → Gerät
CREATE FUNCTION openwacht.snmp_sources_address_to_device() RETURNS trigger
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
BEGIN
    IF char_length(NEW.host) BETWEEN 1 AND 253 AND NEW.host ~ '^[A-Za-z0-9.:-]+$' THEN
        UPDATE openwacht.devices d SET address = NEW.host
         WHERE d.id = NEW.device_id AND d.address IS DISTINCT FROM NEW.host;
    END IF;
    RETURN NULL;
END
$$;
REVOKE ALL ON FUNCTION openwacht.snmp_sources_address_to_device() FROM PUBLIC;
CREATE TRIGGER snmp_sources_address_to_device AFTER INSERT OR UPDATE OF host ON openwacht.snmp_sources
    FOR EACH ROW EXECUTE FUNCTION openwacht.snmp_sources_address_to_device();

-- Abfragen eines Geräts, die seiner bisherigen Adresse folgen, zum
-- Neuverschlüsseln. Sichtbar wie das Gerät; sperrt Gerät und Abfragen.
CREATE FUNCTION openwacht.device_address_sources(p_device uuid)
    RETURNS TABLE (id uuid, tenant_id uuid, version text, host text, port integer, ca_pem text,
                   secret_enc bytea, trap_secret_enc bytea, collector_id uuid)
    LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
DECLARE
    v_tenant uuid;
    v_addr   text;
BEGIN
    IF openwacht.current_user_id() IS NULL THEN
        RAISE EXCEPTION 'keine Berechtigung' USING ERRCODE = '42501';
    END IF;
    SELECT d.tenant_id, d.address INTO v_tenant, v_addr FROM openwacht.devices d WHERE d.id = p_device FOR UPDATE;
    IF NOT FOUND OR v_tenant NOT IN (SELECT openwacht.visible_tenants()) THEN
        RAISE EXCEPTION 'Gerät nicht gefunden' USING ERRCODE = 'P0002';
    END IF;
    IF v_tenant NOT IN (SELECT openwacht.operator_tenants()) THEN
        RAISE EXCEPTION 'keine Berechtigung' USING ERRCODE = '42501';
    END IF;
    RETURN QUERY
        SELECT s.id, s.tenant_id, s.version, s.host, s.port, s.ca_pem, s.secret_enc, s.trap_secret_enc, s.collector_id
          FROM openwacht.snmp_sources s
         WHERE s.device_id = p_device AND v_addr IS NOT NULL AND s.host = v_addr
         ORDER BY s.id FOR UPDATE;
END
$$;
REVOKE ALL ON FUNCTION openwacht.device_address_sources(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.device_address_sources(uuid) TO openwacht_app;

-- Neue Adresse für die folgenden Abfragen, mit neu verschlüsselten
-- Zugangsdaten (in derselben Reihenfolge wie p_sources). Nur Admins; die
-- Liste muss genau die Abfragen enthalten, die der alten Adresse folgen.
CREATE FUNCTION openwacht.device_set_address(p_device uuid, p_old text, p_new text, p_sources uuid[],
                                             p_secrets bytea[], p_trap_secrets bytea[])
    RETURNS integer
    LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
DECLARE
    v_tenant uuid;
    v_addr   text;
    v_expect uuid[];
    v_n      integer;
BEGIN
    IF openwacht.current_user_id() IS NULL THEN
        RAISE EXCEPTION 'keine Berechtigung' USING ERRCODE = '42501';
    END IF;
    IF NOT (char_length(p_new) BETWEEN 1 AND 253 AND p_new ~ '^[A-Za-z0-9.:-]+$') THEN
        RAISE EXCEPTION 'Ungültige Adresse.' USING ERRCODE = '23514';
    END IF;
    SELECT d.tenant_id, d.address INTO v_tenant, v_addr FROM openwacht.devices d WHERE d.id = p_device FOR UPDATE;
    IF NOT FOUND OR v_tenant NOT IN (SELECT openwacht.visible_tenants()) THEN
        RAISE EXCEPTION 'Gerät nicht gefunden' USING ERRCODE = 'P0002';
    END IF;
    IF v_tenant NOT IN (SELECT openwacht.admin_tenants()) THEN
        RAISE EXCEPTION 'keine Berechtigung' USING ERRCODE = '42501';
    END IF;
    SELECT coalesce(array_agg(s.id ORDER BY s.id), '{}') INTO v_expect
      FROM openwacht.snmp_sources s WHERE s.device_id = p_device AND s.host = p_old;
    IF v_addr IS DISTINCT FROM p_old OR v_expect IS DISTINCT FROM coalesce(p_sources, '{}')
       OR coalesce(cardinality(p_secrets), 0) <> cardinality(v_expect)
       OR coalesce(cardinality(p_trap_secrets), 0) <> cardinality(v_expect) THEN
        RAISE EXCEPTION 'Gerät oder Abfragen wurden gerade geändert. Bitte erneut versuchen.' USING ERRCODE = '40001';
    END IF;
    UPDATE openwacht.snmp_sources s
       SET host = p_new, secret_enc = x.sec, trap_secret_enc = x.trap
      FROM unnest(p_sources, p_secrets, p_trap_secrets) AS x (id, sec, trap)
     WHERE s.id = x.id;
    GET DIAGNOSTICS v_n = ROW_COUNT;
    UPDATE openwacht.devices SET address = p_new WHERE id = p_device;
    RETURN v_n;
END
$$;
REVOKE ALL ON FUNCTION openwacht.device_set_address(uuid, text, text, uuid[], bytea[], bytea[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.device_set_address(uuid, text, text, uuid[], bytea[], bytea[]) TO openwacht_app;
