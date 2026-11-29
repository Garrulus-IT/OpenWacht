-- SPDX-License-Identifier: AGPL-3.0-only
--
-- 1.0.15: Die kontoweite Bremse für den zweiten Faktor (0057) hält auch
-- gleichzeitigen Codes stand. Bisher fragte die Zentrale die Sperre vor der
-- Prüfung ab und zählte den falschen Code erst danach; viele gleichzeitig
-- geschickte Codes kamen so alle an der Sperre vorbei. Jetzt bucht
-- auth_mfa_try jeden Versuch vor der Prüfung, in einem Schritt mit
-- Zeilensperre: Höchstens zehn Codes je 15 Minuten werden geprüft, der elfte
-- beginnt die Sperre. Eine erfolgreiche Anmeldung setzt den Zähler wie bisher
-- zurück (auth_login_succeeded).

-- Versuch buchen; true = Code darf geprüft werden.
CREATE FUNCTION openwacht.auth_mfa_try(p_user uuid) RETURNS boolean
    LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
DECLARE
    v_n      integer;
    v_tenant uuid;
BEGIN
    UPDATE openwacht.users
       SET mfa_failures = CASE WHEN mfa_window > now() - interval '15 minutes' THEN mfa_failures + 1 ELSE 1 END,
           mfa_window   = CASE WHEN mfa_window > now() - interval '15 minutes' THEN mfa_window ELSE now() END
     WHERE id = p_user AND (mfa_locked_until IS NULL OR mfa_locked_until <= now())
    RETURNING mfa_failures, tenant_id INTO v_n, v_tenant;
    IF NOT FOUND THEN
        RETURN false;  -- gesperrt (oder unbekannt)
    END IF;
    IF v_n <= 10 THEN
        RETURN true;
    END IF;
    UPDATE openwacht.users SET mfa_locked_until = now() + interval '15 minutes', mfa_failures = 0, mfa_window = NULL
     WHERE id = p_user;
    INSERT INTO openwacht.audit_log (tenant_id, action, details)
    VALUES (v_tenant, 'zweifaktor.gesperrt', jsonb_build_object('benutzer', p_user, 'minuten', 15));
    PERFORM openwacht.auth_notice_add(p_user, 'zweifaktor_gesperrt');
    RETURN false;
END
$$;
REVOKE ALL ON FUNCTION openwacht.auth_mfa_try(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.auth_mfa_try(uuid) TO openwacht_app;

-- Falscher Code: gezählt ist er schon (auth_mfa_try). War es der zehnte im
-- Fenster, beginnt die Sperre gleich (wie bisher nach zehn falschen Codes).
CREATE OR REPLACE FUNCTION openwacht.auth_mfa_failed(p_user uuid) RETURNS boolean
    LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
DECLARE
    v_tenant uuid;
BEGIN
    UPDATE openwacht.users SET mfa_locked_until = now() + interval '15 minutes', mfa_failures = 0, mfa_window = NULL
     WHERE id = p_user AND mfa_failures >= 10 AND mfa_window > now() - interval '15 minutes'
       AND (mfa_locked_until IS NULL OR mfa_locked_until <= now())
    RETURNING tenant_id INTO v_tenant;
    IF NOT FOUND THEN
        RETURN false;
    END IF;
    INSERT INTO openwacht.audit_log (tenant_id, action, details)
    VALUES (v_tenant, 'zweifaktor.gesperrt', jsonb_build_object('benutzer', p_user, 'minuten', 15));
    PERFORM openwacht.auth_notice_add(p_user, 'zweifaktor_gesperrt');
    RETURN true;
END
$$;
