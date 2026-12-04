-- SPDX-License-Identifier: AGPL-3.0-only
--
-- 1.0.20: SNMPv3 mit MD5 und DES.
--
-- Manche Geräte (z. B. Access Points) können SNMPv3 nur mit MD5 als
-- Authentifizierung und DES als Verschlüsselung (RFC 3414). Bisher blieb
-- für sie nur v2c, also gar keine Verschlüsselung und eine Community im
-- Klartext. MD5/DES ist schwach, aber besser als v2c: Ohne Passwort lassen
-- sich Anfragen weiterhin nicht fälschen, und das Mitlesen kostet Aufwand.
-- Die Oberfläche kennzeichnet solche Zugangsdaten als schwach.
--
-- Weiter nur authPriv; 3DES und Stufen ohne Verschlüsselung bleiben
-- abgelehnt. Die Spalten-Checks aus 0017 (snmp_sources) und 0034
-- (snmp_profiles) werden um 'md5' bzw. 'des' erweitert; die Namen sind die,
-- die PostgreSQL für die Spalten-Checks vergeben hat.

ALTER TABLE openwacht.snmp_sources DROP CONSTRAINT snmp_sources_v3_auth_check;
ALTER TABLE openwacht.snmp_sources ADD CONSTRAINT snmp_sources_v3_auth_check
    CHECK (v3_auth IN ('sha', 'sha224', 'sha256', 'sha384', 'sha512', 'md5'));
ALTER TABLE openwacht.snmp_sources DROP CONSTRAINT snmp_sources_v3_priv_check;
ALTER TABLE openwacht.snmp_sources ADD CONSTRAINT snmp_sources_v3_priv_check
    CHECK (v3_priv IN ('aes', 'aes192', 'aes256', 'aes192c', 'aes256c', 'des'));

ALTER TABLE openwacht.snmp_profiles DROP CONSTRAINT snmp_profiles_v3_auth_check;
ALTER TABLE openwacht.snmp_profiles ADD CONSTRAINT snmp_profiles_v3_auth_check
    CHECK (v3_auth IN ('sha', 'sha224', 'sha256', 'sha384', 'sha512', 'md5'));
ALTER TABLE openwacht.snmp_profiles DROP CONSTRAINT snmp_profiles_v3_priv_check;
ALTER TABLE openwacht.snmp_profiles ADD CONSTRAINT snmp_profiles_v3_priv_check
    CHECK (v3_priv IN ('aes', 'aes192', 'aes256', 'aes192c', 'aes256c', 'des'));
