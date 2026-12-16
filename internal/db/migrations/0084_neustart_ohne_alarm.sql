-- SPDX-License-Identifier: AGPL-3.0-only

-- 0084: Neustart ohne Alarm (1.0.22, Wunsch des Betreibers).
--
-- Ein Neustart ist kein Problem. Die Zentrale meldet einen an der Laufzeit
-- erkannten Neustart nicht mehr als Warnung (er steht weiter als „Neustart
-- erkannt vor …“ an der Quelle). Die Standard-Trap-Regeln für coldStart und
-- warmStart schreiben den Trap nur noch ins Trap-Protokoll („ignore“).
--
-- Bestehende Standardregeln werden umgestellt, aber nur, solange sie noch so
-- aussehen wie angelegt (Name, OID, Aktion „warn“, keine Bedingung, kein
-- Gerät, keine Gruppe): Eine von Hand angepasste Regel bleibt, wie sie ist.
-- Offene Zustände dieser Regeln enden sofort.

WITH r AS (
    UPDATE openwacht.snmp_trap_rules
       SET action = 'ignore'
     WHERE action = 'warn' AND key_oid IS NULL AND vb_oid IS NULL AND device_id IS NULL AND group_id IS NULL
       AND (name, trap_oid) IN (('Neustart (coldStart)', '1.3.6.1.6.3.1.1.5.1'), ('Neustart (warmStart)', '1.3.6.1.6.3.1.1.5.2'))
    RETURNING id
)
UPDATE openwacht.snmp_trap_state s
   SET expires_at = now()
  FROM r
 WHERE s.rule_id = r.id AND (s.expires_at IS NULL OR s.expires_at > now());
