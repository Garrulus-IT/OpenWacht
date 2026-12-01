-- SPDX-License-Identifier: AGPL-3.0-only

-- 1.0.17: Wandanzeige, Ansicht „Relief“. Jeder Ort ist eine Stelle in einer
-- Ebene; Probleme türmen dort Höhenlinien auf. Die Liste der erlaubten
-- Ansichten aus Migration 0073 bekommt den neuen Wert.

ALTER TABLE openwacht.displays DROP CONSTRAINT displays_view_check;
ALTER TABLE openwacht.displays ADD CONSTRAINT displays_view_check
    CHECK (view IN ('sonne', 'lageplan', 'plakat', 'fokus', 'relief'));
