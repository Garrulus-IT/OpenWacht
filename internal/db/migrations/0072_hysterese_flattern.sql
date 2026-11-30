-- SPDX-License-Identifier: AGPL-3.0-only

-- 1.0.16: Hysterese für Schwellen und Schutz gegen flatternde Sensoren
-- (Lücke 3 der Gesamtprüfung). Beides entscheidet check_record, damit es für
-- alle Arten gleich gilt, auch für Sensoren auf älteren Agents.
--
-- Hysterese: Trägt das Ziel eines Sensors „hysterese“ (Zahl in der Einheit
-- des Messwerts), bleibt ein Sensor in Warnung bzw. kritisch, bis der Wert
-- die verletzte Schwelle um diesen Abstand wieder unterschreitet („über“)
-- bzw. überschreitet („unter“). Beispiel: kritisch über 70 °C mit Hysterese 3
-- wird erst bei 67 °C oder weniger wieder gut.
--
-- Flattern: Wechselt ein Sensor in 30 Minuten viermal oder öfter den
-- Zustand, gilt er als flatternd. Dann wird er erst nach drei guten
-- Ergebnissen in Folge wieder OK; die Meldung sagt das. Alarme folgen dem
-- Zustand und bleiben deshalb ruhig, statt bei jedem Wechsel neu zu melden.
-- Der Verlauf speichert weiter jedes Ergebnis, wie es kam.

ALTER TABLE openwacht.checks ADD COLUMN oks integer NOT NULL DEFAULT 0;

-- schwelle_haelt: Liegt x noch innerhalb der Hysterese einer Schwelle des
-- Zustands p_stufe ('warn' oder 'crit')?
CREATE FUNCTION openwacht.schwelle_haelt(p_target jsonb, p_stufe text, x double precision, h double precision)
    RETURNS boolean LANGUAGE sql IMMUTABLE PARALLEL SAFE SET search_path = pg_catalog AS $$
    SELECT CASE p_stufe
        WHEN 'crit' THEN
            (jsonb_typeof(p_target->'kritisch_ueber') = 'number' AND x > (p_target->>'kritisch_ueber')::double precision - h)
         OR (jsonb_typeof(p_target->'kritisch_unter') = 'number' AND x < (p_target->>'kritisch_unter')::double precision + h)
        WHEN 'warn' THEN
            (jsonb_typeof(p_target->'warnung_ueber') = 'number' AND x > (p_target->>'warnung_ueber')::double precision - h)
         OR (jsonb_typeof(p_target->'warnung_unter') = 'number' AND x < (p_target->>'warnung_unter')::double precision + h)
        ELSE false END
$$;

CREATE OR REPLACE FUNCTION openwacht.check_record(p_id uuid, p_revision integer, p_status text, p_message text, p_metric text, p_ms double precision)
 RETURNS boolean
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
DECLARE
    v_tenant  uuid;
    v_old     text;
    v_oks     integer;
    v_target  jsonb;
    v_wert    double precision := openwacht.messwert_zahl(p_metric);
    v_h       double precision;
    v_status  text := p_status;
    v_message text := p_message;
    v_flatter boolean;
BEGIN
    SELECT c.tenant_id, c.status, c.oks, c.target INTO v_tenant, v_old, v_oks, v_target
      FROM openwacht.checks c WHERE c.id = p_id AND c.revision = p_revision FOR UPDATE;
    IF NOT FOUND THEN
        RETURN false;
    END IF;
    v_oks := CASE WHEN p_status = 'ok' THEN v_oks + 1 ELSE 0 END;

    -- Hysterese: nur, wenn der neue Zustand milder ist als der alte und der Wert bekannt ist
    IF jsonb_typeof(v_target->'hysterese') = 'number' AND v_wert IS NOT NULL
       AND v_old IN ('warn', 'crit') AND p_status IN ('ok', 'warn') AND p_status <> v_old THEN
        v_h := abs((v_target->>'hysterese')::double precision);
        IF v_old = 'crit' AND openwacht.schwelle_haelt(v_target, 'crit', v_wert, v_h) THEN
            v_status := 'crit';
        ELSIF p_status = 'ok' AND openwacht.schwelle_haelt(v_target, 'warn', v_wert, v_h) THEN
            v_status := 'warn';
        END IF;
        IF v_status <> p_status THEN
            v_message := left('Hysterese: bleibt bei „' || CASE v_status WHEN 'crit' THEN 'kritisch' ELSE 'Warnung' END
                              || '“, bis der Wert die Schwelle um ' || (v_target->>'hysterese') || ' unterschreitet ('
                              || coalesce(p_message, '') || ')', 300);
        END IF;
    END IF;

    -- Flattern: erst nach drei guten Ergebnissen in Folge wieder OK
    IF v_status = 'ok' AND v_old IN ('warn', 'crit', 'unknown') AND v_oks < 3 THEN
        SELECT count(*) >= 4 INTO v_flatter FROM openwacht.check_transitions
         WHERE check_id = p_id AND ts > now() - interval '30 minutes';
        IF v_flatter THEN
            v_status := v_old;
            v_message := left('Flattert (oft wechselnder Zustand): wieder OK nach 3 guten Ergebnissen in Folge, jetzt '
                              || v_oks || ' von 3', 300);
        END IF;
    END IF;

    UPDATE openwacht.checks c
       SET since    = CASE WHEN c.status IS DISTINCT FROM v_status THEN now() ELSE c.since END,
           status   = v_status,
           message  = v_message,
           metric   = nullif(p_metric, ''),
           fails    = CASE WHEN v_status = 'ok' THEN 0 ELSE c.fails + 1 END,
           oks      = v_oks,
           last_run = now(),
           next_run = now() + make_interval(secs => c.interval_s)
     WHERE c.id = p_id;
    IF v_old IS DISTINCT FROM v_status THEN
        INSERT INTO openwacht.check_transitions (tenant_id, check_id, ts, old_status, new_status, message)
        VALUES (v_tenant, p_id, now(), v_old, v_status, v_message);
    END IF;
    BEGIN
        INSERT INTO openwacht.metrics_check_raw (tenant_id, check_id, ts, status, ms, wert)
        VALUES (v_tenant, p_id, now(), p_status, CASE WHEN p_ms BETWEEN 0 AND 600000 THEN p_ms END, v_wert);
    EXCEPTION WHEN check_violation THEN
        RAISE WARNING 'Verlauf: Ergebnis von Check % nicht gespeichert: %', p_id, SQLERRM;
    END;
    RETURN true;
END
$function$;
