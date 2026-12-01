-- SPDX-License-Identifier: AGPL-3.0-only

-- 1.0.17: Eingebaute Vorlagen und Vorlagensätze je Mandant anpassen. Eine
-- angepasste Fassung ist eine eigene Vorlage bzw. ein eigener Satz mit der
-- Kennung des eingebauten Stücks in builtin_id; je Mandant gibt es höchstens
-- eine. Löschen stellt den Auslieferungszustand wieder her. Die Kennung wird
-- nur beim Anlegen gesetzt (kein UPDATE-Recht auf die Spalte).

ALTER TABLE openwacht.sensor_templates ADD COLUMN builtin_id text
    CONSTRAINT sensor_templates_builtin_id_check CHECK (builtin_id ~ '^[a-z0-9][a-z0-9-]{0,62}$');
CREATE UNIQUE INDEX sensor_templates_builtin ON openwacht.sensor_templates (tenant_id, builtin_id)
    WHERE builtin_id IS NOT NULL;
GRANT INSERT (builtin_id) ON openwacht.sensor_templates TO openwacht_app;

ALTER TABLE openwacht.sensor_template_sets ADD COLUMN builtin_id text
    CONSTRAINT sensor_template_sets_builtin_id_check CHECK (builtin_id ~ '^[a-z0-9][a-z0-9-]{0,62}$');
CREATE UNIQUE INDEX sensor_template_sets_builtin ON openwacht.sensor_template_sets (tenant_id, builtin_id)
    WHERE builtin_id IS NOT NULL;
GRANT INSERT (builtin_id) ON openwacht.sensor_template_sets TO openwacht_app;
