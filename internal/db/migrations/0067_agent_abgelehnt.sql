-- SPDX-License-Identifier: AGPL-3.0-only

-- 1.0.16: Warum die Zentrale die letzte Meldung eines Agents abgelehnt hat
-- (etwa: Uhr des Agents falsch). Bisher stand in der Oberfläche dann nur
-- „meldet sich nicht“. Angezeigt wird der Grund, solange danach keine Meldung
-- angenommen wurde (rejected_at > last_seen).
ALTER TABLE openwacht.agents
    ADD COLUMN rejected_at timestamptz,
    ADD COLUMN rejected_reason text CHECK (char_length(rejected_reason) <= 300);
GRANT SELECT (rejected_at, rejected_reason) ON openwacht.agents TO openwacht_app;

CREATE FUNCTION openwacht.agent_report_rejected(p_agent uuid, p_reason text) RETURNS void
    LANGUAGE sql SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    UPDATE openwacht.agents SET rejected_at = now(), rejected_reason = left(p_reason, 300)
     WHERE id = p_agent AND revoked_at IS NULL;
$$;
REVOKE ALL ON FUNCTION openwacht.agent_report_rejected(uuid, text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.agent_report_rejected(uuid, text) TO openwacht_app;
