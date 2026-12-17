-- SPDX-License-Identifier: AGPL-3.0-only

-- 0090: Erinnerung und Sammelmail je Alarmkanal (1.0.23).
--
-- Bisher fest: Erinnerung nach 12 Stunden bei anhaltendem Fehler, Sammelmail
-- ab 10 Ereignissen in einem Durchlauf. Jetzt je Kanal einstellbar:
--   remind_hours: NULL = Standard der Installation (12 h), 0 = keine
--                 Erinnerung, sonst 1 bis 168 Stunden
--   summary_from: NULL = Standard (10), sonst 2 bis 100 Ereignisse; gilt für
--                 Mail-Kanäle (sammelnde Kanäle fassen schon ab 2 zusammen)

ALTER TABLE openwacht.alert_channels
    ADD COLUMN remind_hours smallint CHECK (remind_hours BETWEEN 0 AND 168),
    ADD COLUMN summary_from smallint CHECK (summary_from BETWEEN 2 AND 100);
GRANT SELECT (remind_hours, summary_from), UPDATE (remind_hours, summary_from) ON openwacht.alert_channels TO openwacht_app;

-- Für den Alarmdurchlauf ohne Benutzerkontext: nur Kanäle mit eigenen Werten.
CREATE FUNCTION openwacht.alert_channels_delivery()
    RETURNS TABLE (id uuid, remind_hours smallint, summary_from smallint)
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    SELECT ch.id, ch.remind_hours, ch.summary_from FROM openwacht.alert_channels ch
     WHERE ch.remind_hours IS NOT NULL OR ch.summary_from IS NOT NULL
$$;
REVOKE ALL ON FUNCTION openwacht.alert_channels_delivery() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.alert_channels_delivery() TO openwacht_app;
