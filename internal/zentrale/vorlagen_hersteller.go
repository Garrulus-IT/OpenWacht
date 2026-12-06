// SPDX-License-Identifier: AGPL-3.0-only

package zentrale

// 1.0.17: Vorlagensätze für die gängigen Hersteller. Erzeugt aus den MIBs der
// Hersteller (MIB-Sammlung von LibreNMS): jede OID mit snmptranslate aufgelöst,
// jeder Zustandswert gegen die Aufzählung der MIB geprüft. An keinem Gerät
// gemessen. Änderungen wie bei den übrigen Sätzen von Hand; neue OIDs vorher
// gegen die MIB prüfen (snmptranslate -On / -Td).

var herstellerSaetze = []vorlagenSatz{
	mitHersteller("Allgemein (Standard-MIBs)", newSetModelle("satz-std-usv", "USV (Standard-MIB, RFC 1628)", "Jede USV mit der Standard-MIB UPS-MIB (RFC 1628), etwa Riello, Socomec, Delta, AEG, Online USV, Eaton und APC mit eingeschalteter RFC-1628-MIB. Ohne Modellbindung: nur auf USVs anwenden. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", nil, []satzEintrag{
		{"USV: Batteriezustand", "snmp_oid", `{"oid":"1.3.6.1.2.1.33.1.2.1","zusammenfassung":"anzahl_ungleich","vergleichswert":2,"kritisch_ueber":0}`, "upsBatteryStatus 2 = normal; 3 = schwach, 4 = leer", 60},
		{"USV: Batteriebetrieb", "snmp_oid", `{"oid":"1.3.6.1.2.1.33.1.4.1","zusammenfassung":"anzahl_gleich","vergleichswert":5,"kritisch_ueber":0}`, "upsOutputSource 5 = Batterie (Netzausfall); 3 = normal, 4 = Bypass", 60},
		{"USV: Ladung", "snmp_oid", `{"oid":"1.3.6.1.2.1.33.1.2.4.0","einheit":"%","warnung_unter":80,"kritisch_unter":50}`, "upsEstimatedChargeRemaining in Prozent", 300},
		{"USV: Restlaufzeit", "snmp_oid", `{"oid":"1.3.6.1.2.1.33.1.2.3.0","faktor":60,"einheit":"s","warnung_unter":900,"kritisch_unter":300}`, "upsEstimatedMinutesRemaining (Minuten), angezeigt in Sekunden", 300},
		{"USV: Last", "snmp_oid", `{"oid":"1.3.6.1.2.1.33.1.4.4.1.5","zusammenfassung":"maximum","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "upsOutputPercentLoad, höchste Phase", 300},
		{"USV: Batterietemperatur", "snmp_oid", `{"oid":"1.3.6.1.2.1.33.1.2.7.0","einheit":"°C","warnung_ueber":35,"kritisch_ueber":45,"fehlt_ok":true}`, "upsBatteryTemperature; nicht jede USV liefert sie", 300},
		{"USV: Alarme", "snmp_oid", `{"oid":"1.3.6.1.2.1.33.1.6.1.0","warnung_ueber":0}`, "upsAlarmsPresent: Zahl der anstehenden Alarme der USV", 60},
	})),
	mitHersteller("Allgemein (Standard-MIBs)", newSetModelle("satz-std-drucker", "Drucker (Printer-MIB)", "Jeder Netzwerkdrucker mit Printer-MIB (RFC 3805) und Host-Resources: HP, Kyocera, Ricoh, Canon, Brother, Konica Minolta, Xerox, Lexmark, Epson, OKI, Sharp. Ohne Modellbindung: nur auf Drucker anwenden. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", nil, []satzEintrag{
		{"Drucker: Zustand", "snmp_oid", `{"oid":"1.3.6.1.2.1.25.3.2.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":5,"kritisch_ueber":0}`, "hrDeviceStatus 5 = down (gestört); 2 = läuft, 3 = Warnung", 300},
		{"Drucker: Warnungen", "snmp_oid", `{"oid":"1.3.6.1.2.1.25.3.2.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":3,"warnung_ueber":0}`, "hrDeviceStatus 3 = Warnung (z. B. Toner fast leer, Papier fehlt)", 300},
		{"Drucker: Verbrauchsmaterial leer", "snmp_oid", `{"oid":"1.3.6.1.2.1.43.11.1.1.9","zusammenfassung":"anzahl_gleich","vergleichswert":0,"warnung_ueber":0}`, "prtMarkerSuppliesLevel: Zahl der Toner, Trommeln und Behälter mit Füllstand 0", 900},
		{"Drucker: Klappe offen", "snmp_oid", `{"oid":"1.3.6.1.2.1.43.6.1.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":3,"warnung_ueber":0}`, "prtCoverStatus 3 = Klappe offen", 300},
		{"Drucker: Seitenzähler", "snmp_oid", `{"oid":"1.3.6.1.2.1.43.10.2.1.4","zusammenfassung":"summe"}`, "prtMarkerLifeCount, Summe aller Druckwerke (nur Anzeige)", 3600},
	})),
	mitHersteller("Allgemein (Standard-MIBs)", newSetModelle("satz-std-linux", "Linux (Net-SNMP)", "Linux, Proxmox VE, Synology, QNAP, pfSense, OPNsense und andere Systeme mit dem Agent Net-SNMP (snmpd). Plattenfüllstand nur mit „includeAllDisks 10%“ oder „disk /“ in der snmpd.conf. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", nil, []satzEintrag{
		{"Linux: CPU frei", "snmp_oid", `{"oid":"1.3.6.1.4.1.2021.11.11.0","einheit":"%","warnung_unter":15,"kritisch_unter":5}`, "ssCpuIdle: freie Rechenzeit in Prozent (Mittel der letzten Minute)", 60},
		{"Linux: Last (5 min)", "snmp_oid", `{"oid":"1.3.6.1.4.1.2021.10.1.5.2","faktor":0.01}`, "laLoadInt.2: Load Average über 5 Minuten (nur Anzeige; Schwelle nach Zahl der Kerne setzen)", 300},
		{"Linux: Speicher frei", "snmp_oid", `{"oid":"1.3.6.1.4.1.2021.4.6.0","faktor":0.001,"einheit":"MB"}`, "memAvailReal in kB, angezeigt in MB (nur Anzeige; Schwelle nach Ausbau setzen)", 300},
		{"Linux: Platte voll", "snmp_oid", `{"oid":"1.3.6.1.4.1.2021.9.1.9","zusammenfassung":"maximum","einheit":"%","warnung_ueber":85,"kritisch_ueber":95}`, "dskPercent, vollstes Dateisystem; braucht disk-Zeilen in der snmpd.conf", 300},
		{"Linux: Fehler", "snmp_oid", `{"oid":"1.3.6.1.4.1.2021.9.1.100","zusammenfassung":"anzahl_gleich","vergleichswert":1,"warnung_ueber":0}`, "dskErrorFlag 1 = Dateisystem unter dem Grenzwert der snmpd.conf", 300},
	})),
	mitHersteller("Allgemein (Standard-MIBs)", newSetModelle("satz-std-windows", "Windows (SNMP-Dienst)", "Windows Server und Clients mit dem Windows-Feature „SNMP-Dienst“ (Host-Resources-MIB). Für Dienste, Prozesse und Leistungsindikatoren ist der OpenWacht-Agent besser. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.311.", "Windows Version"}, []satzEintrag{
		{"Windows: CPU", "snmp_oid", `{"oid":"1.3.6.1.2.1.25.3.3.1.2","zusammenfassung":"maximum","einheit":"%","warnung_ueber":90,"kritisch_ueber":98}`, "hrProcessorLoad, am stärksten belasteter Kern (Mittel der letzten Minute)", 60},
		{"Windows: Geräte gestört", "snmp_oid", `{"oid":"1.3.6.1.2.1.25.3.2.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":5,"warnung_ueber":0}`, "hrDeviceStatus 5 = down", 300},
		{"Windows: Prozesse", "snmp_oid", `{"oid":"1.3.6.1.2.1.25.1.6.0"}`, "hrSystemProcesses (nur Anzeige)", 300},
		{"Windows: Benutzer", "snmp_oid", `{"oid":"1.3.6.1.2.1.25.1.5.0"}`, "hrSystemNumUsers: angemeldete Benutzer (nur Anzeige)", 300},
	})),
	mitHersteller("APC (Schneider Electric)", newSetModelle("satz-apc-usv", "APC Smart-UPS (Network Management Card)", "APC Smart-UPS, Symmetra und Easy UPS mit Network Management Card (PowerNet-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.318."}, []satzEintrag{
		{"APC: Batteriezustand", "snmp_oid", `{"oid":"1.3.6.1.4.1.318.1.1.1.2.1.1","zusammenfassung":"anzahl_ungleich","vergleichswert":2,"kritisch_ueber":0}`, "upsBasicBatteryStatus 2 = normal; 3 = schwach, 4 = Fehler, 5 = keine Batterie", 60},
		{"APC: Batteriebetrieb", "snmp_oid", `{"oid":"1.3.6.1.4.1.318.1.1.1.4.1.1","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "upsBasicOutputStatus 3 = auf Batterie (Netzausfall)", 60},
		{"APC: Batterie tauschen", "snmp_oid", `{"oid":"1.3.6.1.4.1.318.1.1.1.2.2.4","zusammenfassung":"anzahl_gleich","vergleichswert":2,"warnung_ueber":0}`, "upsAdvBatteryReplaceIndicator 2 = Batterie tauschen", 3600},
		{"APC: Ladung", "snmp_oid", `{"oid":"1.3.6.1.4.1.318.1.1.1.2.2.1.0","einheit":"%","warnung_unter":80,"kritisch_unter":50}`, "upsAdvBatteryCapacity in Prozent", 300},
		{"APC: Restlaufzeit", "snmp_oid", `{"oid":"1.3.6.1.4.1.318.1.1.1.2.2.3.0","faktor":0.01,"einheit":"s","warnung_unter":900,"kritisch_unter":300}`, "upsAdvBatteryRunTimeRemaining (TimeTicks), angezeigt in Sekunden", 300},
		{"APC: Last", "snmp_oid", `{"oid":"1.3.6.1.4.1.318.1.1.1.4.2.3.0","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "upsAdvOutputLoad in Prozent der Nennleistung", 300},
		{"APC: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.318.1.1.1.2.2.2.0","einheit":"°C","warnung_ueber":35,"kritisch_ueber":45}`, "upsAdvBatteryTemperature (innen)", 300},
		{"APC: Selbsttest", "snmp_oid", `{"oid":"1.3.6.1.4.1.318.1.1.1.7.2.3","zusammenfassung":"anzahl_gleich","vergleichswert":2,"warnung_ueber":0}`, "upsAdvTestDiagnosticsResults 2 = letzter Selbsttest fehlgeschlagen", 3600},
		{"APC: Firmware", "snmp_oid", `{"oid":"1.3.6.1.4.1.318.1.1.1.1.2.1.0","text_zeigen":true}`, "upsAdvIdentFirmwareRevision (nur Anzeige)", 3600},
	})),
	mitHersteller("Eaton", newSetModelle("satz-eaton-usv", "Eaton USV (Network-M2/ConnectUPS)", "Eaton 5P, 5PX, 9PX, 9SX, 93PM und ältere Powerware mit Netzwerkkarte (XUPS-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.534."}, []satzEintrag{
		{"Eaton: Batteriebetrieb", "snmp_oid", `{"oid":"1.3.6.1.4.1.534.1.4.5","zusammenfassung":"anzahl_gleich","vergleichswert":5,"kritisch_ueber":0}`, "xupsOutputSource 5 = Batterie (Netzausfall); 3 = normal", 60},
		{"Eaton: Batterie defekt", "snmp_oid", `{"oid":"1.3.6.1.4.1.534.1.2.7","zusammenfassung":"anzahl_gleich","vergleichswert":1,"kritisch_ueber":0}`, "xupsBatteryFailure 1 = ja", 300},
		{"Eaton: Batterietest", "snmp_oid", `{"oid":"1.3.6.1.4.1.534.1.8.2","zusammenfassung":"anzahl_gleich","vergleichswert":3,"warnung_ueber":0}`, "xupsTestBatteryStatus 3 = letzter Batterietest fehlgeschlagen", 3600},
		{"Eaton: Ladung", "snmp_oid", `{"oid":"1.3.6.1.4.1.534.1.2.4.0","einheit":"%","warnung_unter":80,"kritisch_unter":50}`, "xupsBatCapacity in Prozent", 300},
		{"Eaton: Restlaufzeit", "snmp_oid", `{"oid":"1.3.6.1.4.1.534.1.2.1.0","einheit":"s","warnung_unter":900,"kritisch_unter":300}`, "xupsBatTimeRemaining in Sekunden", 300},
		{"Eaton: Last", "snmp_oid", `{"oid":"1.3.6.1.4.1.534.1.4.1","zusammenfassung":"maximum","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "xupsOutputLoad, höchste Phase", 300},
		{"Eaton: Alarme", "snmp_oid", `{"oid":"1.3.6.1.4.1.534.1.7.1.0","warnung_ueber":0}`, "xupsAlarms: Zahl der anstehenden Alarme", 60},
		{"Eaton: Umgebungstemperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.534.1.6.1.0","einheit":"°C","warnung_ueber":35,"kritisch_ueber":45,"fehlt_ok":true}`, "xupsEnvAmbientTemp; nur mit Fühler", 300},
	})),
	mitHersteller("CyberPower", newSetModelle("satz-cyberpower-usv", "CyberPower USV (RMCARD)", "CyberPower-USV mit Netzwerkkarte RMCARD (CPS-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.3808."}, []satzEintrag{
		{"CyberPower: Batteriezustand", "snmp_oid", `{"oid":"1.3.6.1.4.1.3808.1.1.1.2.1.1","zusammenfassung":"anzahl_ungleich","vergleichswert":2,"kritisch_ueber":0}`, "upsBaseBatteryStatus 2 = normal; 3 = schwach, 4 = keine Batterie", 60},
		{"CyberPower: Batteriebetrieb", "snmp_oid", `{"oid":"1.3.6.1.4.1.3808.1.1.1.4.1.1","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "upsBaseOutputStatus 3 = auf Batterie", 60},
		{"CyberPower: Batterie tauschen", "snmp_oid", `{"oid":"1.3.6.1.4.1.3808.1.1.1.2.2.5","zusammenfassung":"anzahl_gleich","vergleichswert":2,"warnung_ueber":0}`, "upsAdvanceBatteryReplaceIndicator 2 = tauschen", 3600},
		{"CyberPower: Ladung", "snmp_oid", `{"oid":"1.3.6.1.4.1.3808.1.1.1.2.2.1.0","einheit":"%","warnung_unter":80,"kritisch_unter":50}`, "upsAdvanceBatteryCapacity in Prozent", 300},
		{"CyberPower: Restlaufzeit", "snmp_oid", `{"oid":"1.3.6.1.4.1.3808.1.1.1.2.2.4.0","faktor":0.01,"einheit":"s","warnung_unter":900,"kritisch_unter":300}`, "upsAdvanceBatteryRunTimeRemaining (TimeTicks), angezeigt in Sekunden", 300},
		{"CyberPower: Last", "snmp_oid", `{"oid":"1.3.6.1.4.1.3808.1.1.1.4.2.3.0","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "upsAdvanceOutputLoad in Prozent", 300},
		{"CyberPower: Eingangsspannung", "snmp_oid", `{"oid":"1.3.6.1.4.1.3808.1.1.1.3.2.1.0","faktor":0.1,"einheit":"V"}`, "upsAdvanceInputLineVoltage in 0,1 V (nur Anzeige)", 300},
	})),
	mitHersteller("Synology", newSetModelle("satz-synology-nas", "Synology NAS (DSM)", "Synology DiskStation und RackStation mit DSM (SYNOLOGY-SYSTEM/DISK/RAID-MIB). DSM meldet sich als Linux, deshalb ohne Modellbindung: nur auf Synology anwenden. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", nil, []satzEintrag{
		{"Synology: System", "snmp_oid", `{"oid":"1.3.6.1.4.1.6574.1.1","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "systemStatus 2 = Volume ausgefallen", 300},
		{"Synology: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.6574.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "powerStatus 2 = ein Netzteil ausgefallen", 300},
		{"Synology: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.6574.1.4.1","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "systemFanStatus 2 = Lüfter ausgefallen", 300},
		{"Synology: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.6574.1.2.0","einheit":"°C","warnung_ueber":55,"kritisch_ueber":65}`, "temperature: Gerätetemperatur", 300},
		{"Synology: RAID", "snmp_oid", `{"oid":"1.3.6.1.4.1.6574.3.1.1.3","zusammenfassung":"maximum","warnung_ueber":1,"kritisch_ueber":10}`, "raidStatus: 1 = normal, 2–10 = Reparatur/Umbau (Warnung), 11 = degraded, 12 = crashed", 300},
		{"Synology: Platten defekt", "snmp_oid", `{"oid":"1.3.6.1.4.1.6574.2.1.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":5,"kritisch_ueber":0}`, "diskStatus 5 = Platte beschädigt", 300},
		{"Synology: Plattenzustand", "snmp_oid", `{"oid":"1.3.6.1.4.1.6574.2.1.1.13","zusammenfassung":"anzahl_ungleich","vergleichswert":1,"warnung_ueber":0}`, "diskHealthStatus (ab DSM 7.1) ungleich 1: Warnung, kritisch oder fällt aus; ältere DSM ohne Zeilen", 900},
		{"Synology: Plattentemperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.6574.2.1.1.6","zusammenfassung":"maximum","einheit":"°C","warnung_ueber":50,"kritisch_ueber":60}`, "diskTemperature, wärmste Platte", 300},
		{"Synology: Update verfügbar", "snmp_oid", `{"oid":"1.3.6.1.4.1.6574.1.5.4","zusammenfassung":"anzahl_gleich","vergleichswert":1,"warnung_ueber":0}`, "upgradeAvailable 1 = neue DSM-Version bereit", 86400},
		{"Synology: DSM-Version", "snmp_oid", `{"oid":"1.3.6.1.4.1.6574.1.5.3.0","text_zeigen":true}`, "version (nur Anzeige)", 3600},
	})),
	mitHersteller("QNAP", newSetModelle("satz-qnap-nas", "QNAP NAS (QTS/QuTS)", "QNAP-NAS mit QTS 4.4 oder neuer bzw. QuTS hero (NAS-MIB, Zweig storageSystemEx). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.24681."}, []satzEintrag{
		{"QNAP: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.24681.1.4.1.1.1.1.2.2.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":-1,"kritisch_ueber":0}`, "systemFanStatus -1 = ausgefallen", 300},
		{"QNAP: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.24681.1.4.1.1.1.1.3.2.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":-1,"kritisch_ueber":0}`, "systemPowerStatus -1 = ausgefallen", 300},
		{"QNAP: Platten SMART", "snmp_oid", `{"oid":"1.3.6.1.4.1.24681.1.4.1.1.1.1.5.2.1.5","zusammenfassung":"maximum","warnung_ueber":0,"kritisch_ueber":1}`, "diskSmartInfo 0 = gut, 1 = Warnung, 2 = auffällig", 900},
		{"QNAP: Platten Fehler", "snmp_oid", `{"oid":"1.3.6.1.4.1.24681.1.4.1.1.1.1.5.2.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":-1,"kritisch_ueber":0}`, "diskSmartInfo -1 = Fehler", 900},
		{"QNAP: Plattentemperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.24681.1.4.1.1.1.1.5.2.1.6","zusammenfassung":"maximum","einheit":"°C","warnung_ueber":50,"kritisch_ueber":60}`, "diskTemperture (so geschrieben in der MIB), wärmste Platte", 300},
		{"QNAP: CPU-Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.24681.1.4.1.1.1.1.4.2.0","einheit":"°C","warnung_ueber":75,"kritisch_ueber":85}`, "cpuTemp", 300},
		{"QNAP: Systemtemperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.24681.1.4.1.1.1.1.1.2.1.7","zusammenfassung":"maximum","einheit":"°C","warnung_ueber":50,"kritisch_ueber":60}`, "enclosureSystemTemp", 300},
	})),
	mitHersteller("iXsystems", newSetModelle("satz-truenas", "TrueNAS (CORE/SCALE)", "TrueNAS CORE und SCALE mit eingeschaltetem SNMP-Dienst (FREENAS-MIB). Für CPU und Speicher zusätzlich „Linux (Net-SNMP)“. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"TrueNAS", "FreeNAS", "1.3.6.1.4.1.50536."}, []satzEintrag{
		{"TrueNAS: Pools", "snmp_oid", `{"oid":"1.3.6.1.4.1.50536.1.1.1.1.7","zusammenfassung":"maximum","warnung_ueber":0,"kritisch_ueber":1}`, "zpoolHealth 0 = online, 1 = degraded, 2 und höher = faulted/offline/unavail/removed", 300},
		{"TrueNAS: ARC-Trefferquote", "snmp_oid", `{"oid":"1.3.6.1.4.1.50536.1.4.9.0","einheit":"%"}`, "zfsArcCacheHitRatio (nur Anzeige)", 300},
	})),
	mitHersteller("Dell", newSetModelle("satz-dell-idrac", "Dell PowerEdge (iDRAC)", "Dell PowerEdge über SNMP des iDRAC 7, 8, 9 (IDRAC-MIB). Zustände: 3 = OK, 4 = Warnung, 5 und höher = kritisch. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.674.10892.5", "Remote Access Controller"}, []satzEintrag{
		{"Dell: Gesamtzustand", "snmp_oid", `{"oid":"1.3.6.1.4.1.674.10892.5.2.1.0","warnung_ueber":3,"kritisch_ueber":4}`, "globalSystemStatus", 60},
		{"Dell: Speicher-Subsystem", "snmp_oid", `{"oid":"1.3.6.1.4.1.674.10892.5.2.3.0","warnung_ueber":3,"kritisch_ueber":4}`, "globalStorageStatus: Controller, Platten, virtuelle Laufwerke", 300},
		{"Dell: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.674.10892.5.4.600.12.1.5","zusammenfassung":"maximum","warnung_ueber":3,"kritisch_ueber":4}`, "powerSupplyStatus, schlechtestes Netzteil", 300},
		{"Dell: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.674.10892.5.4.700.12.1.5","zusammenfassung":"maximum","warnung_ueber":3,"kritisch_ueber":4}`, "coolingDeviceStatus, schlechtester Lüfter", 300},
		{"Dell: Temperaturfühler", "snmp_oid", `{"oid":"1.3.6.1.4.1.674.10892.5.4.700.20.1.5","zusammenfassung":"maximum","warnung_ueber":3,"kritisch_ueber":4}`, "temperatureProbeStatus (Grenzen des iDRAC)", 300},
		{"Dell: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.674.10892.5.4.700.20.1.6","zusammenfassung":"maximum","faktor":0.1,"einheit":"°C"}`, "temperatureProbeReading in 0,1 °C, wärmster Fühler (nur Anzeige; Grenzen prüft der iDRAC)", 300},
		{"Dell: Arbeitsspeicher", "snmp_oid", `{"oid":"1.3.6.1.4.1.674.10892.5.4.1100.50.1.5","zusammenfassung":"maximum","warnung_ueber":3,"kritisch_ueber":4}`, "memoryDeviceStatus", 300},
		{"Dell: Prozessoren", "snmp_oid", `{"oid":"1.3.6.1.4.1.674.10892.5.4.1100.30.1.5","zusammenfassung":"maximum","warnung_ueber":3,"kritisch_ueber":4}`, "processorDeviceStatus", 300},
		{"Dell: Platten", "snmp_oid", `{"oid":"1.3.6.1.4.1.674.10892.5.5.1.20.130.4.1.24","zusammenfassung":"maximum","warnung_ueber":3,"kritisch_ueber":4}`, "physicalDiskComponentStatus", 300},
		{"Dell: Virtuelle Laufwerke", "snmp_oid", `{"oid":"1.3.6.1.4.1.674.10892.5.5.1.20.140.1.1.20","zusammenfassung":"maximum","warnung_ueber":3,"kritisch_ueber":4}`, "virtualDiskComponentStatus", 300},
		{"Dell: CMOS-Batterie", "snmp_oid", `{"oid":"1.3.6.1.4.1.674.10892.5.4.600.50.1.5","zusammenfassung":"maximum","warnung_ueber":3,"kritisch_ueber":4}`, "systemBatteryStatus", 3600},
		{"Dell: iDRAC-Firmware", "snmp_oid", `{"oid":"1.3.6.1.4.1.674.10892.5.1.1.8.0","text_zeigen":true}`, "racFirmwareVersion (nur Anzeige)", 3600},
	})),
	mitHersteller("HPE", newSetModelle("satz-hpe-ilo", "HPE ProLiant (iLO)", "HPE ProLiant über SNMP des iLO 4, 5, 6 (CPQHLTH-, CPQIDA-MIB). Zustände: 2 = OK, 3 = beeinträchtigt, 4 = ausgefallen. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.232."}, []satzEintrag{
		{"HPE: Gesamtzustand", "snmp_oid", `{"oid":"1.3.6.1.4.1.232.6.1.3.0","warnung_ueber":2,"kritisch_ueber":3}`, "cpqHeMibCondition", 60},
		{"HPE: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.232.6.2.6.1.0","warnung_ueber":2,"kritisch_ueber":3}`, "cpqHeThermalCondition", 300},
		{"HPE: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.232.6.2.6.7.1.9","zusammenfassung":"maximum","warnung_ueber":2,"kritisch_ueber":3}`, "cpqHeFltTolFanCondition, schlechtester Lüfter", 300},
		{"HPE: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.232.6.2.9.3.1.4","zusammenfassung":"maximum","warnung_ueber":2,"kritisch_ueber":3}`, "cpqHeFltTolPowerSupplyCondition", 300},
		{"HPE: Arbeitsspeicher", "snmp_oid", `{"oid":"1.3.6.1.4.1.232.6.2.14.13.1.20","zusammenfassung":"maximum","warnung_ueber":2,"kritisch_ueber":3}`, "cpqHeResMem2ModuleCondition (4 = Modul unbekannt, beeinträchtigt)", 300},
		{"HPE: Systembatterie", "snmp_oid", `{"oid":"1.3.6.1.4.1.232.6.2.17.2.1.4","zusammenfassung":"maximum","warnung_ueber":2,"kritisch_ueber":3}`, "cpqHeSysBatteryCondition (Smart Storage Battery)", 3600},
		{"HPE: Höchste Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.232.6.2.6.8.1.4","zusammenfassung":"maximum","einheit":"°C"}`, "cpqHeTemperatureCelsius, wärmster Fühler (nur Anzeige; Grenzen prüft der iLO)", 300},
		{"HPE: Array-Controller", "snmp_oid", `{"oid":"1.3.6.1.4.1.232.3.2.2.1.1.6","zusammenfassung":"maximum","warnung_ueber":2,"kritisch_ueber":3}`, "cpqDaCntlrCondition", 300},
		{"HPE: Logische Laufwerke", "snmp_oid", `{"oid":"1.3.6.1.4.1.232.3.2.3.1.1.11","zusammenfassung":"maximum","warnung_ueber":2,"kritisch_ueber":3}`, "cpqDaLogDrvCondition", 300},
		{"HPE: Platten", "snmp_oid", `{"oid":"1.3.6.1.4.1.232.3.2.5.1.1.37","zusammenfassung":"maximum","warnung_ueber":2,"kritisch_ueber":3}`, "cpqDaPhyDrvCondition", 300},
	})),
	mitHersteller("Fujitsu", newSetModelle("satz-fujitsu-irmc", "Fujitsu PRIMERGY (iRMC)", "Fujitsu PRIMERGY über SNMP des iRMC S4, S5, S6 (FSC-SERVERCONTROL2-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.231.", "iRMC", "Primergy"}, []satzEintrag{
		{"Fujitsu: Gesamtzustand", "snmp_oid", `{"oid":"1.3.6.1.4.1.231.2.10.2.2.10.8.1","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "sc2AgentStatus 3 = Fehler", 60},
		{"Fujitsu: Warnung", "snmp_oid", `{"oid":"1.3.6.1.4.1.231.2.10.2.2.10.8.1","zusammenfassung":"anzahl_gleich","vergleichswert":2,"warnung_ueber":0}`, "sc2AgentStatus 2 = Warnung", 60},
		{"Fujitsu: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.231.2.10.2.2.10.5.2.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":4,"kritisch_ueber":0}`, "sc2fanStatus 4 = ausgefallen", 300},
		{"Fujitsu: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.231.2.10.2.2.10.6.2.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":4,"kritisch_ueber":0}`, "sc2PowerSupplyStatus 4 = ausgefallen", 300},
		{"Fujitsu: Temperatur kritisch", "snmp_oid", `{"oid":"1.3.6.1.4.1.231.2.10.2.2.10.5.1.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":7,"kritisch_ueber":0}`, "sc2tempSensorStatus 7 = kritisch zu heiß", 300},
		{"Fujitsu: Höchste Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.231.2.10.2.2.10.5.1.1.6","zusammenfassung":"maximum","einheit":"°C"}`, "sc2tempCurrentTemperature, wärmster Fühler (nur Anzeige)", 300},
		{"Fujitsu: Komponenten", "snmp_oid", `{"oid":"1.3.6.1.4.1.231.2.10.2.2.10.8.3.1.8","zusammenfassung":"anzahl_gleich","vergleichswert":5,"kritisch_ueber":0}`, "sc2cssSensorStatus 5 = Ausfall (Customer Self Service)", 300},
	})),
	mitHersteller("Lenovo", newSetModelle("satz-lenovo-xcc", "Lenovo ThinkSystem (XCC)", "Lenovo ThinkSystem über SNMP des XClarity Controller (LENOVO-XCC-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.19046."}, []satzEintrag{
		{"Lenovo: Gesamtzustand", "snmp_oid", `{"oid":"1.3.6.1.4.1.19046.11.1.1.4.1.0","warnung_unter":255,"kritisch_unter":4}`, "systemHealthStat: 255 = normal, 4 = Warnung, 2 = kritisch, 0 = nicht behebbar", 60},
		{"Lenovo: Temperaturen", "snmp_oid", `{"oid":"1.3.6.1.4.1.19046.11.1.1.1.2.1.3","zusammenfassung":"maximum","einheit":"°C"}`, "tempReading, wärmster Fühler (nur Anzeige; Grenzen prüft der XCC)", 300},
	})),
	mitHersteller("VMware (Broadcom)", newSetModelle("satz-vmware-esxi", "VMware ESXi", "VMware ESXi mit eingeschaltetem SNMP-Agent (esxcli system snmp set --enable true). Hardware besser über iDRAC, iLO, iRMC oder XCC. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.6876."}, []satzEintrag{
		{"ESXi: CPU", "snmp_oid", `{"oid":"1.3.6.1.2.1.25.3.3.1.2","zusammenfassung":"maximum","einheit":"%","warnung_ueber":90,"kritisch_ueber":98}`, "hrProcessorLoad, am stärksten belasteter Kern", 60},
		{"ESXi: VMs", "snmp_oid", `{"oid":"1.3.6.1.4.1.6876.2.1.1.6","zusammenfassung":"anzahl"}`, "vmwVmTable: Zahl der VMs (nur Anzeige)", 300},
		{"ESXi: Version", "snmp_oid", `{"oid":"1.3.6.1.4.1.6876.1.2.0","text_zeigen":true}`, "vmwProdVersion (nur Anzeige)", 3600},
		{"ESXi: Build", "snmp_oid", `{"oid":"1.3.6.1.4.1.6876.1.4.0","text_zeigen":true}`, "vmwProdBuild (nur Anzeige)", 3600},
	})),
	mitHersteller("Supermicro", newSetModelle("satz-supermicro-bmc", "Supermicro (BMC)", "Supermicro-Server über SNMP des BMC (ATEN-IPMI-MIB). Der BMC liefert über SNMP keinen Gesamtzustand und keine Zustände der Fühler; volle Überwachung nur über Redfish. Plattenfehler nur mit Broadcom/LSI-Controller. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.21317.", "1.3.6.1.4.1.10876."}, []satzEintrag{
		{"Supermicro: Eingeschaltet", "snmp_oid", `{"oid":"1.3.6.1.4.1.21317.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":0,"warnung_ueber":0}`, "powerStatus 0 = Server aus (Warnung), 1 = an", 300},
		{"Supermicro: Platten vor Ausfall", "snmp_oid", `{"oid":"1.3.6.1.4.1.21317.1.7.2.1.14","zusammenfassung":"summe","warnung_ueber":0}`, "predictedFailCount aller Platten (SMART sagt Ausfall voraus)", 900},
		{"Supermicro: Medienfehler", "snmp_oid", `{"oid":"1.3.6.1.4.1.21317.1.7.2.1.15","zusammenfassung":"summe"}`, "mediaErrCount aller Platten (nur Anzeige; steigt er, Platte prüfen)", 900},
		{"Supermicro: BMC-Version", "snmp_oid", `{"oid":"1.3.6.1.4.1.21317.1.5.1.0"}`, "bmcMajorVesion (so geschrieben in der MIB, nur Anzeige)", 3600},
	})),
	mitHersteller("Huawei / xFusion", newSetModelle("satz-huawei-ibmc", "Huawei/xFusion FusionServer (iBMC)", "Huawei- bzw. xFusion-FusionServer über SNMP des iBMC (HUAWEI-SERVER-IBMC-MIB). 1 = OK, 2 = gering, 3 = schwer, 4 = kritisch. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.2011.2.235."}, []satzEintrag{
		{"iBMC: Gesamtzustand", "snmp_oid", `{"oid":"1.3.6.1.4.1.2011.2.235.1.1.1.1.0","warnung_ueber":1,"kritisch_ueber":2}`, "systemHealth", 60},
		{"iBMC: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.2011.2.235.1.1.8.50.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":4,"kritisch_ueber":0}`, "fanStatus 4 = kritisch", 300},
		{"iBMC: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.2011.2.235.1.1.6.50.1.7","zusammenfassung":"anzahl_gleich","vergleichswert":4,"kritisch_ueber":0}`, "powerSupplyStatus 4 = kritisch", 300},
		{"iBMC: Platten", "snmp_oid", `{"oid":"1.3.6.1.4.1.2011.2.235.1.1.18.50.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":4,"kritisch_ueber":0}`, "hardDiskStatus 4 = kritisch", 300},
		{"iBMC: Arbeitsspeicher", "snmp_oid", `{"oid":"1.3.6.1.4.1.2011.2.235.1.1.16.50.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":4,"kritisch_ueber":0}`, "memoryStatus 4 = kritisch", 300},
	})),
	mitHersteller("Cisco", newSetModelle("satz-cisco-cimc", "Cisco UCS C-Serie (CIMC)", "Cisco UCS C-Serie über SNMP des CIMC (CISCO-UNIFIED-COMPUTING-MIBs). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"Cisco Integrated Management Controller"}, []satzEintrag{
		{"CIMC: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.719.1.15.56.1.7","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "cucsEquipmentPsuOperState 2 = nicht betriebsfähig", 300},
		{"CIMC: Netzteile beeinträchtigt", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.719.1.15.56.1.7","zusammenfassung":"anzahl_gleich","vergleichswert":3,"warnung_ueber":0}`, "cucsEquipmentPsuOperState 3 = beeinträchtigt", 300},
		{"CIMC: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.719.1.15.12.1.9","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "cucsEquipmentFanOperState 2 = nicht betriebsfähig", 300},
		{"CIMC: Platten", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.719.1.45.4.1.9","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "cucsStorageLocalDiskOperability 2 = nicht betriebsfähig", 300},
		{"CIMC: Mainboard", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.719.1.9.6.1.8","zusammenfassung":"anzahl_ungleich","vergleichswert":1,"warnung_ueber":0}`, "cucsComputeBoardOperState ungleich 1 (betriebsfähig)", 300},
	})),
	mitHersteller("Fortinet", newSetModelle("satz-fortinet-fortigate", "FortiGate", "Fortinet FortiGate mit FortiOS (FORTINET-FORTIGATE-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.12356.101.1.", "1.3.6.1.4.1.12356.15."}, []satzEintrag{
		{"FortiGate: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.12356.101.4.1.3.0","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "fgSysCpuUsage", 60},
		{"FortiGate: Speicher", "snmp_oid", `{"oid":"1.3.6.1.4.1.12356.101.4.1.4.0","einheit":"%","warnung_ueber":80,"kritisch_ueber":90}`, "fgSysMemUsage; ab etwa 88 % geht FortiOS in den Conserve Mode", 60},
		{"FortiGate: Sitzungen", "snmp_oid", `{"oid":"1.3.6.1.4.1.12356.101.4.1.8.0"}`, "fgSysSesCount (nur Anzeige)", 300},
		{"FortiGate: Hardware-Alarme", "snmp_oid", `{"oid":"1.3.6.1.4.1.12356.101.4.3.2.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":1,"kritisch_ueber":0}`, "fgHwSensorEntAlarmStatus 1 = Fühler im Alarm (Temperatur, Lüfter, Netzteil)", 300},
		{"FortiGate: VPN-Tunnel getrennt", "snmp_oid", `{"oid":"1.3.6.1.4.1.12356.101.12.2.2.1.20","zusammenfassung":"anzahl_gleich","vergleichswert":1,"warnung_ueber":0}`, "fgVpnTunEntStatus 1 = IPsec-Phase-2 getrennt", 300},
		{"FortiGate: HA-Abgleich", "snmp_oid", `{"oid":"1.3.6.1.4.1.12356.101.13.2.1.1.12","zusammenfassung":"anzahl_gleich","vergleichswert":0,"warnung_ueber":0}`, "fgHaStatsSyncStatus 0 = Cluster-Mitglied nicht abgeglichen (ohne Cluster keine Zeilen)", 300},
		{"FortiGate: Version", "snmp_oid", `{"oid":"1.3.6.1.4.1.12356.101.4.1.1.0","text_zeigen":true}`, "fgSysVersion (nur Anzeige)", 3600},
	})),
	mitHersteller("Palo Alto Networks", newSetModelle("satz-paloalto-panos", "Palo Alto PAN-OS", "Palo Alto Networks Firewalls mit PAN-OS (PAN-COMMON-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.25461.", "Palo Alto Networks"}, []satzEintrag{
		{"PAN-OS: Sitzungstabelle", "snmp_oid", `{"oid":"1.3.6.1.4.1.25461.2.1.2.3.1.0","einheit":"%","warnung_ueber":80,"kritisch_ueber":90}`, "panSessionUtilization: Füllstand der Sitzungstabelle", 60},
		{"PAN-OS: Sitzungen", "snmp_oid", `{"oid":"1.3.6.1.4.1.25461.2.1.2.3.3.0"}`, "panSessionActive (nur Anzeige)", 300},
		{"PAN-OS: GlobalProtect", "snmp_oid", `{"oid":"1.3.6.1.4.1.25461.2.1.2.5.1.1.0","einheit":"%","warnung_ueber":80,"fehlt_ok":true}`, "panGPGWUtilizationPct: Auslastung des GlobalProtect-Gateways", 300},
		{"PAN-OS: HA-Zustand", "snmp_oid", `{"oid":"1.3.6.1.4.1.25461.2.1.2.1.11.0","text_zeigen":true}`, "panSysHAState (active/passive, nur Anzeige)", 300},
		{"PAN-OS: Version", "snmp_oid", `{"oid":"1.3.6.1.4.1.25461.2.1.2.1.1.0","text_zeigen":true}`, "panSysSwVersion (nur Anzeige)", 3600},
		{"PAN-OS: Threat-Signaturen", "snmp_oid", `{"oid":"1.3.6.1.4.1.25461.2.1.2.1.9.0","text_zeigen":true}`, "panSysThreatVersion (nur Anzeige)", 3600},
	})),
	mitHersteller("Check Point", newSetModelle("satz-checkpoint-gaia", "Check Point Gaia", "Check Point Security Gateways mit Gaia (CHECKPOINT-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.2620."}, []satzEintrag{
		{"Check Point: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.2620.1.6.7.5.1.5","zusammenfassung":"maximum","einheit":"%","warnung_ueber":85,"kritisch_ueber":95}`, "multiProcUsage, am stärksten belasteter Kern", 60},
		{"Check Point: Verbindungen", "snmp_oid", `{"oid":"1.3.6.1.4.1.2620.1.1.25.3.0"}`, "fwNumConn (nur Anzeige)", 300},
		{"Check Point: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.2620.1.6.7.8.2.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":1,"kritisch_ueber":0}`, "fanSpeedSensorStatus 1 = außerhalb des Bereichs (nur Appliances)", 300},
		{"Check Point: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.2620.1.6.7.8.1.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":1,"kritisch_ueber":0}`, "tempertureSensorStatus (so geschrieben in der MIB) 1 = außerhalb des Bereichs", 300},
		{"Check Point: Cluster", "snmp_oid", `{"oid":"1.3.6.1.4.1.2620.1.5.101.0","warnung_ueber":0,"fehlt_ok":true}`, "haStatCode: 0 = OK, sonst Problem im ClusterXL", 300},
		{"Check Point: Version", "snmp_oid", `{"oid":"1.3.6.1.4.1.2620.1.6.4.1.0","text_zeigen":true}`, "svnVersion (nur Anzeige)", 3600},
	})),
	mitHersteller("Sophos", newSetModelle("satz-sophos-sfos", "Sophos Firewall (SFOS)", "Sophos Firewall (XG, XGS) mit SFOS (SFOS-FIREWALL-MIB). Die alte Sophos UTM ist Linux: „Linux (Net-SNMP)“. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.2604."}, []satzEintrag{
		{"Sophos: Speicher", "snmp_oid", `{"oid":"1.3.6.1.4.1.2604.5.1.2.5.2.0","einheit":"%","warnung_ueber":85,"kritisch_ueber":95}`, "sfosMemoryPercentUsage", 60},
		{"Sophos: Swap", "snmp_oid", `{"oid":"1.3.6.1.4.1.2604.5.1.2.5.4.0","einheit":"%","warnung_ueber":50,"kritisch_ueber":80}`, "sfosSwapPercentUsage", 300},
		{"Sophos: Platte", "snmp_oid", `{"oid":"1.3.6.1.4.1.2604.5.1.2.4.2.0","einheit":"%","warnung_ueber":85,"kritisch_ueber":95}`, "sfosDiskPercentUsage", 300},
		{"Sophos: IPsec-Dienst", "snmp_oid", `{"oid":"1.3.6.1.4.1.2604.5.1.3.15","zusammenfassung":"anzahl_gleich","vergleichswert":5,"kritisch_ueber":0}`, "sfosIPSecVpnService 5 = abgestürzt", 300},
		{"Sophos: Virenschutz", "snmp_oid", `{"oid":"1.3.6.1.4.1.2604.5.1.3.6","zusammenfassung":"anzahl_gleich","vergleichswert":5,"kritisch_ueber":0}`, "sfosAVService 5 = abgestürzt", 300},
		{"Sophos: HA", "snmp_oid", `{"oid":"1.3.6.1.4.1.2604.5.1.4.4","zusammenfassung":"anzahl_gleich","vergleichswert":4,"kritisch_ueber":0}`, "sfosDeviceCurrentHAState 4 = fehlerhaft", 300},
		{"Sophos: Lizenz", "snmp_oid", `{"oid":"1.3.6.1.4.1.2604.5.1.5.1.1","zusammenfassung":"anzahl_gleich","vergleichswert":4,"warnung_ueber":0}`, "sfosBaseFWLicRegStatus 4 = Basislizenz abgelaufen", 86400},
		{"Sophos: Benutzer", "snmp_oid", `{"oid":"1.3.6.1.4.1.2604.5.1.2.6.0"}`, "sfosLiveUsersCount (nur Anzeige)", 300},
		{"Sophos: Version", "snmp_oid", `{"oid":"1.3.6.1.4.1.2604.5.1.1.3.0","text_zeigen":true}`, "sfosDeviceFWVersion (nur Anzeige)", 3600},
	})),
	mitHersteller("SonicWall", newSetModelle("satz-sonicwall", "SonicWall (SonicOS)", "SonicWall-Firewalls mit SonicOS (SONICWALL-FIREWALL-IP-STATISTICS-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.8741."}, []satzEintrag{
		{"SonicWall: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.8741.1.3.1.3.0","einheit":"%","warnung_ueber":85,"kritisch_ueber":95}`, "sonicCurrentCPUUtil", 60},
		{"SonicWall: Speicher", "snmp_oid", `{"oid":"1.3.6.1.4.1.8741.1.3.1.4.0","einheit":"%","warnung_ueber":85,"kritisch_ueber":95}`, "sonicCurrentRAMUtil", 60},
		{"SonicWall: Verbindungen", "snmp_oid", `{"oid":"1.3.6.1.4.1.8741.1.3.1.2.0"}`, "sonicCurrentConnCacheEntries (nur Anzeige; Höchstwert siehe sonicMaxConnCacheEntries)", 300},
	})),
	mitHersteller("Zyxel", newSetModelle("satz-zyxel-zld", "Zyxel USG/ZyWALL/ATP (ZLD)", "Zyxel-Firewalls USG, USG FLEX, ATP und ZyWALL mit ZLD (ZYXEL-ZYWALL-ZLD-COMMON-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.890.1.6.", "1.3.6.1.4.1.890.1.15."}, []satzEintrag{
		{"Zyxel: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.890.1.6.22.1.1.0","einheit":"%","warnung_ueber":85,"kritisch_ueber":95}`, "sysCPUUsage", 60},
		{"Zyxel: Speicher", "snmp_oid", `{"oid":"1.3.6.1.4.1.890.1.6.22.1.2.0","einheit":"%","warnung_ueber":85,"kritisch_ueber":95}`, "sysRAMUsage", 60},
	})),
	mitHersteller("Cisco", newSetModelle("satz-cisco-ios", "Cisco Catalyst/ISR (IOS, IOS-XE)", "Cisco Catalyst-Switche und ISR-Router mit IOS oder IOS-XE (CISCO-ENVMON-, CISCO-PROCESS-, CISCO-STACKWISE-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.9.1.", "Cisco IOS Software"}, []satzEintrag{
		{"Cisco: CPU (5 min)", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.109.1.1.1.1.8","zusammenfassung":"maximum","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "cpmCPUTotal5minRev, höchste CPU (Stack: höchstes Mitglied)", 300},
		{"Cisco: Netzteile kritisch", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.13.1.5.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "ciscoEnvMonSupplyState 3 = kritisch", 300},
		{"Cisco: Netzteile ausgefallen", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.13.1.5.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":6,"kritisch_ueber":0}`, "ciscoEnvMonSupplyState 6 = arbeitet nicht", 300},
		{"Cisco: Lüfter kritisch", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.13.1.4.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "ciscoEnvMonFanState 3 = kritisch", 300},
		{"Cisco: Lüfter ausgefallen", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.13.1.4.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":6,"kritisch_ueber":0}`, "ciscoEnvMonFanState 6 = arbeitet nicht", 300},
		{"Cisco: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.13.1.3.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":2,"warnung_ueber":0}`, "ciscoEnvMonTemperatureState 2 = Warnung", 300},
		{"Cisco: Temperatur kritisch", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.13.1.3.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "ciscoEnvMonTemperatureState 3 = kritisch", 300},
		{"Cisco: Stack", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.500.1.2.1.1.6","zusammenfassung":"anzahl_ungleich","vergleichswert":4,"warnung_ueber":0}`, "cswSwitchState ungleich 4 (ready); ohne Stack keine Zeilen", 300},
		{"Cisco: PoE-Ports im Fehler", "snmp_oid", `{"oid":"1.3.6.1.2.1.105.1.1.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":4,"warnung_ueber":0}`, "pethPsePortDetectionStatus 4 = fault", 300},
	})),
	mitHersteller("Cisco", newSetModelle("satz-cisco-business", "Cisco Business/Small Business (CBS, Catalyst 1x00)", "Cisco Business 220/250/350, Small Business SG und Catalyst 1200/1300 (CISCOSB-MIBs). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.9.6.1.", "Catalyst 1200", "Catalyst 1300"}, []satzEintrag{
		{"Cisco SB: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.6.1.101.1.8.0","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "rlCpuUtilDuringLastMinute (101 = nicht gemessen)", 60},
		{"Cisco SB: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.6.1.101.83.1.1.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "rlEnvMonFanState 3 = kritisch", 300},
		{"Cisco SB: Lüfter ausgefallen", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.6.1.101.83.1.1.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":6,"kritisch_ueber":0}`, "rlEnvMonFanState 6 = arbeitet nicht", 300},
		{"Cisco SB: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.6.1.101.83.1.2.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "rlEnvMonSupplyState 3 = kritisch", 300},
		{"Cisco SB: Netzteile ausgefallen", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.6.1.101.83.1.2.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":6,"kritisch_ueber":0}`, "rlEnvMonSupplyState 6 = arbeitet nicht", 300},
	})),
	mitHersteller("Juniper Networks", newSetModelle("satz-juniper-junos", "Juniper (Junos)", "Juniper EX, QFX, SRX und MX mit Junos (JUNIPER-MIB, JUNIPER-ALARM-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.2636."}, []satzEintrag{
		{"Junos: Roter Alarm", "snmp_oid", `{"oid":"1.3.6.1.4.1.2636.3.4.2.3.1","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "jnxRedAlarmState 3 = ein (schwerer Alarm)", 60},
		{"Junos: Gelber Alarm", "snmp_oid", `{"oid":"1.3.6.1.4.1.2636.3.4.2.2.1","zusammenfassung":"anzahl_gleich","vergleichswert":3,"warnung_ueber":0}`, "jnxYellowAlarmState 3 = ein (leichter Alarm)", 60},
		{"Junos: Komponenten aus", "snmp_oid", `{"oid":"1.3.6.1.4.1.2636.3.1.13.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":6,"warnung_ueber":0}`, "jnxOperatingState 6 = down (Netzteil, Lüfter, Modul)", 300},
		{"Junos: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.2636.3.1.13.1.7","zusammenfassung":"maximum","einheit":"°C","warnung_ueber":65,"kritisch_ueber":75}`, "jnxOperatingTemp, wärmste Komponente", 300},
		{"Junos: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.2636.3.1.13.1.8","zusammenfassung":"maximum","einheit":"%","warnung_ueber":85,"kritisch_ueber":95}`, "jnxOperatingCPU, höchste Routing-Engine bzw. FPC", 60},
	})),
	mitHersteller("HPE Aruba Networking", newSetModelle("satz-aruba-cx", "Aruba CX (AOS-CX)", "HPE Aruba Networking CX 4100i, 6000, 6100, 6200, 6300, 6400, 8xxx mit AOS-CX (ARUBAWIRED-MIBs). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.47196.4.1.1.1"}, []satzEintrag{
		{"Aruba CX: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.47196.4.1.1.3.11.5.1.1.10","zusammenfassung":"anzahl_gleich","vergleichswert":5,"kritisch_ueber":0}`, "arubaWiredFanStateEnum 5 = Fehler", 300},
		{"Aruba CX: Netzteil Eingang", "snmp_oid", `{"oid":"1.3.6.1.4.1.47196.4.1.1.3.11.2.1.1.11","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "arubaWiredPSUStateEnum 3 = Fehler am Eingang (Strom weg)", 300},
		{"Aruba CX: Netzteil Ausgang", "snmp_oid", `{"oid":"1.3.6.1.4.1.47196.4.1.1.3.11.2.1.1.11","zusammenfassung":"anzahl_gleich","vergleichswert":4,"kritisch_ueber":0}`, "arubaWiredPSUStateEnum 4 = Fehler am Ausgang (Netzteil defekt)", 300},
		{"Aruba CX: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.47196.4.1.1.3.11.3.1.1.7","zusammenfassung":"maximum","faktor":0.001,"einheit":"°C","warnung_ueber":65,"kritisch_ueber":75}`, "arubaWiredTempSensorTemperature in m°C, wärmster Fühler", 300},
		{"Aruba CX: PoE-Ports im Fehler", "snmp_oid", `{"oid":"1.3.6.1.2.1.105.1.1.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":4,"warnung_ueber":0}`, "pethPsePortDetectionStatus 4 = fault", 300},
	})),
	mitHersteller("HPE", newSetModelle("satz-hpe-comware", "HPE FlexNetwork/H3C (Comware)", "HPE FlexNetwork (5130, 5140, 5510, 5710, 5940 u. a.) und H3C mit Comware (HH3C-MIBs). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.25506."}, []satzEintrag{
		{"Comware: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.25506.8.35.9.1.1.1.2","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "hh3cDevMFanStatus 2 = ausgefallen", 300},
		{"Comware: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.25506.8.35.9.1.2.1.2","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "hh3cDevMPowerStatus 2 = ausgefallen", 300},
		{"Comware: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.25506.2.6.1.1.1.1.6","zusammenfassung":"maximum","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "hh3cEntityExtCpuUsage, höchstes Modul", 60},
		{"Comware: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.25506.2.6.1.1.1.1.12","zusammenfassung":"maximum","einheit":"°C","warnung_ueber":65,"kritisch_ueber":75}`, "hh3cEntityExtTemperature, wärmstes Modul (65535 = ohne Fühler)", 300},
	})),
	mitHersteller("Dell", newSetModelle("satz-dell-os10", "Dell Networking (OS10)", "Dell EMC PowerSwitch S- und Z-Serie mit SmartFabric OS10 (DELLEMC-OS10-CHASSIS-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.674.11000.5000.100.2."}, []satzEintrag{
		{"OS10: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.674.11000.5000.100.4.1.2.2.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":8,"kritisch_ueber":0}`, "os10FanTrayOperStatus 8 = ausgefallen", 300},
		{"OS10: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.674.11000.5000.100.4.1.2.1.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":8,"kritisch_ueber":0}`, "os10PowerSupplyOperStatus 8 = ausgefallen", 300},
		{"OS10: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.674.11000.5000.100.4.1.1.3.1.11","zusammenfassung":"maximum","einheit":"°C","warnung_ueber":65,"kritisch_ueber":75}`, "os10ChassisTemp", 300},
	})),
	mitHersteller("Dell", newSetModelle("satz-dell-os9", "Dell Networking (OS9/FTOS)", "Dell Networking S- und Z-Serie mit OS9 (FTOS, DELL-NETWORKING-CHASSIS-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.6027.1."}, []satzEintrag{
		{"OS9: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.6027.3.26.1.4.7.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "dellNetFanTrayOperStatus 2 = aus", 300},
		{"OS9: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.6027.3.26.1.4.6.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "dellNetPowerSupplyOperStatus 2 = aus", 300},
		{"OS9: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.6027.3.26.1.4.4.1.5","zusammenfassung":"maximum","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "dellNetCpuUtil5Min", 300},
		{"OS9: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.6027.3.26.1.3.4.1.13","zusammenfassung":"maximum","einheit":"°C","warnung_ueber":65,"kritisch_ueber":75}`, "dellNetStackUnitTemp, wärmste Einheit", 300},
	})),
	mitHersteller("Netgear", newSetModelle("satz-netgear", "Netgear Smart/Managed (M4250, M4300, GS7xx)", "Netgear Managed- und Smart-Switche mit Fastpath-Firmware (NETGEAR-BOXSERVICES-PRIVATE-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.4526."}, []satzEintrag{
		{"Netgear: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.4526.10.43.1.6.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "boxServicesFanItemState 3 = ausgefallen", 300},
		{"Netgear: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.4526.10.43.1.7.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "boxServicesPowSupplyItemState 3 = ausgefallen", 300},
		{"Netgear: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.4526.10.43.1.8.1.4","zusammenfassung":"maximum","warnung_ueber":1,"kritisch_ueber":2}`, "boxServicesTempSensorState 1 = normal, 2 = Warnung, 3 = kritisch, 4 = Abschaltung", 300},
		{"Netgear: Höchste Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.4526.10.43.1.8.1.5","zusammenfassung":"maximum","einheit":"°C"}`, "boxServicesTempSensorTemperature (nur Anzeige)", 300},
		{"Netgear: PoE-Ports im Fehler", "snmp_oid", `{"oid":"1.3.6.1.2.1.105.1.1.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":4,"warnung_ueber":0}`, "pethPsePortDetectionStatus 4 = fault", 300},
	})),
	mitHersteller("Ubiquiti", newSetModelle("satz-ubiquiti-edgeswitch", "Ubiquiti EdgeSwitch/UniFi Switch", "Ubiquiti EdgeSwitch und ältere UniFi-Switche mit Fastpath-Firmware (EdgeSwitch-BOXSERVICES-PRIVATE-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.4413.", "EdgeSwitch"}, []satzEintrag{
		{"Ubiquiti: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.4413.1.1.43.1.6.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "boxServicesFanItemState 3 = ausgefallen", 300},
		{"Ubiquiti: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.4413.1.1.43.1.7.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "boxServicesPowSupplyItemState 3 = ausgefallen", 300},
		{"Ubiquiti: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.4413.1.1.43.1.8.1.4","zusammenfassung":"maximum","warnung_ueber":1,"kritisch_ueber":2}`, "boxServicesTempSensorState 1 = normal, 2 = Warnung, 3 = kritisch", 300},
		{"Ubiquiti: PoE-Ports im Fehler", "snmp_oid", `{"oid":"1.3.6.1.2.1.105.1.1.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":4,"warnung_ueber":0}`, "pethPsePortDetectionStatus 4 = fault", 300},
	})),
	mitHersteller("MikroTik", newSetModelle("satz-mikrotik", "MikroTik (RouterOS)", "MikroTik-Router und -Switche mit RouterOS (MIKROTIK-MIB). Welche Werte es gibt, hängt stark vom Modell ab; fehlende Werte zählen als OK. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.14988.1"}, []satzEintrag{
		{"MikroTik: Netzteil", "snmp_oid", `{"oid":"1.3.6.1.4.1.14988.1.1.3.15","zusammenfassung":"anzahl_gleich","vergleichswert":0,"kritisch_ueber":0}`, "mtxrHlPowerSupplyState 0 = Netzteil gestört (nur Geräte mit zwei Netzteilen)", 300},
		{"MikroTik: Zweites Netzteil", "snmp_oid", `{"oid":"1.3.6.1.4.1.14988.1.1.3.16","zusammenfassung":"anzahl_gleich","vergleichswert":0,"warnung_ueber":0}`, "mtxrHlBackupPowerSupplyState 0 = gestört", 300},
		{"MikroTik: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.14988.1.1.3.17.0","einheit":"RPM","kritisch_unter":300,"erst_nach_anlauf":true,"fehlt_ok":true}`, "mtxrHlFanSpeed1; kritisch, wenn der Lüfter lief und steht", 300},
		{"MikroTik: Version", "snmp_oid", `{"oid":"1.3.6.1.4.1.14988.1.1.4.4.0","text_zeigen":true}`, "mtxrLicVersion (nur Anzeige)", 3600},
	})),
	mitHersteller("D-Link", newSetModelle("satz-dlink", "D-Link DGS/DXS", "D-Link Managed-Switche DGS-1250, DGS-3xxx, DXS mit DLINKSW-ENTITY-EXT-MIB (neuere Firmware). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.171."}, []satzEintrag{
		{"D-Link: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.171.14.5.1.1.2.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "dEntityExtEnvFanStatus 2 = Fehler", 300},
		{"D-Link: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.171.14.5.1.1.3.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "dEntityExtEnvPowerStatus 2 = ausgefallen", 300},
		{"D-Link: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.171.14.5.1.1.1.1.7","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "dEntityExtEnvTempStatus 2 = außerhalb", 300},
		{"D-Link: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.171.14.5.1.7.1.5","zusammenfassung":"maximum","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "dEntityExtCpuUtilFiveMinutes", 300},
	})),
	mitHersteller("TP-Link", newSetModelle("satz-tplink-jetstream", "TP-Link JetStream/Omada", "TP-Link JetStream- und Omada-Switche (TPLINK-MIBs), sysObjectID 1.3.6.1.4.1.11863.5.x; Omada-Access-Points (11863.3.x) bekommen den Satz nicht, sie liefern nur Standardwerte. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.11863.5."}, []satzEintrag{
		{"TP-Link: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.11863.6.4.1.1.1.1.4","zusammenfassung":"maximum","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "tpSysMonitorCpu5Minutes", 300},
		{"TP-Link: Speicher", "snmp_oid", `{"oid":"1.3.6.1.4.1.11863.6.4.1.2.1.1.2","zusammenfassung":"maximum","einheit":"%","warnung_ueber":85,"kritisch_ueber":95}`, "tpSysMonitorMemoryUtilization", 300},
		{"TP-Link: PoE-Leistung", "snmp_oid", `{"oid":"1.3.6.1.4.1.11863.6.56.1.1.1.3.0","faktor":0.1,"einheit":"W","fehlt_ok":true}`, "tpSystemPowerConsumption in 0,1 W (nur Anzeige)", 300},
		{"TP-Link: PoE-Ports im Fehler", "snmp_oid", `{"oid":"1.3.6.1.2.1.105.1.1.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":4,"warnung_ueber":0}`, "pethPsePortDetectionStatus 4 = fault", 300},
		{"TP-Link: PoE-Reserve", "snmp_oid", `{"oid":"1.3.6.1.4.1.11863.6.56.1.1.1.4.0","faktor":0.1,"einheit":"W","warnung_unter":30,"kritisch_unter":10,"fehlt_ok":true}`, "tpSystemPowerRemain in 0,1 W: noch verfügbare PoE-Leistung", 300},
	})),
	// 1.0.20: Omada-Modelle (Philipp, 04.12.2026). sysObjectID an je einem Gerät gemessen
	// (Bericht OIDs TP-Link Omada); die privaten Werte stammen aus TPLINK-SYSMONITOR-MIB und
	// TPLINK-POWER-OVER-ETHERNET-MIB, ungemessen, weil das Lesen vor 11863 abbrach.
	mitHersteller("TP-Link", newSetModelle("satz-tplink-sx3016f", "TP-Link Omada SX3016F", "Omada-Aggregations-Switch SX3016F (16 × 10G SFP+, ohne PoE), sysObjectID 11863.5.354 gemessen. CPU und Speicher aus TPLINK-SYSMONITOR-MIB, ungemessen. 10G-Ports melden ifSpeed als Höchstwert; die Geschwindigkeit kommt aus ifHighSpeed.", []string{"1.3.6.1.4.1.11863.5.354"}, tplinkOmadaSwitch(false))),
	mitHersteller("TP-Link", newSetModelle("satz-tplink-sg3428xpp-m2", "TP-Link Omada SG3428XPP-M2", "Omada-Switch SG3428XPP-M2 (24 × 2,5G PoE++, 4 × 10G SFP+), sysObjectID 11863.5.402 gemessen. CPU, Speicher und PoE aus den TP-Link-MIBs, ungemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.11863.5.402"}, tplinkOmadaSwitch(true))),
	mitHersteller("TP-Link", newSetModelle("satz-tplink-sg3210xhp-m2", "TP-Link Omada SG3210XHP-M2", "Omada-Switch SG3210XHP-M2 (8 × 2,5G PoE+, 2 × 10G SFP+), sysObjectID 11863.5.398 gemessen. CPU, Speicher und PoE aus den TP-Link-MIBs, ungemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.11863.5.398"}, tplinkOmadaSwitch(true))),
	// 1.0.20: Omada-Access-Points (EAP772, EAP723 gemessen): nur Standard-MIBs, keine
	// CPU, kein Funk. eth0 ist bei beiden ifIndex 6 und läuft mit 2,5 Gbit/s; Port 443 lauscht.
	mitHersteller("TP-Link", newSetModelle("satz-tplink-eap", "TP-Link Omada Access Point (EAP)", "Omada-Access-Points wie EAP772 und EAP723 (sysObjectID 11863.3.x, gemessen). Sie liefern über SNMP keine CPU, keinen Speicher und keine Funkwerte; überwacht werden Uplink, seine Geschwindigkeit und die Weboberfläche. Alle Werte an EAP772 und EAP723 gemessen (eth0 = ifIndex 6); andere Modelle ungeprüft.", []string{"1.3.6.1.4.1.11863.3."}, []satzEintrag{
		{"EAP: Uplink eth0", "snmp_oid", `{"oid":"1.3.6.1.2.1.2.2.1.8.6","gleich":"1"}`, "ifOperStatus von eth0 (ifIndex 6) 1 = up", 60},
		{"EAP: Uplink-Geschwindigkeit", "snmp_oid", `{"oid":"1.3.6.1.2.1.2.2.1.5.6","einheit":"bit/s","warnung_unter":1000000000}`, "ifSpeed von eth0; Warnung unter 1 Gbit/s (2,5G-Uplink nur mit 100 M oder 1 G ausgehandelt)", 300},
		{"EAP: Weboberfläche (Port 443)", "tcp", `{"host":"{adresse}","port":443}`, "lauscht auf allen Adressen (gemessen)", 300},
	})),
	// 1.0.20: Omada-Hardware-Controller OC300. Nicht ausgelesen; die APs halten eine
	// TCP-Verbindung zum Controller auf Port 29814 (gemessen an EAP772 und EAP723).
	mitHersteller("TP-Link", newSet("satz-tplink-oc300", "TP-Link Omada Controller (OC300/OC400)", "Omada-Hardware-Controller: Weboberfläche und der Port, über den die Geräte verwaltet werden. Port 29814 zeigten die Access Points als Verbindung zum Controller (gemessen); Port 443 der Weboberfläche ist die Vorgabe (ungeprüft).", []satzEintrag{
		{"Omada: Geräteverwaltung (Port 29814)", "tcp", `{"host":"{adresse}","port":29814}`, "Geräte melden sich hier beim Controller", 60},
		{"Omada: Weboberfläche (Port 443)", "tcp", `{"host":"{adresse}","port":443}`, "Weboberfläche erreichbar", 300},
		{"Omada: Zertifikat Weboberfläche", "tls", `{"host":"{adresse}","port":443,"warnung_tage":30,"kritisch_tage":14}`, "Zertifikat der Weboberfläche", 3600},
	})),
	mitHersteller("Huawei / xFusion", newSetModelle("satz-huawei-vrp", "Huawei (VRP)", "Huawei-Switche (S-Serie, CloudEngine) und -Router mit VRP (HUAWEI-ENTITY-EXTENT-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.2011.2."}, []satzEintrag{
		{"Huawei: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.2011.5.25.31.1.1.1.1.5","zusammenfassung":"maximum","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "hwEntityCpuUsage, höchstes Modul", 60},
		{"Huawei: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.2011.5.25.31.1.1.1.1.11","zusammenfassung":"maximum","einheit":"°C","warnung_ueber":65,"kritisch_ueber":75}`, "hwEntityTemperature, wärmstes Modul", 300},
		{"Huawei: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.2011.5.25.31.1.1.10.1.7","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "hwEntityFanState 2 = gestört", 300},
	})),
	mitHersteller("Allied Telesis", newSetModelle("satz-allied-awplus", "Allied Telesis (AlliedWare Plus)", "Allied Telesis x- und GS-Serie mit AlliedWare Plus (AT-ENVMONv2-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.207."}, []satzEintrag{
		{"Allied: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.207.8.4.4.3.12.1.1.7","zusammenfassung":"anzahl_gleich","vergleichswert":1,"kritisch_ueber":0}`, "atEnvMonv2FanStatus 1 = ausgefallen", 300},
		{"Allied: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.207.8.4.4.3.12.4.2.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":1,"kritisch_ueber":0}`, "atEnvMonv2PsbSensorStatus 1 = ausgefallen", 300},
		{"Allied: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.207.8.4.4.3.12.3.1.7","zusammenfassung":"anzahl_gleich","vergleichswert":1,"kritisch_ueber":0}`, "atEnvMonv2TemperatureStatus 1 = außerhalb", 300},
		{"Allied: Höchste Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.207.8.4.4.3.12.3.1.5","zusammenfassung":"maximum","faktor":0.1,"einheit":"°C"}`, "atEnvMonv2TemperatureCurrent in 0,1 °C (nur Anzeige)", 300},
	})),
	mitHersteller("Ruckus (CommScope)", newSetModelle("satz-ruckus-icx", "Ruckus ICX (FastIron)", "Ruckus ICX 7xxx und 8200 sowie Brocade ICX mit FastIron (FOUNDRY-SN-AGENT-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.1991."}, []satzEintrag{
		{"ICX: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.1991.1.1.1.2.1.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "snChasPwrSupplyOperStatus 3 = ausgefallen", 300},
		{"ICX: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.1991.1.1.1.3.1.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "snChasFanOperStatus 3 = ausgefallen", 300},
		{"ICX: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.1991.1.1.2.13.1.1.4","zusammenfassung":"maximum","faktor":0.5,"einheit":"°C","warnung_ueber":65,"kritisch_ueber":75}`, "snAgentTempValue in 0,5 °C, wärmster Fühler", 300},
		{"ICX: PoE-Ports im Fehler", "snmp_oid", `{"oid":"1.3.6.1.2.1.105.1.1.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":4,"warnung_ueber":0}`, "pethPsePortDetectionStatus 4 = fault", 300},
	})),
	mitHersteller("Extreme Networks", newSetModelle("satz-extreme-exos", "Extreme Networks (EXOS)", "Extreme Networks X-Serie mit ExtremeXOS bzw. Switch Engine (EXTREME-SYSTEM-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.1916."}, []satzEintrag{
		{"Extreme: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.1916.1.1.1.9.1.2","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "extremeFanOperational 2 = steht", 300},
		{"Extreme: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.1916.1.1.1.27.1.2","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "extremePowerSupplyStatus 3 = gesteckt, gestört", 300},
		{"Extreme: Übertemperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.1916.1.1.1.7","zusammenfassung":"anzahl_gleich","vergleichswert":1,"kritisch_ueber":0}`, "extremeOverTemperatureAlarm 1 = Alarm", 300},
		{"Extreme: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.1916.1.1.1.8.0","einheit":"°C"}`, "extremeCurrentTemperature (nur Anzeige)", 300},
	})),
	mitHersteller("LANCOM", newSetModelle("satz-lancom-lcos", "LANCOM Router/Gateways (LCOS)", "LANCOM-Router, VPN-Gateways und WLAN-Controller mit LCOS (LCOS-MIB). LANCOM-Switche siehe die Sätze „LANCOM GS-…“. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.2356.11."}, []satzEintrag{
		{"LCOS: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.2356.11.1.47.3.0","einheit":"%","warnung_ueber":85,"kritisch_ueber":95}`, "lcsStatusHardwareInfoCpuLoadPercent", 60},
		{"LCOS: Speicher frei", "snmp_oid", `{"oid":"1.3.6.1.4.1.2356.11.1.47.5.0","faktor":0.001,"einheit":"MB"}`, "lcsStatusHardwareInfoFreeMemoryKbytes, angezeigt in MB (nur Anzeige)", 300},
		{"LCOS: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.2356.11.1.47.20.0","einheit":"°C","warnung_ueber":70,"kritisch_ueber":80,"fehlt_ok":true}`, "lcsStatusHardwareInfoTemperatureDegrees", 300},
		{"LCOS: VPN-Tunnel", "snmp_oid", `{"oid":"1.3.6.1.4.1.2356.11.1.26.4.0"}`, "lcsStatusVpnTunnel: aufgebaute VPN-Tunnel (nur Anzeige; Untergrenze selbst setzen)", 300},
		{"LCOS: Firmware", "snmp_oid", `{"oid":"1.3.6.1.4.1.2356.11.1.47.9.0","text_zeigen":true}`, "lcsStatusHardwareInfoSwVersion (nur Anzeige)", 3600},
	})),
	// 1.0.20: LANCOM-Router mit VDSL/G.fast und Mobilfunk (Philipp, 04.12.2026: 1803VA,
	// 1926VAG, 1936VAG, auch mit 4G/5G). Ältere Geräte führen den DSL-Status unter
	// Status/VDSL (2356.11.1.75), neuere unter Status/xDSL/VDSL2 (2356.11.1.99.3); deshalb
	// beide, „fehlt: OK“. Zuordnung über den Modellnamen in der Systembeschreibung.
	mitHersteller("LANCOM", newSetModelle("satz-lancom-dsl", "LANCOM VDSL-Router (1803VA, 1926VAG, 1936VAG)", "LANCOM-Router mit VDSL/G.fast: Leitung synchron (Showtime) und Datenrate. Zusammen mit „LANCOM Router/Gateways (LCOS)“ anwenden. Ältere Firmware meldet die Leitung unter Status/VDSL, neuere unter Status/xDSL; was fehlt, bleibt ohne Alarm. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen.", []string{"1803VA", "1926VAG", "1936VAG"}, []satzEintrag{
		{"LANCOM: DSL synchron", "snmp_oid", `{"oid":"1.3.6.1.4.1.2356.11.1.99.3.1.0","gleich":"5","fehlt_ok":true}`, "lcsStatusXdslVdsl2LineState 5 = Showtime (neuere Firmware)", 60},
		{"LANCOM: DSL synchron (alt)", "snmp_oid", `{"oid":"1.3.6.1.4.1.2356.11.1.75.1.0","gleich":"5","fehlt_ok":true}`, "lcsStatusVdslLineState 5 = Showtime (ältere Firmware)", 60},
		{"LANCOM: DSL Datenrate empfangen", "snmp_oid", `{"oid":"1.3.6.1.4.1.2356.11.1.99.3.5.0","faktor":1000,"einheit":"bit/s","fehlt_ok":true}`, "lcsStatusXdslVdsl2DataRateDownstreamKbps in kbit/s, angezeigt in bit/s; Untergrenze selbst setzen", 300},
	})),
	mitHersteller("LANCOM", newSetModelle("satz-lancom-mobilfunk", "LANCOM Mobilfunk-Router (4G/5G)", "LANCOM-Router mit LTE- oder 5G-Modem (z. B. 1926VAG-4G, 1936VAG-5G, 1803VA-5G): Empfang, RSRP, Netz. Zusammen mit „LANCOM Router/Gateways (LCOS)“ anwenden. RSRP gibt es ab LCOS 10.80. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"-4G", "-5G"}, []satzEintrag{
		{"LANCOM: Mobilfunk Empfang", "snmp_oid", `{"oid":"1.3.6.1.4.1.2356.11.1.49.6.0","einheit":"dBm","warnung_unter":-95,"kritisch_unter":-105}`, "lcsStatusModemMobileSignalDbm", 300},
		{"LANCOM: Mobilfunk RSRP", "snmp_oid", `{"oid":"1.3.6.1.4.1.2356.11.1.49.51.0","einheit":"dBm","warnung_unter":-105,"kritisch_unter":-115,"fehlt_ok":true}`, "lcsStatusModemMobileRsrp (ab LCOS 10.80)", 300},
		{"LANCOM: Mobilfunknetz", "snmp_oid", `{"oid":"1.3.6.1.4.1.2356.11.1.49.8.0","text_zeigen":true}`, "lcsStatusModemMobileNetwork (nur Anzeige)", 3600},
		{"LANCOM: Mobilfunk Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.2356.11.1.49.18.0","einheit":"°C","warnung_ueber":75,"kritisch_ueber":85,"fehlt_ok":true}`, "lcsStatusModemMobileTemperatureDegc", 300},
	})),
	// 1.0.20: LANCOM R&S Unified Firewall (LCOS FX). Eine eigene MIB ist nicht belegt;
	// CPU, Speicher und Platten liest OpenWacht über HOST-RESOURCES von selbst.
	mitHersteller("LANCOM", newSetModelle("satz-lancom-uf", "LANCOM Unified Firewall (LCOS FX)", "LANCOM R&S Unified Firewall wie UF-760 mit LCOS FX: Weboberfläche und ihr Zertifikat. CPU, Speicher und Platten kommen über die SNMP-Abfrage des Geräts. Port 3438 ist die Vorgabe der Weboberfläche (ungeprüft). Vorlage, an keinem Gerät gemessen.", []string{"UF-", "LCOS FX", "Unified Firewall"}, []satzEintrag{
		{"UF: Weboberfläche (Port 3438)", "tcp", `{"host":"{adresse}","port":3438}`, "Weboberfläche erreichbar", 300},
		{"UF: Zertifikat Weboberfläche", "tls", `{"host":"{adresse}","port":3438,"warnung_tage":30,"kritisch_tage":14}`, "Zertifikat der Weboberfläche", 3600},
	})),
	// 1.0.20: pfSense und OPNsense mit dem eingebauten bsnmpd (BEGEMOT-PF-MIB). Mit dem
	// net-snmp-Plugin von OPNsense fehlen die pf-Werte; deshalb „fehlt: OK“ bis auf „pf läuft“.
	mitHersteller("pfSense / OPNsense", newSetModelle("satz-pfsense-opnsense", "pfSense / OPNsense", "pfSense und OPNsense (FreeBSD): Paketfilter läuft, Zustandstabelle. Braucht den eingebauten SNMP-Dienst (bsnmpd) mit pf-Modul; das net-snmp-Plugin von OPNsense liefert die pf-Werte nicht. CPU, Speicher und Platten kommen über die SNMP-Abfrage des Geräts. OIDs aus der MIB, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"pfSense", "OPNsense", "FreeBSD"}, []satzEintrag{
		{"pf: Paketfilter läuft", "snmp_oid", `{"oid":"1.3.6.1.4.1.12325.1.200.1.1.1.0","gleich":"1"}`, "pfStatusRunning 1 = an", 60},
		{"pf: Zustände", "snmp_oid", `{"oid":"1.3.6.1.4.1.12325.1.200.1.3.1.0","fehlt_ok":true}`, "pfStateTableCount (nur Anzeige; Obergrenze nach pf: Zustände höchstens setzen)", 300},
		{"pf: Zustände höchstens", "snmp_oid", `{"oid":"1.3.6.1.4.1.12325.1.200.1.5.1.0","fehlt_ok":true}`, "pfLimitsStates, eingestellte Grenze (nur Anzeige)", 3600},
	})),
	mitHersteller("Cisco", newSetModelle("satz-cisco-wlc", "Cisco WLC (AireOS)", "Cisco Wireless LAN Controller mit AireOS (AIRESPACE-MIBs). Catalyst 9800 mit IOS-XE siehe „Cisco Catalyst/ISR“. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.14179.", "Cisco Controller"}, []satzEintrag{
		{"WLC: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.14179.1.1.5.1.0","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "agentCurrentCPUUtilization", 60},
		{"WLC: Access Points", "snmp_oid", `{"oid":"1.3.6.1.4.1.14179.2.2.1.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":1}`, "bsnAPOperationStatus 1 = verbunden: Zahl der APs (Untergrenze selbst setzen)", 300},
	})),
	mitHersteller("HPE Aruba Networking", newSetModelle("satz-aruba-controller", "Aruba Mobility Controller (AOS 8)", "HPE Aruba Mobility Controller und Mobility Conductor mit ArubaOS 8 (WLSX-MIBs). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.14823."}, []satzEintrag{
		{"Aruba: APs getrennt", "snmp_oid", `{"oid":"1.3.6.1.4.1.14823.2.2.1.5.2.1.4.1.19","zusammenfassung":"anzahl_gleich","vergleichswert":2,"warnung_ueber":0}`, "wlanAPStatus 2 = AP getrennt", 300},
		{"Aruba: APs", "snmp_oid", `{"oid":"1.3.6.1.4.1.14823.2.2.1.5.2.1.1.0"}`, "wlsxWlanTotalNumAccessPoints (nur Anzeige)", 300},
	})),
	mitHersteller("Meinberg", newSetModelle("satz-meinberg-lantime", "Meinberg LANTIME", "Meinberg LANTIME-Zeitserver. LTOS 6 und 7 (MBG-SNMP-LTNG-MIB); für LANTIME OS 8 der Sensor „LANTIME OS: Synchron“. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.5597."}, []satzEintrag{
		{"LANTIME: NTP synchron", "snmp_oid", `{"oid":"1.3.6.1.4.1.5597.30.0.2.1","zusammenfassung":"anzahl_gleich","vergleichswert":1,"kritisch_ueber":0}`, "mbgLtNgNtpCurrentState 1 = nicht synchron", 60},
		{"LANTIME: Referenzuhr", "snmp_oid", `{"oid":"1.3.6.1.4.1.5597.30.0.1.2.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":2,"warnung_ueber":0}`, "mbgLtNgRefclockState 2 = Referenzuhr (GPS, DCF77) nicht synchron", 300},
		{"LANTIME: Stratum", "snmp_oid", `{"oid":"1.3.6.1.4.1.5597.30.0.2.2.0","warnung_ueber":2,"fehlt_ok":true}`, "mbgLtNgNtpStratum", 300},
		{"LANTIME OS: Synchron", "snmp_oid", `{"oid":"1.3.6.1.4.1.5597.7.2.4.2.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":0,"kritisch_ueber":0}`, "mbgOsSysrefGlbStateSysSync 0 = nicht synchron (LANTIME OS 8)", 60},
	})),
	mitHersteller("innovaphone", newSetModelle("satz-innovaphone", "innovaphone (IP-PBX/Gateways)", "innovaphone IP811, IP6010, IP0011 und Gateways (INNO-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.6666."}, []satzEintrag{
		{"innovaphone: Leitungen getrennt", "snmp_oid", `{"oid":"1.3.6.1.4.1.6666.1.1.1.2","zusammenfassung":"anzahl_gleich","vergleichswert":1,"warnung_ueber":0}`, "l2State 1 = Schicht 2 einer Schnittstelle getrennt (ISDN, SIP-Registrierung)", 300},
		{"innovaphone: Aktive Kanäle", "snmp_oid", `{"oid":"1.3.6.1.4.1.6666.1.4.1.4","zusammenfassung":"summe"}`, "l3NumBchanActive: belegte Sprachkanäle (nur Anzeige)", 300},
	})),
	mitHersteller("Axis", newSetModelle("satz-axis-kamera", "Axis Netzwerkkameras", "Axis-Kameras und Video-Encoder mit AXIS OS (AXIS-VIDEO-MIB). Nicht jedes Modell hat Netzteil-, Lüfter- und Temperaturfühler. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.368.", "AXIS"}, []satzEintrag{
		{"Axis: Speicher gestört", "snmp_oid", `{"oid":"1.3.6.1.4.1.368.4.1.8.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":2,"warnung_ueber":0}`, "storageDisruptionDetected 2 = SD-Karte bzw. Netzwerkspeicher gestört", 300},
		{"Axis: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.368.4.1.3.1.3","zusammenfassung":"anzahl_ungleich","vergleichswert":1,"warnung_ueber":0}`, "tempSensorStatus ungleich 1 (OK)", 300},
		{"Axis: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.368.4.1.2.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "fanStatus 2 = ausgefallen", 300},
		{"Axis: Netzteil", "snmp_oid", `{"oid":"1.3.6.1.4.1.368.4.1.1.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "powerSupplyStatus 2 = ausgefallen", 300},
		{"Axis: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.368.4.1.100.3.1.0","einheit":"%","warnung_ueber":90,"fehlt_ok":true}`, "deviceCpuUtilization", 300},
	})),
	mitHersteller("F5", newSetModelle("satz-f5-bigip", "F5 BIG-IP", "F5 BIG-IP LTM/ASM (F5-BIGIP-SYSTEM-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.3375.2.1"}, []satzEintrag{
		{"BIG-IP: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.3375.2.1.3.2.1.2.1.2","zusammenfassung":"anzahl_gleich","vergleichswert":0,"kritisch_ueber":0}`, "sysChassisFanStatus 0 = defekt", 300},
		{"BIG-IP: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.3375.2.1.3.2.2.2.1.2","zusammenfassung":"anzahl_gleich","vergleichswert":0,"kritisch_ueber":0}`, "sysChassisPowerSupplyStatus 0 = defekt", 300},
		{"BIG-IP: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.3375.2.1.3.2.3.2.1.2","zusammenfassung":"maximum","einheit":"°C","warnung_ueber":60,"kritisch_ueber":70}`, "sysChassisTempTemperature, wärmster Fühler", 300},
		{"BIG-IP: Konfigurationsabgleich", "snmp_oid", `{"oid":"1.3.6.1.4.1.3375.2.1.14.1.1","zusammenfassung":"anzahl_gleich","vergleichswert":4,"kritisch_ueber":0}`, "sysCmSyncStatusId 4 = Abgleich fehlgeschlagen", 300},
		{"BIG-IP: Failover", "snmp_oid", `{"oid":"1.3.6.1.4.1.3375.2.1.14.3.1","zusammenfassung":"anzahl_gleich","vergleichswert":1,"kritisch_ueber":0}`, "sysCmFailoverStatusId 1 = offline", 300},
		{"BIG-IP: Version", "snmp_oid", `{"oid":"1.3.6.1.4.1.3375.2.1.4.2.0","text_zeigen":true}`, "sysProductVersion (nur Anzeige)", 3600},
	})),
	mitHersteller("Kemp (Progress)", newSetModelle("satz-kemp-loadmaster", "Kemp/Progress LoadMaster", "Kemp LoadMaster (B100-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.12196."}, []satzEintrag{
		{"LoadMaster: Virtuelle Dienste", "snmp_oid", `{"oid":"1.3.6.1.4.1.12196.13.1.1.14","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "vSState 2 = virtueller Dienst außer Betrieb", 60},
		{"LoadMaster: Echte Server", "snmp_oid", `{"oid":"1.3.6.1.4.1.12196.13.2.1.8","zusammenfassung":"anzahl_gleich","vergleichswert":2,"warnung_ueber":0}`, "rSState 2 = Zielserver außer Betrieb", 60},
		{"LoadMaster: Version", "snmp_oid", `{"oid":"1.3.6.1.4.1.12196.13.0.1.0","text_zeigen":true}`, "version (nur Anzeige)", 3600},
	})),
	mitHersteller("Rittal", newSetModelle("satz-rittal-cmc3", "Rittal CMC III", "Rittal CMC III Processing Unit mit angeschlossenen Fühlern (RITTAL-CMC-III-MIB). Die Messwerte der Fühler liegen in einer allgemeinen Variablentabelle; überwacht werden hier die Zustände, die die PU selbst aus ihren Grenzen bildet. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.2606.7", "Rittal CMC III"}, []satzEintrag{
		{"Rittal: Gesamtzustand", "snmp_oid", `{"oid":"1.3.6.1.4.1.2606.7.4.1.1.1.0","warnung_ueber":1,"kritisch_ueber":2}`, "cmcIIIOverallDevStatus: 1 = OK, 2 = Warnung, 3 = Alarm, 5 = Fühler verloren", 60},
		{"Rittal: PU", "snmp_oid", `{"oid":"1.3.6.1.4.1.2606.7.2.1.0","warnung_ueber":1,"kritisch_ueber":2}`, "cmcIIIUnitStatus: 1 = OK, 2 = gestört, 3 = Überlast", 300},
		{"Rittal: Fühler verloren", "snmp_oid", `{"oid":"1.3.6.1.4.1.2606.7.4.1.2.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":4,"kritisch_ueber":0}`, "cmcIIIDevStatus 4 = Fühler verloren", 300},
		{"Rittal: Fühler im Fehler", "snmp_oid", `{"oid":"1.3.6.1.4.1.2606.7.4.1.2.1.6","zusammenfassung":"anzahl_gleich","vergleichswert":6,"kritisch_ueber":0}`, "cmcIIIDevStatus 6 = Fehler", 300},
	})),
	mitHersteller("APC (Schneider Electric)", newSetModelle("satz-apc-netbotz", "NetBotz", "APC NetBotz Rack- und Raumüberwachung, Geräte ab Version 3 (NETBOTZV2-MIB). Zustände: 0 = normal, 2 = Warnung, 3 = Fehler, 4 = kritisch, 5 = Ausfall. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.5528.100.20."}, []satzEintrag{
		{"NetBotz: Gehäuse", "snmp_oid", `{"oid":"1.3.6.1.4.1.5528.100.2.1.1.3","zusammenfassung":"maximum","warnung_ueber":1,"kritisch_ueber":2}`, "enclosureErrorStatus, schlechtester Wert aller Gehäuse und Pods", 60},
		{"NetBotz: Temperaturfühler", "snmp_oid", `{"oid":"1.3.6.1.4.1.5528.100.4.1.1.1.3","zusammenfassung":"maximum","warnung_ueber":1,"kritisch_ueber":2}`, "tempSensorErrorStatus, schlechtester Fühler", 300},
		{"NetBotz: Feuchtefühler", "snmp_oid", `{"oid":"1.3.6.1.4.1.5528.100.4.1.2.1.3","zusammenfassung":"maximum","warnung_ueber":1,"kritisch_ueber":2}`, "humiSensorErrorStatus, schlechtester Fühler", 300},
		{"NetBotz: Kontakte und Melder", "snmp_oid", `{"oid":"1.3.6.1.4.1.5528.100.4.2.10.1.3","zusammenfassung":"maximum","warnung_ueber":1,"kritisch_ueber":2}`, "otherStateSensorErrorStatus (Tür, Leckage, Rauch, Kontakte)", 60},
		{"NetBotz: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.5528.100.4.1.1.1.8","zusammenfassung":"maximum","einheit":"°C","warnung_ueber":30,"kritisch_ueber":35}`, "tempSensorValueInt, wärmster Fühler", 300},
	})),
	mitHersteller("AKCP", newSetModelle("satz-akcp-sensorprobe", "AKCP sensorProbe/securityProbe", "AKCP sensorProbe, securityProbe und SP+ mit Temperatur- und Feuchtefühlern (SPAGENT-MIB). Die Grenzen stellt man am Gerät ein; der Satz zählt die Fühler außerhalb. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.3854."}, []satzEintrag{
		{"AKCP: Temperatur kritisch", "snmp_oid", `{"oid":"1.3.6.1.4.1.3854.1.2.2.1.16.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":4,"kritisch_ueber":0}`, "sensorProbeTempStatus 4 = über kritischer Grenze", 60},
		{"AKCP: Temperatur Warnung", "snmp_oid", `{"oid":"1.3.6.1.4.1.3854.1.2.2.1.16.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":3,"warnung_ueber":0}`, "sensorProbeTempStatus 3 = über Warngrenze", 60},
		{"AKCP: Temperaturfühler gestört", "snmp_oid", `{"oid":"1.3.6.1.4.1.3854.1.2.2.1.16.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":7,"warnung_ueber":0}`, "sensorProbeTempStatus 7 = Fühlerfehler", 300},
		{"AKCP: Feuchte außerhalb", "snmp_oid", `{"oid":"1.3.6.1.4.1.3854.1.2.2.1.17.1.4","zusammenfassung":"anzahl_ungleich","vergleichswert":2,"warnung_ueber":0}`, "sensorProbeHumidityStatus ungleich 2 (normal); 1 = nicht angeschlossen zählt mit", 300},
		{"AKCP: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.3854.1.2.2.1.16.1.3","zusammenfassung":"maximum"}`, "sensorProbeTempDegree, wärmster Fühler in der am Gerät eingestellten Einheit (nur Anzeige)", 300},
	})),
	mitHersteller("HW group", newSetModelle("satz-hwg-ste", "HW group STE2/WLD2", "HW group STE2, STE2 LITE und WLD2 mit Fühlern für Temperatur, Feuchte und Leckage (STE2-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.21796.4.9"}, []satzEintrag{
		{"HWg: Fühler im Alarm", "snmp_oid", `{"oid":"1.3.6.1.4.1.21796.4.9.3.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":5,"kritisch_ueber":0}`, "sensState 5 = Alarm oben (Wasser gemeldet oder Temperatur über Grenze)", 60},
		{"HWg: Fühler im Alarm unten", "snmp_oid", `{"oid":"1.3.6.1.4.1.21796.4.9.3.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":4,"kritisch_ueber":0}`, "sensState 4 = Alarm unten", 60},
		{"HWg: Fühler ungültig", "snmp_oid", `{"oid":"1.3.6.1.4.1.21796.4.9.3.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":0,"warnung_ueber":0}`, "sensState 0 = ungültig (Fühler fehlt oder defekt)", 300},
		{"HWg: Höchster Messwert", "snmp_oid", `{"oid":"1.3.6.1.4.1.21796.4.9.3.1.5","zusammenfassung":"maximum","faktor":0.1}`, "sensValue / 10, höchster Wert aller Fühler (nur Anzeige; Einheit je Fühler)", 300},
	})),
	mitHersteller("Vertiv", newSetModelle("satz-geist-watchdog", "Geist Watchdog/Environet (Vertiv)", "Geist Watchdog 15/100 und Vertiv-Geist-Raumüberwachung mit Firmware 4 (GEIST-V4-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.21239.5."}, []satzEintrag{
		{"Geist: Temperatur intern", "snmp_oid", `{"oid":"1.3.6.1.4.1.21239.5.1.2.1.5","zusammenfassung":"maximum","faktor":0.1,"einheit":"°C","warnung_ueber":30,"kritisch_ueber":35}`, "internalTemp / 10 (Einheit wie am Gerät eingestellt, ab Werk °C)", 300},
		{"Geist: Feuchte intern", "snmp_oid", `{"oid":"1.3.6.1.4.1.21239.5.1.2.1.6","zusammenfassung":"maximum","einheit":"%","warnung_ueber":70,"kritisch_ueber":80}`, "internalHumidity", 300},
		{"Geist: Temperaturfühler", "snmp_oid", `{"oid":"1.3.6.1.4.1.21239.5.1.4.1.5","zusammenfassung":"maximum","faktor":0.1,"einheit":"°C","warnung_ueber":30,"kritisch_ueber":35}`, "tempSensorTemp / 10, wärmster externer Fühler", 300},
	})),
	mitHersteller("Vertiv", newSetModelle("satz-vertiv-geist-pdu", "Vertiv Geist PDU (rPDU)", "Vertiv Geist rPDU und Vertiv-PDUs mit Firmware 5 (VERTIV-V5-MIB). Das Gerät zählt seine aktiven Alarme und Warnungen selbst. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.21239.42.1."}, []satzEintrag{
		{"Vertiv PDU: Alarme", "snmp_oid", `{"oid":"1.3.6.1.4.1.21239.5.2.1.13.0","kritisch_ueber":0}`, "productAlarmCount, aktive Alarme", 60},
		{"Vertiv PDU: Warnungen", "snmp_oid", `{"oid":"1.3.6.1.4.1.21239.5.2.1.14.0","warnung_ueber":0}`, "productWarnCount, aktive Warnungen", 60},
		{"Vertiv PDU: Leistung", "snmp_oid", `{"oid":"1.3.6.1.4.1.21239.5.2.3.1.1.9","zusammenfassung":"summe","einheit":"W"}`, "pduTotalRealPower aller PDUs (nur Anzeige)", 300},
		{"Vertiv PDU: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.21239.5.2.4.1.5","zusammenfassung":"maximum","faktor":0.1,"einheit":"°C","warnung_ueber":30,"kritisch_ueber":35}`, "tempSensorTemp / 10, wärmster Fühler", 300},
	})),
	mitHersteller("Vertiv", newSetModelle("satz-vertiv-liebert", "Vertiv Liebert (Klima, USV, PDU)", "Vertiv-Liebert-Geräte mit IntelliSlot- oder Unity-Karte, etwa Klimageräte (CRV, PDX), USVs (GXT, NXR) und PDUs (LIEBERT-GP-MIBs). Das Gerät meldet die Zahl seiner aktiven Störungen. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.476.1.42"}, []satzEintrag{
		{"Liebert: Aktive Störungen", "snmp_oid", `{"oid":"1.3.6.1.4.1.476.1.42.3.2.2.0","warnung_ueber":0}`, "lgpConditionsPresent, Zahl der aktiven Störungen und Warnungen", 60},
		{"Liebert: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.476.1.42.3.4.1.3.3.1.3","zusammenfassung":"maximum","einheit":"°C","warnung_ueber":30,"kritisch_ueber":35}`, "lgpEnvTemperatureMeasurementDegC, höchster Fühler", 300},
		{"Liebert: Feuchte", "snmp_oid", `{"oid":"1.3.6.1.4.1.476.1.42.3.4.2.2.3.1.3","zusammenfassung":"maximum","einheit":"%","warnung_ueber":70,"kritisch_ueber":80}`, "lgpEnvHumidityMeasurementRel, höchster Fühler", 300},
	})),
	mitHersteller("APC (Schneider Electric)", newSetModelle("satz-apc-rackpdu", "APC Rack PDU (AP8xxx, APDU)", "APC Rack-PDUs der Reihen 2G und 9000 (PowerNet-MIB, rPDU2). Lastzustand je Phase gegen die am Gerät eingestellten Grenzen. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.318.1.3.4."}, []satzEintrag{
		{"APC PDU: Phase überlastet", "snmp_oid", `{"oid":"1.3.6.1.4.1.318.1.1.26.6.3.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":4,"kritisch_ueber":0}`, "rPDU2PhaseStatusLoadState 4 = Überlast", 60},
		{"APC PDU: Phase nahe Überlast", "snmp_oid", `{"oid":"1.3.6.1.4.1.318.1.1.26.6.3.1.4","zusammenfassung":"anzahl_gleich","vergleichswert":3,"warnung_ueber":0}`, "rPDU2PhaseStatusLoadState 3 = nahe Überlast", 60},
		{"APC PDU: Strom", "snmp_oid", `{"oid":"1.3.6.1.4.1.318.1.1.26.6.3.1.5","zusammenfassung":"maximum","faktor":0.1,"einheit":"A"}`, "rPDU2PhaseStatusCurrent / 10, höchste Phase (nur Anzeige)", 300},
		{"APC PDU: Leistung", "snmp_oid", `{"oid":"1.3.6.1.4.1.318.1.1.26.4.3.1.5","zusammenfassung":"summe","faktor":10,"einheit":"W"}`, "rPDU2DeviceStatusPower in 1/100 kW, mal 10 = Watt (nur Anzeige)", 300},
		{"APC PDU: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.318.1.1.26.10.2.2.1.8","zusammenfassung":"maximum","faktor":0.1,"einheit":"°C","warnung_ueber":30,"kritisch_ueber":35}`, "rPDU2SensorTempHumidityStatusTempC / 10, nur mit angeschlossenem Fühler", 300},
	})),
	mitHersteller("Eaton", newSetModelle("satz-eaton-epdu", "Eaton ePDU (G3, G4)", "Eaton ePDU der Generationen 3 und 4 (EATON-EPDU-MIB). Zustände gegen die am Gerät eingestellten Grenzen: 1 = Warnung unten, 2 = kritisch unten, 3 = Warnung oben, 4 = kritisch oben. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.534.6.6.7"}, []satzEintrag{
		{"Eaton PDU: Strom", "snmp_oid", `{"oid":"1.3.6.1.4.1.534.6.6.7.3.3.1.5","zusammenfassung":"maximum","warnung_ueber":0,"kritisch_ueber":3}`, "inputCurrentThStatus, schlechteste Phase (3 = Warnung oben, 4 = kritisch oben)", 60},
		{"Eaton PDU: Spannung", "snmp_oid", `{"oid":"1.3.6.1.4.1.534.6.6.7.3.2.1.4","zusammenfassung":"anzahl_ungleich","vergleichswert":0,"warnung_ueber":0}`, "inputVoltageThStatus ungleich 0 (gut)", 60},
		{"Eaton PDU: Stromstärke", "snmp_oid", `{"oid":"1.3.6.1.4.1.534.6.6.7.3.3.1.4","zusammenfassung":"maximum","faktor":0.001,"einheit":"A"}`, "inputCurrent in mA, höchste Phase (nur Anzeige)", 300},
		{"Eaton PDU: Leistung", "snmp_oid", `{"oid":"1.3.6.1.4.1.534.6.6.7.3.5.1.4.0","einheit":"W"}`, "inputTotalWatts (nur Anzeige)", 300},
		{"Eaton PDU: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.534.6.6.7.7.1.1.5","zusammenfassung":"anzahl_ungleich","vergleichswert":0,"warnung_ueber":0}`, "temperatureThStatus ungleich 0 (gut), nur mit Umgebungsfühler", 300},
	})),
	mitHersteller("Raritan (Legrand)", newSetModelle("satz-raritan-pdu", "Raritan PX2/PX3 PDU", "Raritan PX2, PX3 und PX4 (PDU2-MIB). Gezählt werden die Fühler, deren Zustand die PDU außerhalb der eingestellten Grenzen sieht. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.13742.6"}, []satzEintrag{
		{"Raritan: Einspeisung kritisch", "snmp_oid", `{"oid":"1.3.6.1.4.1.13742.6.5.2.3.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":6,"kritisch_ueber":0}`, "measurementsInletSensorState 6 = über kritischer Grenze (Strom, Spannung, Leistung)", 60},
		{"Raritan: Einspeisung Warnung", "snmp_oid", `{"oid":"1.3.6.1.4.1.13742.6.5.2.3.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":5,"warnung_ueber":0}`, "measurementsInletSensorState 5 = über Warngrenze", 60},
		{"Raritan: Einspeisung zu niedrig", "snmp_oid", `{"oid":"1.3.6.1.4.1.13742.6.5.2.3.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "measurementsInletSensorState 2 = unter kritischer Grenze (etwa Spannung)", 60},
		{"Raritan: Sicherungen", "snmp_oid", `{"oid":"1.3.6.1.4.1.13742.6.5.3.3.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":6,"kritisch_ueber":0}`, "measurementsOverCurrentProtectorSensorState 6 = über kritischer Grenze", 60},
		{"Raritan: Externe Fühler", "snmp_oid", `{"oid":"1.3.6.1.4.1.13742.6.5.5.3.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":6,"kritisch_ueber":0}`, "measurementsExternalSensorState 6 = über kritischer Grenze (Temperatur, Feuchte)", 300},
	})),
	mitHersteller("Schleifenbauer", newSetModelle("satz-schleifenbauer-pdu", "Schleifenbauer PDU", "Schleifenbauer hPDU und DPM (SCHLEIFENBAUER-DATABUS-MIB). Der Statuscode ist eine Summe von Bits; 0 = OK, 1 = Alarm gesetzt. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.31034."}, []satzEintrag{
		{"Schleifenbauer: Status", "snmp_oid", `{"oid":"1.3.6.1.4.1.31034.12.1.1.2.3.1.1.1","zusammenfassung":"maximum","warnung_ueber":0}`, "sdbDevSsDeviceStatusCode, höchster Code aller PDUs am Databus (0 = OK)", 60},
		{"Schleifenbauer: Fehlerstrom", "snmp_oid", `{"oid":"1.3.6.1.4.1.31034.12.1.1.2.3.1.1.13","zusammenfassung":"maximum","warnung_ueber":0,"kritisch_ueber":1}`, "sdbDevSsResidualCurrentAlert: 0 = OK, 1 = Warnung, 2 = Alarm", 60},
		{"Schleifenbauer: Leistung", "snmp_oid", `{"oid":"1.3.6.1.4.1.31034.12.1.1.2.6.1.1.10","zusammenfassung":"summe","einheit":"W"}`, "sdbDevInPowerWatt aller Einspeisungen (nur Anzeige)", 300},
	})),
	mitHersteller("Cisco", newSetModelle("satz-cisco-asa", "Cisco ASA/Firepower (ASA-Software)", "Cisco ASA und Firepower mit ASA-Software (CISCO-PROCESS-, CISCO-REMOTE-ACCESS-MONITOR-, CISCO-FIREWALL-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"Cisco Adaptive Security Appliance"}, []satzEintrag{
		{"ASA: CPU (5 min)", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.109.1.1.1.1.8","zusammenfassung":"maximum","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "cpmCPUTotal5minRev", 300},
		{"ASA: VPN-Sitzungen", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.392.1.3.1.0"}`, "crasNumSessions, aktive VPN-Sitzungen (nur Anzeige; Lizenzgrenze am Gerät)", 300},
		{"ASA: VPN-Benutzer", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.392.1.3.3.0"}`, "crasNumUsers (nur Anzeige)", 300},
		{"ASA: Verbindungen", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.147.1.2.2.2.1.5","zusammenfassung":"maximum"}`, "cfwConnectionStatValue, höchster Wert (aktuelle und höchste Verbindungen; nur Anzeige)", 300},
	})),
	mitHersteller("Stormshield", newSetModelle("satz-stormshield", "Stormshield SNS", "Stormshield Network Security (früher NETASQ) mit NS-BSD (STORMSHIELD-MIBs). Der Zustand kommt als Text (Good, Minor, Major). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.11256.", "NS-BSD"}, []satzEintrag{
		{"Stormshield: Gesamtzustand", "snmp_oid", `{"oid":"1.3.6.1.4.1.11256.1.16.1.0","text_zeigen":true}`, "snsGlobalHealth als Text (nur Anzeige)", 300},
		{"Stormshield: HA-Abgleich", "snmp_oid", `{"oid":"1.3.6.1.4.1.11256.1.11.8.0","warnung_unter":1}`, "snsHASyncStatus: 1 = abgeglichen, 0 = nicht, -1 = unbekannt; ohne Cluster Sensor löschen", 300},
		{"Stormshield: CPU-Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.11256.1.11.12.1.2","zusammenfassung":"maximum","einheit":"°C","warnung_ueber":80,"kritisch_ueber":90}`, "snsNodeCpuTemp, heißester Kern", 300},
	})),
	mitHersteller("Barracuda", newSetModelle("satz-barracuda-cloudgen", "Barracuda CloudGen Firewall", "Barracuda CloudGen Firewall (früher NG Firewall, PHION-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.10704."}, []satzEintrag{
		{"Barracuda: Dienste gestoppt", "snmp_oid", `{"oid":"1.3.6.1.4.1.10704.1.0.1.2","zusammenfassung":"anzahl_gleich","vergleichswert":0,"warnung_ueber":0}`, "boxServiceState 0 = Dienst gestoppt", 300},
		{"Barracuda: Dienste blockiert", "snmp_oid", `{"oid":"1.3.6.1.4.1.10704.1.0.1.2","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "boxServiceState 2 = blockiert", 300},
		{"Barracuda: VPN-Tunnel getrennt", "snmp_oid", `{"oid":"1.3.6.1.4.1.10704.1.6.1.2","zusammenfassung":"anzahl_gleich","vergleichswert":-1,"warnung_ueber":0}`, "vpnState -1 = getrennt (0 = abgeschaltet zählt nicht)", 300},
		{"Barracuda: Lizenzen", "snmp_oid", `{"oid":"1.3.6.1.4.1.10704.1.14.1.2","zusammenfassung":"maximum","warnung_ueber":1,"kritisch_ueber":2}`, "licenseState: 1 = OK, 2 = Kulanzzeit, 3 = abgelaufen", 3600},
	})),
	mitHersteller("Cisco", newSetModelle("satz-cisco-nxos", "Cisco Nexus (NX-OS)", "Cisco-Nexus-Switche mit NX-OS (CISCO-PROCESS-, CISCO-ENTITY-FRU-CONTROL-, CISCO-ENTITY-SENSOR-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"Cisco NX-OS", "NX-OS(tm)"}, []satzEintrag{
		{"Nexus: CPU (5 min)", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.109.1.1.1.1.8","zusammenfassung":"maximum","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "cpmCPUTotal5minRev, höchste CPU", 300},
		{"Nexus: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.117.1.1.2.1.2","zusammenfassung":"anzahl_gleich","vergleichswert":8,"kritisch_ueber":0}`, "cefcFRUPowerOperStatus 8 = ausgefallen", 300},
		{"Nexus: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.117.1.4.1.1.1","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "cefcFanTrayOperStatus 3 = ausgefallen", 300},
		{"Nexus: Module", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.117.1.2.1.1.2","zusammenfassung":"anzahl_gleich","vergleichswert":7,"kritisch_ueber":0}`, "cefcModuleOperStatus 7 = ausgefallen", 300},
		{"Nexus: Fühler gestört", "snmp_oid", `{"oid":"1.3.6.1.4.1.9.9.91.1.1.1.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":3,"warnung_ueber":0}`, "entSensorStatus 3 = arbeitet nicht", 300},
	})),
	mitHersteller("Arista", newSetModelle("satz-arista-eos", "Arista EOS", "Arista-Switche mit EOS (HOST-RESOURCES-MIB, ENTITY-SENSOR-MIB nach RFC 3433). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.30065.1."}, []satzEintrag{
		{"Arista: CPU", "snmp_oid", `{"oid":"1.3.6.1.2.1.25.3.3.1.2","zusammenfassung":"maximum","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "hrProcessorLoad, höchster Kern", 60},
		{"Arista: Fühler gestört", "snmp_oid", `{"oid":"1.3.6.1.2.1.99.1.1.1.5","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_ueber":0}`, "entPhySensorOperStatus 3 = arbeitet nicht (Netzteil, Lüfter, Temperatur)", 300},
	})),
	mitHersteller("Hirschmann (Belden)", newSetModelle("satz-hirschmann", "Hirschmann (HiOS, Classic)", "Hirschmann-Industrie-Switche wie RSP, MSP, RS, MACH und OCTOPUS (HMPRIV-MGMT-SNMP-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.248."}, []satzEintrag{
		{"Hirschmann: Netzteile", "snmp_oid", `{"oid":"1.3.6.1.4.1.248.14.1.2.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "hmPSState 2 = ausgefallen (3 = nicht bestückt zählt nicht)", 300},
		{"Hirschmann: Lüfter", "snmp_oid", `{"oid":"1.3.6.1.4.1.248.14.1.3.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":2,"kritisch_ueber":0}`, "hmFanState 2 = ausgefallen", 300},
		{"Hirschmann: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.248.14.2.5.1.0","einheit":"°C","warnung_ueber":60,"kritisch_ueber":70}`, "hmTemperature im Gerät", 300},
		{"Hirschmann: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.248.14.2.15.2.1.0","einheit":"%","warnung_ueber":80,"kritisch_ueber":95,"fehlt_ok":true}`, "hmCpuUtilization (nicht alle Firmwarestände)", 300},
	})),
	mitHersteller("Dell", newSetModelle("satz-dell-equallogic", "Dell EqualLogic PS", "Dell EqualLogic PS-Serie, je Mitglied der Gruppe (EQLMEMBER-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.12740."}, []satzEintrag{
		{"EqualLogic: Zustand", "snmp_oid", `{"oid":"1.3.6.1.4.1.12740.2.1.5.1.1","zusammenfassung":"maximum","warnung_ueber":1,"kritisch_ueber":2}`, "eqlMemberHealthStatus, schlechtestes Mitglied: 1 = normal, 2 = Warnung, 3 = kritisch", 60},
		{"EqualLogic: RAID", "snmp_oid", `{"oid":"1.3.6.1.4.1.12740.2.1.3.1.24","zusammenfassung":"anzahl_ungleich","vergleichswert":1,"warnung_ueber":0}`, "eqlMemberStatusRaidStatus ungleich 1 (OK): beeinträchtigt, Neuaufbau, ausgefallen", 300},
		{"EqualLogic: Temperatur", "snmp_oid", `{"oid":"1.3.6.1.4.1.12740.2.1.3.1.12","zusammenfassung":"maximum","einheit":"°C","warnung_ueber":40,"kritisch_ueber":50}`, "eqlMemberStatusAverageTemp, wärmstes Mitglied", 300},
	})),
	mitHersteller("Hikvision", newSetModelle("satz-hikvision-nvr", "Hikvision NVR/DVR", "Hikvision-Rekorder (NVR, DVR) mit eingeschaltetem SNMP (HIK-DEVICE-MIB). Kameras melden keine eigene sysObjectID; dort den Satz ohne Bindung von Hand anwenden. Werte kommen als Text. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.50001.", "Hikvision"}, []satzEintrag{
		{"Hikvision: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.39165.1.7.0","zahl_aus_text":"erste","einheit":"%","warnung_ueber":90}`, "cpuPercent", 300},
		{"Hikvision: Platte belegt", "snmp_oid", `{"oid":"1.3.6.1.4.1.39165.1.9.0","zahl_aus_text":"erste","einheit":"%"}`, "diskPercent (nur Anzeige; ein Rekorder überschreibt im Ring und ist meist voll)", 900},
	})),
	mitHersteller("Ruckus (CommScope)", newSetModelle("satz-ruckus-zd-unleashed", "Ruckus ZoneDirector/Unleashed", "Ruckus ZoneDirector und Unleashed-Master (RUCKUS-ZD-SYSTEM- bzw. RUCKUS-UNLEASHED-SYSTEM-MIB). Je Gerät gibt es nur einen der beiden Zweige; der andere bleibt leer. Verbundene APs mit registrierten vergleichen. OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.25053.3.1.5."}, []satzEintrag{
		{"ZoneDirector: APs verbunden", "snmp_oid", `{"oid":"1.3.6.1.4.1.25053.1.2.1.1.1.15.1.0","fehlt_ok":true}`, "ruckusZDSystemStatsNumAP (nur Anzeige)", 300},
		{"ZoneDirector: APs registriert", "snmp_oid", `{"oid":"1.3.6.1.4.1.25053.1.2.1.1.1.15.15.0","fehlt_ok":true}`, "ruckusZDSystemStatsNumRegisteredAP (nur Anzeige)", 300},
		{"ZoneDirector: Clients", "snmp_oid", `{"oid":"1.3.6.1.4.1.25053.1.2.1.1.1.15.2.0","fehlt_ok":true}`, "ruckusZDSystemStatsNumSta (nur Anzeige)", 300},
		{"Unleashed: APs verbunden", "snmp_oid", `{"oid":"1.3.6.1.4.1.25053.1.15.1.1.1.15.1.0","fehlt_ok":true}`, "ruckusUnleashedSystemStatsNumAP (nur Anzeige)", 300},
		{"Unleashed: APs registriert", "snmp_oid", `{"oid":"1.3.6.1.4.1.25053.1.15.1.1.1.15.15.0","fehlt_ok":true}`, "ruckusUnleashedSystemStatsNumRegisteredAP (nur Anzeige)", 300},
		{"Unleashed: Clients", "snmp_oid", `{"oid":"1.3.6.1.4.1.25053.1.15.1.1.1.15.2.0","fehlt_ok":true}`, "ruckusUnleashedSystemStatsNumSta (nur Anzeige)", 300},
	})),
	mitHersteller("Ruckus (CommScope)", newSetModelle("satz-ruckus-smartzone", "Ruckus SmartZone", "Ruckus SmartZone und virtuelle SmartZone (RUCKUS-SZ-SYSTEM-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.25053.3.1.10", "1.3.6.1.4.1.25053.3.1.11."}, []satzEintrag{
		{"SmartZone: APs", "snmp_oid", `{"oid":"1.3.6.1.4.1.25053.1.4.1.1.1.15.1.0"}`, "ruckusSZSystemStatsNumAP (nur Anzeige)", 300},
		{"SmartZone: Clients", "snmp_oid", `{"oid":"1.3.6.1.4.1.25053.1.4.1.1.1.15.2.0"}`, "ruckusSZSystemStatsNumSta (nur Anzeige)", 300},
	})),
	mitHersteller("Peplink", newSetModelle("satz-peplink", "Peplink/Pepwave (Balance, MAX)", "Peplink Balance und Pepwave MAX mit mehreren WAN-Leitungen (Peplink-WAN-MIB). OIDs aus der MIB des Herstellers, an keinem Gerät gemessen; Schwellen sind eine Vorbelegung.", []string{"1.3.6.1.4.1.27662.", "1.3.6.1.4.1.23695."}, []satzEintrag{
		{"Peplink: WAN-Prüfung fehlgeschlagen", "snmp_oid", `{"oid":"1.3.6.1.4.1.23695.2.1.2.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":6,"kritisch_ueber":0}`, "wanState 6 = Gesundheitsprüfung fehlgeschlagen", 60},
		{"Peplink: WAN getrennt", "snmp_oid", `{"oid":"1.3.6.1.4.1.23695.2.1.2.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":2,"warnung_ueber":0}`, "wanState 2 = getrennt (1 = abgeschaltet zählt nicht)", 60},
		{"Peplink: WAN verbunden", "snmp_oid", `{"oid":"1.3.6.1.4.1.23695.2.1.2.1.3","zusammenfassung":"anzahl_gleich","vergleichswert":3,"kritisch_unter":1}`, "wanState 3 = verbunden; keine Leitung verbunden = kritisch", 60},
	})),
}

// tplinkOmadaSwitch (1.0.20): Sensoren der Omada-Switche; poe: mit PoE-Werten.
func tplinkOmadaSwitch(poe bool) []satzEintrag {
	out := []satzEintrag{
		{"Omada: CPU", "snmp_oid", `{"oid":"1.3.6.1.4.1.11863.6.4.1.1.1.1.4","zusammenfassung":"maximum","einheit":"%","warnung_ueber":80,"kritisch_ueber":95}`, "tpSysMonitorCpu5Minutes, höchste Einheit", 300},
		{"Omada: Speicher", "snmp_oid", `{"oid":"1.3.6.1.4.1.11863.6.4.1.2.1.1.2","zusammenfassung":"maximum","einheit":"%","warnung_ueber":85,"kritisch_ueber":95}`, "tpSysMonitorMemoryUtilization, höchste Einheit", 300},
	}
	if poe {
		out = append(out,
			satzEintrag{"Omada: PoE-Leistung", "snmp_oid", `{"oid":"1.3.6.1.4.1.11863.6.56.1.1.1.3.0","faktor":0.1,"einheit":"W","fehlt_ok":true}`, "tpSystemPowerConsumption in 0,1 W (nur Anzeige)", 300},
			satzEintrag{"Omada: PoE-Reserve", "snmp_oid", `{"oid":"1.3.6.1.4.1.11863.6.56.1.1.1.4.0","faktor":0.1,"einheit":"W","warnung_unter":30,"kritisch_unter":10,"fehlt_ok":true}`, "tpSystemPowerRemain in 0,1 W: noch verfügbare PoE-Leistung", 300},
			satzEintrag{"Omada: PoE höchster Port", "snmp_oid", `{"oid":"1.3.6.1.4.1.11863.6.56.1.1.2.1.1.7","zusammenfassung":"maximum","faktor":0.1,"einheit":"W"}`, "tpPoePower je Port in 0,1 W, höchster Port (nur Anzeige)", 300},
		)
	}
	return out
}
