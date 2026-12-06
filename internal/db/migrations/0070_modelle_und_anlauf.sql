-- SPDX-License-Identifier: AGPL-3.0-only

-- 1.0.16: Vorlagensätze kennen Modelle, Lüfter-Sensoren den ersten Anlauf.
--
-- 1. Einträge eigener Vorlagensätze dürfen „fehlversuche“ (1 bis 10) tragen;
--    die Anwendung schrieb das Feld seit 1.0.6, die Prüfung der Datenbank
--    kannte es nicht und lehnte den Satz ab. Neu ist „modelle“: Texte, von
--    denen einer in der Systembeschreibung oder sysObjectID des Geräts stehen
--    muss, damit der Eintrag dort angelegt wird.
-- 2. checks_anlauf: OID-Sensoren mit „erst nach Anlauf“ (Lüfter) melden
--    „Unter“-Schwellen erst, wenn der Wert einmal über 0 lag. Ein Gerät ohne
--    Lüfter meldet dauerhaft 0 und bleibt deshalb ohne Alarm.

CREATE OR REPLACE FUNCTION openwacht.valid_template_set_items(items jsonb)
 RETURNS boolean
 LANGUAGE sql
 IMMUTABLE PARALLEL SAFE
 SET search_path TO 'pg_catalog'
AS $function$
    SELECT jsonb_typeof(items) = 'array'
       AND jsonb_array_length(items) >= 1
       AND octet_length(items::text) <= 16777216
       AND NOT EXISTS (
           SELECT 1 FROM jsonb_array_elements(items) AS e(x)
            WHERE jsonb_typeof(x) <> 'object'
               OR NOT (x ?& ARRAY['name', 'typ', 'ziel', 'intervall_sekunden', 'notiz'])
               OR (SELECT count(*) FROM jsonb_object_keys(x)) <> 5 + (CASE WHEN x ? 'kennfarbe' THEN 1 ELSE 0 END)
                      + (CASE WHEN x ? 'fehlversuche' THEN 1 ELSE 0 END) + (CASE WHEN x ? 'modelle' THEN 1 ELSE 0 END)
               OR (x ? 'fehlversuche' AND (jsonb_typeof(x->'fehlversuche') <> 'number'
                   OR (x->>'fehlversuche') !~ '^[0-9]{1,2}$' OR (x->>'fehlversuche')::integer NOT BETWEEN 1 AND 10))
               OR (x ? 'modelle' AND (jsonb_typeof(x->'modelle') <> 'array' OR jsonb_array_length(x->'modelle') = 0
                   OR EXISTS (SELECT 1 FROM jsonb_array_elements(x->'modelle') AS m(v)
                               WHERE jsonb_typeof(v) <> 'string' OR char_length(v #>> '{}') NOT BETWEEN 1 AND 60
                                  OR (v #>> '{}') ~ '[[:cntrl:]]')))
               OR (x ? 'kennfarbe' AND (jsonb_typeof(x->'kennfarbe') <> 'string'
                   OR x->>'kennfarbe' !~ '^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$'))
               OR jsonb_typeof(x->'name') <> 'string'
               OR char_length(x->>'name') NOT BETWEEN 1 AND 100
               OR x->>'name' ~ '[[:cntrl:]]'
               OR jsonb_typeof(x->'notiz') <> 'string'
               OR char_length(x->>'notiz') > 200
               OR x->>'notiz' ~ '[[:cntrl:]]'
               OR jsonb_typeof(x->'typ') <> 'string'
               OR NOT openwacht.is_check_kind(x->>'typ')
               OR jsonb_typeof(x->'ziel') <> 'object'
               OR jsonb_typeof(x->'intervall_sekunden') <> 'number'
               OR (x->>'intervall_sekunden') !~ '^[0-9]{1,5}$'
               OR (x->>'intervall_sekunden')::integer NOT BETWEEN 30 AND 86400
               OR (openwacht.is_agent_kind(x->>'typ') AND (x->>'intervall_sekunden')::integer < 60))
       AND (SELECT count(DISTINCT lower(e->>'name')) FROM jsonb_array_elements(items) AS a(e)) = jsonb_array_length(items)
$function$;

CREATE TABLE openwacht.checks_anlauf (
    check_id uuid PRIMARY KEY REFERENCES openwacht.checks (id) ON DELETE CASCADE,
    seit     timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE openwacht.checks_anlauf ENABLE ROW LEVEL SECURITY;
REVOKE ALL ON openwacht.checks_anlauf FROM PUBLIC;

-- check_anlauf: merkt sich den ersten Anlauf (p_laeuft) und meldet, ob der
-- Sensor schon einmal angelaufen ist. Nur für den Planer und Sammler-Ergebnisse.
CREATE FUNCTION openwacht.check_anlauf(p_check uuid, p_laeuft boolean) RETURNS boolean
    LANGUAGE plpgsql VOLATILE SECURITY DEFINER SET search_path = pg_catalog, openwacht AS $$
BEGIN
    IF p_laeuft THEN
        INSERT INTO openwacht.checks_anlauf (check_id) VALUES (p_check) ON CONFLICT DO NOTHING;
        RETURN true;
    END IF;
    RETURN EXISTS (SELECT 1 FROM openwacht.checks_anlauf WHERE check_id = p_check);
END
$$;
REVOKE ALL ON FUNCTION openwacht.check_anlauf(uuid, boolean) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION openwacht.check_anlauf(uuid, boolean) TO openwacht_app;
