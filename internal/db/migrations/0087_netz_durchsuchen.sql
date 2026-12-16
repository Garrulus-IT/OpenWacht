-- SPDX-License-Identifier: AGPL-3.0-only

-- 0087: Netz durchsuchen (1.0.22).
--
-- Ein Admin gibt einen Bereich an (z. B. 10.64.0.0/24); die Zentrale fragt
-- jede Adresse per Ping und, mit einem Zugangsprofil, per SNMP nach den
-- Systemdaten. Das Ergebnis liegt nur im Speicher der Zentrale, nie in der
-- Datenbank. Für SNMP braucht die Suche die Zugangsdaten eines Profils ohne
-- Gerät: Profil im Mandanten der Suche oder darüber, Admin beider Mandanten
-- (wie snmp_profile_secret aus 0034, dort für ein Gerät).

CREATE FUNCTION openwacht.snmp_profile_secret_for_tenant(p_profile uuid, p_tenant uuid)
    RETURNS TABLE (id uuid, tenant_id uuid, version text, v3_auth text, v3_priv text, secret_enc bytea)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    SELECT p.id, p.tenant_id, p.version, p.v3_auth, p.v3_priv, p.secret_enc
      FROM openwacht.snmp_profiles p
      JOIN openwacht.tenant_closure c ON c.ancestor = p.tenant_id AND c.descendant = p_tenant
     WHERE p.id = p_profile
       AND p.tenant_id IN (SELECT openwacht.admin_tenants())
       AND p_tenant IN (SELECT openwacht.admin_tenants())
$$;
REVOKE ALL ON FUNCTION openwacht.snmp_profile_secret_for_tenant(uuid, uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.snmp_profile_secret_for_tenant(uuid, uuid) TO openwacht_app;
