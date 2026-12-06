-- SPDX-License-Identifier: AGPL-3.0-only

-- 1.0.16: Keine Funktion mit SECURITY DEFINER bleibt für PUBLIC ausführbar.
-- Betroffen waren 21 Trigger-Funktionen; Trigger brauchen das Recht nicht
-- (PostgreSQL prüft es nur beim Anlegen des Triggers). Funktionen, die die
-- App aufrufen darf, haben ihr eigenes GRANT an openwacht_app.
DO $$
DECLARE f regprocedure;
BEGIN
    FOR f IN SELECT p.oid::regprocedure FROM pg_proc p
               JOIN pg_namespace n ON n.oid = p.pronamespace
              WHERE n.nspname = 'openwacht' AND p.prosecdef
                AND has_function_privilege('public', p.oid, 'EXECUTE')
    LOOP
        EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', f);
    END LOOP;
END
$$;
