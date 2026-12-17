-- SPDX-License-Identifier: AGPL-3.0-only

-- 0089: Eigenes Profil und Layout der Alarm-Mails (1.0.23).
--
-- Jeder Benutzer pflegt auf seiner Profilseite Telefon, Funktion, Abteilung,
-- Zeitzone und das Layout seiner Alarm-Mails selbst. Telefon, Funktion und
-- Abteilung sehen alle, die den Benutzer ohnehin sehen (wie ein
-- Telefonbuch, z. B. für Bereitschaft und Eskalation). Die Mobilnummer
-- (0044) bleibt privat: nur der Benutzer selbst und der SMS-Versand.
--
-- Bei Anmeldung über AD füllt die Zentrale leere Felder aus dem Verzeichnis
-- (telephoneNumber, mobile, title, department); was der Benutzer einträgt,
-- überschreibt das Verzeichnis nicht.
--
-- Layout der Alarm-Mails: Vorgabe je Mandant (erbt vom Obermandanten), jeder
-- Benutzer kann ein anderes wählen. Fünf Layouts: standard, kompakt, status,
-- tabelle, text.

ALTER TABLE openwacht.users
    ADD COLUMN phone text CHECK (phone ~ '^\+?[0-9][0-9 /()-]{2,29}$'),
    ADD COLUMN job_title text CHECK (char_length(job_title) BETWEEN 1 AND 100 AND job_title !~ '[[:cntrl:]]'),
    ADD COLUMN department text CHECK (char_length(department) BETWEEN 1 AND 100 AND department !~ '[[:cntrl:]]'),
    ADD COLUMN time_zone text CHECK (char_length(time_zone) BETWEEN 1 AND 64 AND time_zone ~ '^[A-Za-z0-9_+/-]+$'),
    ADD COLUMN mail_layout text CHECK (mail_layout IN ('standard', 'kompakt', 'status', 'tabelle', 'text'));
GRANT SELECT (phone, job_title, department) ON openwacht.users TO openwacht_app;

ALTER TABLE openwacht.tenants
    ADD COLUMN mail_layout text CHECK (mail_layout IN ('standard', 'kompakt', 'status', 'tabelle', 'text'));
GRANT SELECT (mail_layout) ON openwacht.tenants TO openwacht_app;

-- Das eigene Profil lesen (auch die private Mobilnummer).
CREATE FUNCTION openwacht.my_profile()
    RETURNS TABLE (display_name text, email text, auth_source text, phone text, mobile text, job_title text,
                   department text, time_zone text, mail_layout text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    SELECT u.display_name, u.email, u.auth_source, u.phone, u.alert_mobile, u.job_title, u.department,
           u.time_zone, u.mail_layout
      FROM openwacht.users u WHERE u.id = openwacht.current_user_id()
$$;
REVOKE ALL ON FUNCTION openwacht.my_profile() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.my_profile() TO openwacht_app;

-- Das eigene Profil speichern. Den Anzeigenamen ändern nur lokale Konten;
-- bei AD und SSO kommt er bei jeder Anmeldung aus dem Verzeichnis.
-- Technische Konten der API-Tokens haben kein Profil.
CREATE FUNCTION openwacht.set_my_profile(p_display_name text, p_phone text, p_job_title text, p_department text,
                                         p_time_zone text, p_mail_layout text)
    RETURNS void
    LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
DECLARE
    uid uuid := openwacht.current_user_id();
    src text;
BEGIN
    IF uid IS NULL THEN
        RAISE EXCEPTION 'set_my_profile: kein Benutzer' USING ERRCODE = '42501';
    END IF;
    SELECT auth_source INTO src FROM openwacht.users WHERE id = uid;
    IF src IS NULL OR src = 'token' THEN
        RAISE EXCEPTION 'set_my_profile: Konto ohne Profil' USING ERRCODE = '42501';
    END IF;
    UPDATE openwacht.users SET
        display_name = CASE WHEN src = 'lokal' AND p_display_name IS NOT NULL THEN left(btrim(p_display_name), 100)
                            ELSE display_name END,
        phone = p_phone, job_title = p_job_title, department = p_department,
        time_zone = p_time_zone, mail_layout = p_mail_layout
     WHERE id = uid;
END
$$;
REVOKE ALL ON FUNCTION openwacht.set_my_profile(text, text, text, text, text, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.set_my_profile(text, text, text, text, text, text) TO openwacht_app;

-- Leere Felder aus dem Verzeichnis füllen (Anmeldung und stündlicher
-- Abgleich, ohne Benutzerkontext). Nur für Konten dieser Anbindung, nur
-- Werte, die zu den Prüfungen der Spalten passen; alles andere bleibt leer.
CREATE FUNCTION openwacht.directory_profile_fill(p_directory uuid, p_user uuid, p_phone text, p_mobile text,
                                                 p_job_title text, p_department text)
    RETURNS void
    LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
DECLARE
    mob text := regexp_replace(coalesce(p_mobile, ''), '[ /()-]', '', 'g');
    tel text := btrim(coalesce(p_phone, ''));
    jt text := left(btrim(regexp_replace(coalesce(p_job_title, ''), '[[:cntrl:]]', ' ', 'g')), 100);
    dp text := left(btrim(regexp_replace(coalesce(p_department, ''), '[[:cntrl:]]', ' ', 'g')), 100);
BEGIN
    IF mob ~ '^00[1-9]' THEN
        mob := '+' || substr(mob, 3);
    END IF;
    UPDATE openwacht.users u SET
        phone = coalesce(u.phone, CASE WHEN tel ~ '^\+?[0-9][0-9 /()-]{2,29}$' THEN tel END),
        alert_mobile = coalesce(u.alert_mobile, CASE WHEN mob ~ '^\+[1-9][0-9]{6,14}$' THEN mob END),
        job_title = coalesce(u.job_title, nullif(jt, '')),
        department = coalesce(u.department, nullif(dp, ''))
     WHERE u.id = p_user AND u.directory_id = p_directory;
END
$$;
REVOKE ALL ON FUNCTION openwacht.directory_profile_fill(uuid, uuid, text, text, text, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.directory_profile_fill(uuid, uuid, text, text, text, text) TO openwacht_app;

-- Vorgabe des Mandanten für das Layout (Admins des Mandanten; NULL = erben).
CREATE FUNCTION openwacht.set_tenant_mail_layout(p_tenant uuid, p_layout text) RETURNS void
    LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
BEGIN
    IF p_tenant NOT IN (SELECT openwacht.admin_tenants()) THEN
        RAISE EXCEPTION 'Das Layout der Alarm-Mails ändern nur Admins des Mandanten.' USING ERRCODE = '42501';
    END IF;
    UPDATE openwacht.tenants SET mail_layout = p_layout WHERE id = p_tenant;
END
$$;
REVOKE ALL ON FUNCTION openwacht.set_tenant_mail_layout(uuid, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.set_tenant_mail_layout(uuid, text) TO openwacht_app;

-- Wirksames Layout eines Mandanten: eigenes, sonst das nächste darüber.
CREATE FUNCTION openwacht.tenant_mail_layout(p_tenant uuid) RETURNS text
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    WITH RECURSIVE kette AS (
        SELECT t.id, t.parent_id, t.mail_layout, 0 AS tiefe FROM openwacht.tenants t WHERE t.id = p_tenant
        UNION ALL
        SELECT t.id, t.parent_id, t.mail_layout, k.tiefe + 1
          FROM openwacht.tenants t JOIN kette k ON t.id = k.parent_id
         WHERE k.tiefe < 64
    )
    SELECT coalesce((SELECT mail_layout FROM kette WHERE mail_layout IS NOT NULL ORDER BY tiefe LIMIT 1), 'standard')
$$;
REVOKE ALL ON FUNCTION openwacht.tenant_mail_layout(uuid) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.tenant_mail_layout(uuid) TO openwacht_app;

-- Empfänger der Mail-Kanäle mit Layout und Zeitzone (Versand ohne
-- Benutzerkontext). Dieselbe Auswahl wie alert_mail_recipients (0024),
-- höchstens 100 je Kanal.
CREATE FUNCTION openwacht.alert_mail_recipients_layout(p_channels uuid[])
    RETURNS TABLE (channel_id uuid, email text, layout text, time_zone text)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    SELECT x.channel_id, x.email, coalesce(x.mail_layout, openwacht.tenant_mail_layout(x.tenant_id)), x.time_zone FROM (
        SELECT ch.id AS channel_id, ch.tenant_id, u.email, u.mail_layout, u.time_zone,
               row_number() OVER (PARTITION BY ch.id ORDER BY u.email) AS n
          FROM openwacht.alert_channels ch
          JOIN openwacht.role_assignments ra ON ra.tenant_id = ch.tenant_id
          JOIN openwacht.users u ON u.id = ra.user_id
         WHERE ch.id = ANY (p_channels) AND ch.kind = 'mail' AND u.alert_mail AND NOT u.disabled
           AND (ch.all_users OR EXISTS (SELECT 1 FROM openwacht.alert_channel_users cu
                                         WHERE cu.channel_id = ch.id AND cu.user_id = u.id))
    ) x WHERE x.n <= 100
    ORDER BY 1, 2
$$;
REVOKE ALL ON FUNCTION openwacht.alert_mail_recipients_layout(uuid[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.alert_mail_recipients_layout(uuid[]) TO openwacht_app;
