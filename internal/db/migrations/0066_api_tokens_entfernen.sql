-- SPDX-License-Identifier: AGPL-3.0-only

-- 1.0.16: Widerrufene und abgelaufene API-Tokens endgültig entfernen. Bisher
-- blieben sie in der Liste; widerrufene verschwanden erst mit dem Token-Konto
-- nach 90 Tagen (users_purge), abgelaufene nie. Entfernt wird das Token-Konto,
-- das Token geht mit (ON DELETE CASCADE). Ein gültiges Token muss erst
-- widerrufen werden. Das Audit-Log behält Anlegen, Widerruf und Entfernen.
-- Ergebnis: 'entfernt', 'gueltig' (erst widerrufen) oder 'fehlt'.
CREATE FUNCTION openwacht.api_token_delete(p_id uuid) RETURNS text
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
DECLARE t openwacht.api_tokens;
BEGIN
    SELECT * INTO t FROM openwacht.api_tokens
     WHERE id = p_id AND tenant_id IN (SELECT openwacht.admin_tenants()) FOR UPDATE;
    IF NOT FOUND THEN
        RETURN 'fehlt';
    END IF;
    IF t.revoked_at IS NULL AND t.expires_at > now() THEN
        RETURN 'gueltig';
    END IF;
    DELETE FROM openwacht.users WHERE id = t.user_id AND auth_source = 'token';
    INSERT INTO openwacht.audit_log (tenant_id, actor_user_id, action, details)
    VALUES (t.tenant_id, openwacht.current_user_id(), 'api_token.entfernt',
            jsonb_build_object('name', t.name, 'rolle', t.role, 'widerrufen', t.revoked_at, 'ablauf', t.expires_at));
    RETURN 'entfernt';
END
$$;
REVOKE ALL ON FUNCTION openwacht.api_token_delete(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.api_token_delete(uuid) TO openwacht_app;
