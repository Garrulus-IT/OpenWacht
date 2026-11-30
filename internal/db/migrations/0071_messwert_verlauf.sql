-- SPDX-License-Identifier: AGPL-3.0-only

-- 1.0.16: Verlauf der Messwerte von Sensoren (Lücke 1 der Gesamtprüfung).
-- Bisher blieb vom Messwert nur der letzte Text am Sensor. Jetzt speichert
-- check_record die Zahl aus dem Messwert mit (Temperatur, Drehzahl, Leistung,
-- Leistungsindikatoren, Dateialter, JSON-Werte …), die Verdichtung auf 5
-- Minuten und 1 Stunde führt Mittel, Minimum und Maximum. Die Zahl liest die
-- Datenbank aus dem Text, den die Zentrale und jeder Agent (auch ältere)
-- ohnehin schicken: „47 °C“, „1500 RPM“, „31,6 %“ und Dauern wie
-- „3 Std. 14 Min. 5 Sek.“ (in Sekunden). Texte ohne genau eine Zahl
-- („healthy“, „erreichbar, 0 % Verlust, 1.8 ms“, „13/24“) haben keinen Wert.

CREATE FUNCTION openwacht.messwert_zahl(p_metric text) RETURNS double precision
    LANGUAGE plpgsql IMMUTABLE PARALLEL SAFE SET search_path = pg_catalog AS $$
DECLARE
    m text[];
    x double precision;
BEGIN
    IF p_metric IS NULL OR char_length(p_metric) > 50 THEN
        RETURN NULL;
    END IF;
    -- Dauer wie dauerText der Zentrale
    m := regexp_match(p_metric, '^\s*(?:([0-9]+) Std\. )?(?:([0-9]+) Min\. )?([0-9]+(?:,[0-9]+)?) Sek\.\s*$');
    IF m IS NOT NULL THEN
        RETURN coalesce(m[1]::double precision, 0) * 3600 + coalesce(m[2]::double precision, 0) * 60
               + replace(m[3], ',', '.')::double precision;
    END IF;
    -- genau eine Zahl, danach höchstens eine Einheit ohne Ziffern
    m := regexp_match(p_metric, '^\s*(-?[0-9]+(?:[.,][0-9]+)?)\s*([^0-9.,][^0-9]*)?$');
    IF m IS NULL THEN
        RETURN NULL;
    END IF;
    x := replace(m[1], ',', '.')::double precision;
    IF x = 'NaN'::double precision OR abs(x) > 1e15 THEN
        RETURN NULL;
    END IF;
    RETURN x;
END
$$;

ALTER TABLE openwacht.metrics_check_raw ADD COLUMN wert double precision;
ALTER TABLE openwacht.metrics_check_5m
    ADD COLUMN wert_n bigint NOT NULL DEFAULT 0,
    ADD COLUMN wert_avg double precision,
    ADD COLUMN wert_min double precision,
    ADD COLUMN wert_max double precision;
ALTER TABLE openwacht.metrics_check_1h
    ADD COLUMN wert_n bigint NOT NULL DEFAULT 0,
    ADD COLUMN wert_avg double precision,
    ADD COLUMN wert_min double precision,
    ADD COLUMN wert_max double precision;

CREATE OR REPLACE FUNCTION openwacht.check_record(p_id uuid, p_revision integer, p_status text, p_message text, p_metric text, p_ms double precision)
 RETURNS boolean
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
AS $function$
DECLARE
    v_tenant uuid;
    v_old    text;
BEGIN
    SELECT c.tenant_id, c.status INTO v_tenant, v_old
      FROM openwacht.checks c WHERE c.id = p_id AND c.revision = p_revision FOR UPDATE;
    IF NOT FOUND THEN
        RETURN false;
    END IF;
    UPDATE openwacht.checks c
       SET since    = CASE WHEN c.status IS DISTINCT FROM p_status THEN now() ELSE c.since END,
           status   = p_status,
           message  = p_message,
           metric   = nullif(p_metric, ''),
           fails    = CASE WHEN p_status = 'ok' THEN 0 ELSE c.fails + 1 END,
           last_run = now(),
           next_run = now() + make_interval(secs => c.interval_s)
     WHERE c.id = p_id;
    IF v_old IS DISTINCT FROM p_status THEN
        INSERT INTO openwacht.check_transitions (tenant_id, check_id, ts, old_status, new_status, message)
        VALUES (v_tenant, p_id, now(), v_old, p_status, p_message);
    END IF;
    BEGIN
        INSERT INTO openwacht.metrics_check_raw (tenant_id, check_id, ts, status, ms, wert)
        VALUES (v_tenant, p_id, now(), p_status, CASE WHEN p_ms BETWEEN 0 AND 600000 THEN p_ms END,
                openwacht.messwert_zahl(p_metric));
    EXCEPTION WHEN check_violation THEN
        RAISE WARNING 'Verlauf: Ergebnis von Check % nicht gespeichert: %', p_id, SQLERRM;
    END;
    RETURN true;
END
$function$;

CREATE OR REPLACE FUNCTION openwacht.metrics_maintain()
 RETURNS integer
 LANGUAGE plpgsql
 SECURITY DEFINER
 SET search_path TO 'pg_catalog', 'openwacht'
 SET "TimeZone" TO 'UTC'
AS $function$
DECLARE
    d        date;
    tbl      text;
    part     record;
    v_from   timestamptz;
    v_to     timestamptz;
    v_blocks integer := 0;
    v_raw    integer;
    v_min5   integer;
    v_min1   integer;
BEGIN
    IF NOT pg_try_advisory_xact_lock(hashtext('openwacht.metrics_maintain')) THEN
        RETURN 0;
    END IF;

    FOR d IN SELECT generate_series(current_date - 1, current_date + 2, interval '1 day')::date LOOP
        FOREACH tbl IN ARRAY ARRAY['metrics_host_raw', 'metrics_check_raw', 'metrics_snmp_raw'] LOOP
            IF to_regclass(format('openwacht.%I', tbl || '_' || to_char(d, 'YYYYMMDD'))) IS NULL THEN
                EXECUTE format('CREATE TABLE openwacht.%I PARTITION OF openwacht.%I FOR VALUES FROM (%L) TO (%L)',
                               tbl || '_' || to_char(d, 'YYYYMMDD'), tbl,
                               d::timestamptz, (d + 1)::timestamptz);
            END IF;
        END LOOP;
    END LOOP;

    SELECT done_until INTO v_from FROM openwacht.metrics_rollup_state WHERE tier = '5m' FOR UPDATE;
    v_to := date_bin('5 minutes', now() - interval '1 minute', timestamptz 'epoch');
    IF v_to > v_from THEN
        INSERT INTO openwacht.metrics_host_5m (tenant_id, agent_id, bucket, series, avg, min, max, n)
        SELECT r.tenant_id, r.agent_id, date_bin('5 minutes', r.ts, timestamptz 'epoch'), r.series,
               avg(r.value), min(r.value), max(r.value), count(*)
          FROM openwacht.metrics_host_raw r
         WHERE r.ts >= v_from AND r.ts < v_to
         GROUP BY 1, 2, 3, 4
        ON CONFLICT (agent_id, bucket, series) DO UPDATE
           SET avg = EXCLUDED.avg, min = EXCLUDED.min, max = EXCLUDED.max, n = EXCLUDED.n;
        INSERT INTO openwacht.metrics_snmp_5m (tenant_id, snmp_id, bucket, series, avg, min, max, n)
        SELECT r.tenant_id, r.snmp_id, date_bin('5 minutes', r.ts, timestamptz 'epoch'), r.series,
               avg(r.value), min(r.value), max(r.value), count(*)
          FROM openwacht.metrics_snmp_raw r
         WHERE r.ts >= v_from AND r.ts < v_to
         GROUP BY 1, 2, 3, 4
        ON CONFLICT (snmp_id, bucket, series) DO UPDATE
           SET avg = EXCLUDED.avg, min = EXCLUDED.min, max = EXCLUDED.max, n = EXCLUDED.n;
        INSERT INTO openwacht.metrics_check_5m (tenant_id, check_id, bucket, n, n_ok, worst, ms_n, ms_avg, ms_min, ms_max,
                                                wert_n, wert_avg, wert_min, wert_max)
        SELECT r.tenant_id, r.check_id, date_bin('5 minutes', r.ts, timestamptz 'epoch'),
               count(*), count(*) FILTER (WHERE r.status = 'ok'),
               (array_agg(r.status ORDER BY openwacht.status_rank(r.status) DESC))[1],
               count(r.ms), avg(r.ms), min(r.ms), max(r.ms),
               count(r.wert), avg(r.wert), min(r.wert), max(r.wert)
          FROM openwacht.metrics_check_raw r
         WHERE r.ts >= v_from AND r.ts < v_to
         GROUP BY 1, 2, 3
        ON CONFLICT (check_id, bucket) DO UPDATE
           SET n = EXCLUDED.n, n_ok = EXCLUDED.n_ok, worst = EXCLUDED.worst, ms_n = EXCLUDED.ms_n,
               ms_avg = EXCLUDED.ms_avg, ms_min = EXCLUDED.ms_min, ms_max = EXCLUDED.ms_max,
               wert_n = EXCLUDED.wert_n, wert_avg = EXCLUDED.wert_avg, wert_min = EXCLUDED.wert_min, wert_max = EXCLUDED.wert_max;
        v_blocks := ((extract(epoch FROM v_to - v_from)) / 300)::integer;
        UPDATE openwacht.metrics_rollup_state SET done_until = v_to WHERE tier = '5m';
    END IF;

    SELECT done_until INTO v_from FROM openwacht.metrics_rollup_state WHERE tier = '1h' FOR UPDATE;
    SELECT date_bin('1 hour', done_until, timestamptz 'epoch') INTO v_to
      FROM openwacht.metrics_rollup_state WHERE tier = '5m';
    IF v_to > v_from THEN
        INSERT INTO openwacht.metrics_host_1h (tenant_id, agent_id, bucket, series, avg, min, max, n)
        SELECT m.tenant_id, m.agent_id, date_bin('1 hour', m.bucket, timestamptz 'epoch'), m.series,
               sum(m.avg * m.n) / sum(m.n), min(m.min), max(m.max), sum(m.n)
          FROM openwacht.metrics_host_5m m
         WHERE m.bucket >= v_from AND m.bucket < v_to
         GROUP BY 1, 2, 3, 4
        ON CONFLICT (agent_id, bucket, series) DO UPDATE
           SET avg = EXCLUDED.avg, min = EXCLUDED.min, max = EXCLUDED.max, n = EXCLUDED.n;
        INSERT INTO openwacht.metrics_snmp_1h (tenant_id, snmp_id, bucket, series, avg, min, max, n)
        SELECT m.tenant_id, m.snmp_id, date_bin('1 hour', m.bucket, timestamptz 'epoch'), m.series,
               sum(m.avg * m.n) / sum(m.n), min(m.min), max(m.max), sum(m.n)
          FROM openwacht.metrics_snmp_5m m
         WHERE m.bucket >= v_from AND m.bucket < v_to
         GROUP BY 1, 2, 3, 4
        ON CONFLICT (snmp_id, bucket, series) DO UPDATE
           SET avg = EXCLUDED.avg, min = EXCLUDED.min, max = EXCLUDED.max, n = EXCLUDED.n;
        INSERT INTO openwacht.metrics_check_1h (tenant_id, check_id, bucket, n, n_ok, worst, ms_n, ms_avg, ms_min, ms_max,
                                                wert_n, wert_avg, wert_min, wert_max)
        SELECT m.tenant_id, m.check_id, date_bin('1 hour', m.bucket, timestamptz 'epoch'),
               sum(m.n), sum(m.n_ok),
               (array_agg(m.worst ORDER BY openwacht.status_rank(m.worst) DESC))[1],
               sum(m.ms_n), sum(m.ms_avg * m.ms_n) / nullif(sum(m.ms_n), 0), min(m.ms_min), max(m.ms_max),
               sum(m.wert_n), sum(m.wert_avg * m.wert_n) / nullif(sum(m.wert_n), 0), min(m.wert_min), max(m.wert_max)
          FROM openwacht.metrics_check_5m m
         WHERE m.bucket >= v_from AND m.bucket < v_to
         GROUP BY 1, 2, 3
        ON CONFLICT (check_id, bucket) DO UPDATE
           SET n = EXCLUDED.n, n_ok = EXCLUDED.n_ok, worst = EXCLUDED.worst, ms_n = EXCLUDED.ms_n,
               ms_avg = EXCLUDED.ms_avg, ms_min = EXCLUDED.ms_min, ms_max = EXCLUDED.ms_max,
               wert_n = EXCLUDED.wert_n, wert_avg = EXCLUDED.wert_avg, wert_min = EXCLUDED.wert_min, wert_max = EXCLUDED.wert_max;
        UPDATE openwacht.metrics_rollup_state SET done_until = v_to WHERE tier = '1h';
    END IF;

    -- Rohwerte: ganze Tagespartitionen, frühestens nach der Verdichtung.
    SELECT coalesce(s.keep_raw_days, 2) INTO v_raw FROM openwacht.settings s;
    v_raw := coalesce(v_raw, 2);
    FOR part IN
        SELECT c.relname
          FROM pg_inherits i
          JOIN pg_class c ON c.oid = i.inhrelid
          JOIN pg_class p ON p.oid = i.inhparent
          JOIN pg_namespace n ON n.oid = p.relnamespace
         WHERE n.nspname = 'openwacht' AND p.relname IN ('metrics_host_raw', 'metrics_check_raw', 'metrics_snmp_raw')
           AND c.relname ~ '_[0-9]{8}$'
           AND to_date(right(c.relname, 8), 'YYYYMMDD') + 1 <= (now() - make_interval(days => v_raw))::date
           AND to_date(right(c.relname, 8), 'YYYYMMDD') + 1
               <= (SELECT done_until FROM openwacht.metrics_rollup_state WHERE tier = '5m')::date
    LOOP
        EXECUTE format('DROP TABLE openwacht.%I', part.relname);
    END LOOP;

    -- Verdichtete Werte je Mandant. Die Vorauswahl über den kürzesten Wert
    -- nutzt den Index auf bucket; ohne passende Zeile kostet das nichts.
    SELECT coalesce(min(r.days_5m), 30), coalesce(min(r.days_1h), 365) INTO v_min5, v_min1 FROM openwacht.metrics_retention() r;
    DELETE FROM openwacht.metrics_host_5m m USING openwacht.metrics_retention() k
     WHERE m.bucket < now() - make_interval(days => v_min5) AND k.tenant_id = m.tenant_id
       AND m.bucket < now() - make_interval(days => k.days_5m);
    DELETE FROM openwacht.metrics_snmp_5m m USING openwacht.metrics_retention() k
     WHERE m.bucket < now() - make_interval(days => v_min5) AND k.tenant_id = m.tenant_id
       AND m.bucket < now() - make_interval(days => k.days_5m);
    DELETE FROM openwacht.metrics_check_5m m USING openwacht.metrics_retention() k
     WHERE m.bucket < now() - make_interval(days => v_min5) AND k.tenant_id = m.tenant_id
       AND m.bucket < now() - make_interval(days => k.days_5m);
    DELETE FROM openwacht.check_transitions m USING openwacht.metrics_retention() k
     WHERE m.ts < now() - make_interval(days => v_min5) AND k.tenant_id = m.tenant_id
       AND m.ts < now() - make_interval(days => k.days_5m);
    DELETE FROM openwacht.metrics_host_1h m USING openwacht.metrics_retention() k
     WHERE m.bucket < now() - make_interval(days => v_min1) AND k.tenant_id = m.tenant_id
       AND m.bucket < now() - make_interval(days => k.days_1h);
    DELETE FROM openwacht.metrics_snmp_1h m USING openwacht.metrics_retention() k
     WHERE m.bucket < now() - make_interval(days => v_min1) AND k.tenant_id = m.tenant_id
       AND m.bucket < now() - make_interval(days => k.days_1h);
    DELETE FROM openwacht.metrics_check_1h m USING openwacht.metrics_retention() k
     WHERE m.bucket < now() - make_interval(days => v_min1) AND k.tenant_id = m.tenant_id
       AND m.bucket < now() - make_interval(days => k.days_1h);
    -- Werte eines gelöschten Mandanten (ohne Zeile in keep) verschwinden mit dem Mandanten.
    RETURN v_blocks;
END
$function$;
