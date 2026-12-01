-- SPDX-License-Identifier: AGPL-3.0-only

-- 1.0.18: Sicherung im Betrieb mit Docker (deploy/docker/compose.yaml), wie in
-- OpenPforte 0.20.0 und OpenInventar 0.11.0.
--
-- Im Container gibt es kein pg_dump: Das Abbild der Zentrale enthält nur das
-- Programm und die Downloads. Die Sicherung läuft deshalb im Container der
-- Datenbank, der pg_dump in passender Version mitbringt. Beide sprechen nur
-- über diese zwei Tabellen miteinander:
--
--   * container_sicherung: der Plan aus dem Browser (eine Zeile), dazu das
--     Lebenszeichen der Sicherungsschleife im Datenbank-Container;
--   * container_sicherung_lauf: Aufträge und ihr Ergebnis. Die Zentrale legt
--     Aufträge an („Jetzt sichern“, vor einem Update), die Schleife im
--     Datenbank-Container arbeitet sie ab und trägt Datei, Größe, Prüfsumme
--     oder den Fehler ein. Läufe nach Zeitplan legt die Schleife selbst an.
--
-- Die Schleife arbeitet als Superuser über den Unix-Socket im eigenen
-- Container. Die Rollen der Zentrale sehen die Tabellen nur über die
-- Funktionen unten, ändern dürfen nur Betreiber, und jede Änderung steht im
-- Audit-Log. Ohne Docker bleiben die Tabellen leer und unbenutzt (dort
-- sichert openwacht-sicherung.timer, Einstellungen › Sicherungen).

CREATE TABLE openwacht.container_sicherung (
    id                    boolean PRIMARY KEY DEFAULT true CHECK (id),
    aktiv                 boolean NOT NULL DEFAULT true,
    uhrzeit               time NOT NULL DEFAULT '02:30',
    aufbewahrung          integer NOT NULL DEFAULT 14 CHECK (aufbewahrung BETWEEN 1 AND 365),
    schluessel_mitsichern boolean NOT NULL DEFAULT true,
    zuletzt_geplant       date,
    lebenszeichen         timestamptz,
    ziel                  text,
    frei_bytes            bigint,
    geaendert             timestamptz NOT NULL DEFAULT now()
);
-- Erster Lauf nach Zeitplan am Tag nach der Installation, nicht sofort.
INSERT INTO openwacht.container_sicherung (zuletzt_geplant) VALUES (current_date);
ALTER TABLE openwacht.container_sicherung ENABLE ROW LEVEL SECURITY;

CREATE TABLE openwacht.container_sicherung_lauf (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    art          text NOT NULL CHECK (art IN ('zeitplan', 'hand', 'vor-update')),
    status       text NOT NULL DEFAULT 'offen' CHECK (status IN ('offen', 'laeuft', 'fertig', 'fehler')),
    angefordert  timestamptz NOT NULL DEFAULT now(),
    begonnen     timestamptz,
    beendet      timestamptz,
    datei        text CHECK (datei ~ '^[A-Za-z0-9._-]{1,120}$'),
    groesse      bigint,
    sha256       text CHECK (sha256 ~ '^[0-9a-f]{64}$'),
    schluessel   boolean,
    fehler       text CHECK (length(fehler) <= 2000),
    von_version  text CHECK (length(von_version) <= 40),
    nach_version text CHECK (length(nach_version) <= 40),
    entfernt     timestamptz
);
CREATE INDEX container_sicherung_lauf_offen ON openwacht.container_sicherung_lauf (id) WHERE status IN ('offen', 'laeuft');
ALTER TABLE openwacht.container_sicherung_lauf ENABLE ROW LEVEL SECURITY;

-- Plan und Zustand lesen (Betreiber).
CREATE FUNCTION openwacht.container_sicherung_lesen()
    RETURNS TABLE (aktiv boolean, uhrzeit text, aufbewahrung integer, schluessel_mitsichern boolean,
                   lebenszeichen timestamptz, ziel text, frei_bytes bigint)
    LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
BEGIN
    IF NOT openwacht.is_platform_operator() THEN
        RAISE EXCEPTION 'nur für Betreiber' USING ERRCODE = '42501';
    END IF;
    RETURN QUERY SELECT s.aktiv, to_char(s.uhrzeit, 'HH24:MI'), s.aufbewahrung, s.schluessel_mitsichern,
                        s.lebenszeichen, s.ziel, s.frei_bytes
                   FROM openwacht.container_sicherung s;
END
$$;
REVOKE ALL ON FUNCTION openwacht.container_sicherung_lesen() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.container_sicherung_lesen() TO openwacht_app;

-- Plan ändern (Betreiber, der Code wird im Server geprüft).
CREATE FUNCTION openwacht.container_sicherung_setzen(p_aktiv boolean, p_uhrzeit time, p_aufbewahrung integer,
                                                       p_schluessel boolean) RETURNS void
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
BEGIN
    IF NOT openwacht.is_platform_operator() THEN
        RAISE EXCEPTION 'nur für Betreiber' USING ERRCODE = '42501';
    END IF;
    UPDATE openwacht.container_sicherung
       SET aktiv = p_aktiv, uhrzeit = p_uhrzeit, aufbewahrung = p_aufbewahrung,
           schluessel_mitsichern = p_schluessel, geaendert = now();
    INSERT INTO openwacht.audit_log (tenant_id, action, details)
    VALUES (NULL, 'installation.sicherung', jsonb_build_object('aktiv', p_aktiv, 'uhrzeit', to_char(p_uhrzeit, 'HH24:MI'),
                           'aufbewahrung', p_aufbewahrung, 'schluessel_mitsichern', p_schluessel));
END
$$;
REVOKE ALL ON FUNCTION openwacht.container_sicherung_setzen(boolean, time, integer, boolean) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.container_sicherung_setzen(boolean, time, integer, boolean) TO openwacht_app;

-- „Jetzt sichern“: legt einen Auftrag an, außer es wartet oder läuft schon einer.
CREATE FUNCTION openwacht.container_sicherung_anfordern() RETURNS bigint
    LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
DECLARE
    v_id bigint;
BEGIN
    IF NOT openwacht.is_platform_operator() THEN
        RAISE EXCEPTION 'nur für Betreiber' USING ERRCODE = '42501';
    END IF;
    SELECT id INTO v_id FROM openwacht.container_sicherung_lauf WHERE status IN ('offen', 'laeuft') ORDER BY id LIMIT 1;
    IF v_id IS NOT NULL THEN
        RETURN v_id;
    END IF;
    INSERT INTO openwacht.container_sicherung_lauf (art) VALUES ('hand') RETURNING id INTO v_id;
    INSERT INTO openwacht.audit_log (tenant_id, action, details)
    VALUES (NULL, 'installation.sicherung_angefordert', jsonb_build_object('lauf', v_id));
    RETURN v_id;
END
$$;
REVOKE ALL ON FUNCTION openwacht.container_sicherung_anfordern() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.container_sicherung_anfordern() TO openwacht_app;

-- Die letzten Läufe (Betreiber), neueste zuerst.
CREATE FUNCTION openwacht.container_sicherung_laeufe(p_anzahl integer)
    RETURNS TABLE (id bigint, art text, status text, angefordert timestamptz, beendet timestamptz, datei text,
                   groesse bigint, sha256 text, schluessel boolean, fehler text, von_version text,
                   nach_version text, entfernt timestamptz)
    LANGUAGE plpgsql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
BEGIN
    IF NOT openwacht.is_platform_operator() THEN
        RAISE EXCEPTION 'nur für Betreiber' USING ERRCODE = '42501';
    END IF;
    RETURN QUERY SELECT l.id, l.art, l.status, l.angefordert, l.beendet, l.datei, l.groesse, l.sha256, l.schluessel,
                        l.fehler, l.von_version, l.nach_version, l.entfernt
                   FROM openwacht.container_sicherung_lauf l
                  ORDER BY l.id DESC LIMIT least(greatest(p_anzahl, 1), 200);
END
$$;
REVOKE ALL ON FUNCTION openwacht.container_sicherung_laeufe(integer) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.container_sicherung_laeufe(integer) TO openwacht_app;

REVOKE ALL ON openwacht.container_sicherung, openwacht.container_sicherung_lauf FROM PUBLIC;

-- Stand des Schemas für den Trap-Dienst im Container (container-traps): Er
-- startet erst, wenn die Zentrale alle Migrationen eingespielt hat, die sein
-- Programm kennt (unter systemd regelt das openwacht-migrieren.service).
CREATE FUNCTION openwacht.schema_stand() RETURNS integer
    LANGUAGE sql STABLE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
    SELECT coalesce(max(version), 0) FROM openwacht.schema_migrations
$$;
REVOKE ALL ON FUNCTION openwacht.schema_stand() FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.schema_stand() TO openwacht_traps, openwacht_app;
