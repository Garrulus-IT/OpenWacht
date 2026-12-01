-- SPDX-License-Identifier: AGPL-3.0-only

-- 1.0.18: Betriebsart und eigene Wurzeln im Browser (wie OpenPforte 0.20.0).
--
-- Betriebsart: Bisher ging der Betrieb hinter einem Reverse Proxy nur über
-- Startoptionen (-basis-url, -adresse auf Loopback, -proxy). Jetzt lässt er
-- sich unter Einstellungen › Installation einstellen: öffentliche Adresse
-- des Proxys, Adresse zum Lauschen und vertraute Proxies. Leer = HTTPS durch
-- die Zentrale (Vorgabe seit Etappe 21a). Startoptionen gehen weiterhin vor.
--
-- Eigene Wurzeln: Zertifikate aus der eigenen PKI, denen die Zentrale bei
-- ausgehenden Verbindungen zusätzlich zu denen des Systems vertraut (Alarm
-- per Webhook, ntfy und Mail ohne eigene CA, Firmenkonto, Verzeichnis ohne
-- eigene CA, Webseiten-Sensoren ohne eigene CA, Audit per Syslog). Im
-- Container gibt es kein Zertifikatsverzeichnis des Systems; dort gelten die
-- eingebauten Wurzeln und diese.
--
-- Beides gehört der ganzen Installation (keine tenant_id). Lesen darf die
-- App-Rolle beim Start, ändern nur ein Betreiber (den Code prüft die
-- Zentrale), jede Änderung steht im Audit-Log. Der Notausgang
-- `openwacht-zentrale betriebsart-zuruecksetzen` arbeitet mit der
-- Eigentümer-Rolle direkt auf der Tabelle.

ALTER TABLE openwacht.settings
    ADD COLUMN proxy_url text CHECK (proxy_url IS NULL OR (char_length(proxy_url) BETWEEN 8 AND 2048 AND proxy_url ~ '^https?://')),
    ADD COLUMN proxy_adresse text CHECK (proxy_adresse IS NULL OR char_length(proxy_adresse) BETWEEN 3 AND 300),
    ADD COLUMN vertraute_proxies cidr[] NOT NULL DEFAULT '{}' CHECK (cardinality(vertraute_proxies) <= 32),
    ADD COLUMN trust_roots text CHECK (trust_roots IS NULL OR char_length(trust_roots) <= 131072),
    ADD CONSTRAINT settings_proxy_vollstaendig CHECK ((proxy_url IS NULL) = (proxy_adresse IS NULL));

-- Beim Start (App-Rolle): gespeicherte Betriebsart.
CREATE FUNCTION openwacht.runtime_betrieb() RETURNS TABLE (proxy_url text, proxy_adresse text, vertraute_proxies text[])
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    SELECT s.proxy_url, s.proxy_adresse, ARRAY(SELECT p::text FROM unnest(s.vertraute_proxies) p) FROM openwacht.settings s
$$;
REVOKE ALL ON FUNCTION openwacht.runtime_betrieb() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.runtime_betrieb() TO openwacht_app;

-- Betriebsart ändern: nur ein Betreiber. Leere Adresse = HTTPS durch die
-- Zentrale. Die Zentrale startet danach neu.
CREATE FUNCTION openwacht.install_set_betrieb(p_url text, p_adresse text, p_proxies cidr[]) RETURNS void
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
DECLARE
    alt text;
BEGIN
    IF NOT openwacht.is_platform_operator() THEN
        RAISE EXCEPTION 'nur für Betreiber' USING ERRCODE = '42501';
    END IF;
    SELECT proxy_url INTO alt FROM openwacht.settings;
    UPDATE openwacht.settings
       SET proxy_url = nullif(p_url, ''),
           proxy_adresse = CASE WHEN coalesce(p_url, '') = '' THEN NULL ELSE p_adresse END,
           vertraute_proxies = coalesce(p_proxies, '{}');
    INSERT INTO openwacht.audit_log (tenant_id, action, details)
    VALUES (NULL, 'installation.betriebsart', jsonb_build_object(
        'art', CASE WHEN coalesce(p_url, '') = '' THEN 'eigenes-https' ELSE 'proxy' END,
        'alt', alt, 'neu', nullif(p_url, ''), 'adresse', CASE WHEN coalesce(p_url, '') = '' THEN NULL ELSE p_adresse END,
        'vertraute_proxies', to_jsonb(ARRAY(SELECT p::text FROM unnest(coalesce(p_proxies, '{}')) p))));
END
$$;
REVOKE ALL ON FUNCTION openwacht.install_set_betrieb(text, text, cidr[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.install_set_betrieb(text, text, cidr[]) TO openwacht_app;

-- Eigene Wurzeln lesen: beim Start und nach Änderungen (App-Rolle).
CREATE FUNCTION openwacht.trust_roots() RETURNS text
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    SELECT s.trust_roots FROM openwacht.settings s
$$;
REVOKE ALL ON FUNCTION openwacht.trust_roots() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.trust_roots() TO openwacht_app;

-- Eigene Wurzeln ändern: nur ein Betreiber; im Audit-Log die Fingerabdrücke.
CREATE FUNCTION openwacht.install_set_roots(p_pem text, p_fingerprints text[]) RETURNS void
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
BEGIN
    IF NOT openwacht.is_platform_operator() THEN
        RAISE EXCEPTION 'nur für Betreiber' USING ERRCODE = '42501';
    END IF;
    UPDATE openwacht.settings SET trust_roots = nullif(p_pem, '');
    INSERT INTO openwacht.audit_log (tenant_id, action, details)
    VALUES (NULL, 'installation.wurzeln', jsonb_build_object('fingerabdruecke', to_jsonb(coalesce(p_fingerprints, '{}'))));
END
$$;
REVOKE ALL ON FUNCTION openwacht.install_set_roots(text, text[]) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.install_set_roots(text, text[]) TO openwacht_app;
