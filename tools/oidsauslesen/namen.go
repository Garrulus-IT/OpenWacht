// SPDX-License-Identifier: AGPL-3.0-only

package main

// Namen der OIDs: eine eingebaute Liste der verbreiteten Standard-MIBs und
// Herstellernummern, dazu beliebige MIB-Dateien (mib.go). Gesucht wird der
// längste bekannte Anfang; der Rest ist der Index („ifDescr.3“).

import (
	"strconv"
	"strings"
	"sync"

	"github.com/gosnmp/gosnmp"

	"github.com/garrulus-it/openwacht/internal/snmp"
)

// Eintrag beschreibt einen Knoten des OID-Baums.
type Eintrag struct {
	Name    string         `json:"name"`
	Modul   string         `json:"modul,omitempty"`
	Text    string         `json:"text,omitempty"`
	Einheit string         `json:"einheit,omitempty"`
	Werte   map[int]string `json:"-"` // Aufzählung (INTEGER { up(1), … })
}

// Namen ist der Namensbaum (sicher für mehrere Goroutinen).
type Namen struct {
	mu      sync.RWMutex
	nachOID map[string]*Eintrag
	module  map[string]int // Modul → Anzahl Namen (geladene Dateien)

	// für MIB-Dateien: Name → OID, Typen mit Aufzählung, noch nicht
	// auflösbare Definitionen (Eltern in einer Datei, die noch fehlt)
	oidVon map[string]string
	typen  map[string]map[int]string
	offen  []mibDef
}

// Treffer: Name mit Index und der Eintrag dazu.
type Treffer struct {
	Name    string
	Eintrag *Eintrag
}

// NeueNamen mit der eingebauten Liste.
func NeueNamen() *Namen {
	n := &Namen{nachOID: map[string]*Eintrag{}, module: map[string]int{}}
	modul := ""
	for _, z := range strings.Split(eingebaut, "\n") {
		z = strings.TrimSpace(z)
		if z == "" {
			continue
		}
		if strings.HasPrefix(z, "#") {
			modul = strings.TrimSpace(z[1:])
			continue
		}
		teile := strings.SplitN(z, "|", 4)
		felder := strings.Fields(teile[0])
		e := &Eintrag{Name: felder[1], Modul: modul}
		if len(teile) > 1 {
			e.Text = strings.TrimSpace(teile[1])
		}
		if len(teile) > 2 {
			e.Werte = werteAus(teile[2])
		}
		if len(teile) > 3 {
			e.Einheit = strings.TrimSpace(teile[3])
		}
		n.nachOID[felder[0]] = e
	}
	return n
}

// werteAus liest „1=up,2=down“.
func werteAus(s string) map[int]string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	m := map[int]string{}
	for _, p := range strings.Split(s, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(p), "=")
		if i, err := strconv.Atoi(k); ok && err == nil {
			m[i] = v
		}
	}
	return m
}

// Name sucht den längsten bekannten Anfang der OID.
func (n *Namen) Name(oid string) Treffer {
	oid = strings.TrimPrefix(oid, ".")
	n.mu.RLock()
	defer n.mu.RUnlock()
	for p := oid; p != ""; {
		if e, ok := n.nachOID[p]; ok {
			return Treffer{Name: e.Name + oid[len(p):], Eintrag: e}
		}
		i := strings.LastIndexByte(p, '.')
		if i < 0 {
			break
		}
		p = p[:i]
	}
	return Treffer{Name: oid}
}

// Zeile macht aus einem gelesenen Wert eine Zeile mit Name und Bedeutung.
func (n *Namen) Zeile(p gosnmp.SnmpPDU) Zeile {
	oid := strings.TrimPrefix(p.Name, ".")
	typ, wert := snmp.WertText(p)
	z := Zeile{OID: oid, Typ: typ, Wert: wert}
	t := n.Name(oid)
	z.Name = t.Name
	if e := t.Eintrag; e != nil {
		z.Modul, z.Text, z.Einheit = e.Modul, e.Text, e.Einheit
		if e.Werte != nil && typ == "INTEGER" {
			if i, err := strconv.Atoi(wert); err == nil {
				z.Bedeutung = e.Werte[i]
			}
		}
	}
	if typ == "OID" && wert != "" {
		if w := n.Name(wert); w.Eintrag != nil {
			z.Bedeutung = w.Name
		}
	}
	if typ == "Timeticks" {
		if v, err := strconv.ParseUint(wert, 10, 64); err == nil {
			z.Bedeutung = laufzeit(v)
		}
	}
	return z
}

// Module: geladene MIB-Module mit Anzahl Namen.
func (n *Namen) Module() map[string]int {
	n.mu.RLock()
	defer n.mu.RUnlock()
	m := make(map[string]int, len(n.module))
	for k, v := range n.module {
		m[k] = v
	}
	return m
}

// Eingebaute Namen: „OID Name | Beschreibung | Werte | Einheit“, Abschnitte mit
// „# Modul“. Nur Standard-MIBs (RFCs) und Herstellernummern der IANA; alles
// Herstellerspezifische kommt aus deren MIB-Dateien.
const eingebaut = `
# SNMPv2-SMI
1 iso
1.3 org
1.3.6 dod
1.3.6.1 internet
1.3.6.1.2 mgmt
1.3.6.1.2.1 mib-2
1.3.6.1.3 experimental
1.3.6.1.4 private
1.3.6.1.4.1 enterprises | Herstellerbereich (Private Enterprise Numbers der IANA)
1.3.6.1.6 snmpV2
1.3.6.1.6.3 snmpModules
# SNMPv2-MIB
1.3.6.1.2.1.1 system | Systemdaten
1.3.6.1.2.1.1.1 sysDescr | Beschreibung des Geräts (Hersteller, Modell, Firmware)
1.3.6.1.2.1.1.2 sysObjectID | Kennung des Modells beim Hersteller
1.3.6.1.2.1.1.3 sysUpTime | Laufzeit des SNMP-Agenten in Hundertstelsekunden
1.3.6.1.2.1.1.4 sysContact | Ansprechpartner
1.3.6.1.2.1.1.5 sysName | Name des Geräts
1.3.6.1.2.1.1.6 sysLocation | Standort
1.3.6.1.2.1.1.7 sysServices | Dienste-Schichten (Bitmaske)
1.3.6.1.2.1.1.8 sysORLastChange
1.3.6.1.2.1.1.9.1.2 sysORID | unterstütztes MIB-Modul
1.3.6.1.2.1.1.9.1.3 sysORDescr | Beschreibung des MIB-Moduls
1.3.6.1.2.1.1.9.1.4 sysORUpTime
1.3.6.1.2.1.11 snmp | Statistik des SNMP-Agenten
1.3.6.1.6.3.10.2.1.1 snmpEngineID | Engine-ID (SNMPv3)
1.3.6.1.6.3.10.2.1.2 snmpEngineBoots | Neustarts des SNMP-Agenten
1.3.6.1.6.3.10.2.1.3 snmpEngineTime | Sekunden seit dem letzten Start des Agenten
1.3.6.1.6.3.10.2.1.4 snmpEngineMaxMessageSize
# IF-MIB
1.3.6.1.2.1.2 interfaces | Schnittstellen
1.3.6.1.2.1.2.1 ifNumber | Anzahl Schnittstellen
1.3.6.1.2.1.2.2.1.1 ifIndex | Nummer der Schnittstelle
1.3.6.1.2.1.2.2.1.2 ifDescr | Beschreibung der Schnittstelle
1.3.6.1.2.1.2.2.1.3 ifType | Art der Schnittstelle | 1=other,6=ethernetCsmacd,24=softwareLoopback,53=propVirtual,131=tunnel,135=l2vlan,136=l3ipvlan,161=ieee8023adLag,71=ieee80211
1.3.6.1.2.1.2.2.1.4 ifMtu | größtes Paket | | Byte
1.3.6.1.2.1.2.2.1.5 ifSpeed | Geschwindigkeit (bis 4,29 Gbit/s, sonst ifHighSpeed) | | bit/s
1.3.6.1.2.1.2.2.1.6 ifPhysAddress | MAC-Adresse
1.3.6.1.2.1.2.2.1.7 ifAdminStatus | eingestellter Zustand | 1=up,2=down,3=testing
1.3.6.1.2.1.2.2.1.8 ifOperStatus | tatsächlicher Zustand (Link) | 1=up,2=down,3=testing,4=unknown,5=dormant,6=notPresent,7=lowerLayerDown
1.3.6.1.2.1.2.2.1.9 ifLastChange | sysUpTime bei der letzten Zustandsänderung
1.3.6.1.2.1.2.2.1.10 ifInOctets | empfangene Bytes (32 Bit) | | Byte
1.3.6.1.2.1.2.2.1.11 ifInUcastPkts | empfangene Unicast-Pakete
1.3.6.1.2.1.2.2.1.12 ifInNUcastPkts
1.3.6.1.2.1.2.2.1.13 ifInDiscards | verworfene empfangene Pakete
1.3.6.1.2.1.2.2.1.14 ifInErrors | fehlerhafte empfangene Pakete
1.3.6.1.2.1.2.2.1.15 ifInUnknownProtos
1.3.6.1.2.1.2.2.1.16 ifOutOctets | gesendete Bytes (32 Bit) | | Byte
1.3.6.1.2.1.2.2.1.17 ifOutUcastPkts | gesendete Unicast-Pakete
1.3.6.1.2.1.2.2.1.18 ifOutNUcastPkts
1.3.6.1.2.1.2.2.1.19 ifOutDiscards | verworfene gesendete Pakete
1.3.6.1.2.1.2.2.1.20 ifOutErrors | Sendefehler
1.3.6.1.2.1.2.2.1.21 ifOutQLen
1.3.6.1.2.1.2.2.1.22 ifSpecific
1.3.6.1.2.1.31 ifMIB
1.3.6.1.2.1.31.1.1.1.1 ifName | Kurzname der Schnittstelle (z. B. Port 1)
1.3.6.1.2.1.31.1.1.1.2 ifInMulticastPkts
1.3.6.1.2.1.31.1.1.1.3 ifInBroadcastPkts
1.3.6.1.2.1.31.1.1.1.4 ifOutMulticastPkts
1.3.6.1.2.1.31.1.1.1.5 ifOutBroadcastPkts
1.3.6.1.2.1.31.1.1.1.6 ifHCInOctets | empfangene Bytes (64 Bit) | | Byte
1.3.6.1.2.1.31.1.1.1.7 ifHCInUcastPkts
1.3.6.1.2.1.31.1.1.1.8 ifHCInMulticastPkts
1.3.6.1.2.1.31.1.1.1.9 ifHCInBroadcastPkts
1.3.6.1.2.1.31.1.1.1.10 ifHCOutOctets | gesendete Bytes (64 Bit) | | Byte
1.3.6.1.2.1.31.1.1.1.11 ifHCOutUcastPkts
1.3.6.1.2.1.31.1.1.1.12 ifHCOutMulticastPkts
1.3.6.1.2.1.31.1.1.1.13 ifHCOutBroadcastPkts
1.3.6.1.2.1.31.1.1.1.14 ifLinkUpDownTrapEnable | 1=enabled,2=disabled
1.3.6.1.2.1.31.1.1.1.15 ifHighSpeed | Geschwindigkeit | | Mbit/s
1.3.6.1.2.1.31.1.1.1.16 ifPromiscuousMode | | 1=true,2=false
1.3.6.1.2.1.31.1.1.1.17 ifConnectorPresent | Anschluss vorhanden | 1=true,2=false
1.3.6.1.2.1.31.1.1.1.18 ifAlias | Beschreibung, am Gerät eingetragen
1.3.6.1.2.1.31.1.1.1.19 ifCounterDiscontinuityTime
# IP-MIB
1.3.6.1.2.1.4 ip
1.3.6.1.2.1.4.20.1.1 ipAdEntAddr | IP-Adresse des Geräts
1.3.6.1.2.1.4.20.1.2 ipAdEntIfIndex | Schnittstelle der Adresse
1.3.6.1.2.1.4.20.1.3 ipAdEntNetMask | Netzmaske
# HOST-RESOURCES-MIB
1.3.6.1.2.1.25 host | Host-Ressourcen
1.3.6.1.2.1.25.1.1 hrSystemUptime | Laufzeit des Betriebssystems
1.3.6.1.2.1.25.1.2 hrSystemDate | Uhrzeit des Geräts
1.3.6.1.2.1.25.1.5 hrSystemNumUsers | angemeldete Benutzer
1.3.6.1.2.1.25.1.6 hrSystemProcesses | laufende Prozesse
1.3.6.1.2.1.25.2.2 hrMemorySize | Arbeitsspeicher | | KByte
1.3.6.1.2.1.25.2.3.1.1 hrStorageIndex
1.3.6.1.2.1.25.2.3.1.2 hrStorageType | Art des Speichers
1.3.6.1.2.1.25.2.3.1.3 hrStorageDescr | Bezeichnung (Laufwerk, RAM)
1.3.6.1.2.1.25.2.3.1.4 hrStorageAllocationUnits | Größe einer Einheit | | Byte
1.3.6.1.2.1.25.2.3.1.5 hrStorageSize | Größe in Einheiten
1.3.6.1.2.1.25.2.3.1.6 hrStorageUsed | belegt in Einheiten
1.3.6.1.2.1.25.2.3.1.7 hrStorageAllocationFailures
1.3.6.1.2.1.25.3.2.1.2 hrDeviceType
1.3.6.1.2.1.25.3.2.1.3 hrDeviceDescr | Bezeichnung der Hardware
1.3.6.1.2.1.25.3.2.1.5 hrDeviceStatus | | 1=unknown,2=running,3=warning,4=testing,5=down
1.3.6.1.2.1.25.3.2.1.6 hrDeviceErrors
1.3.6.1.2.1.25.3.3.1.1 hrProcessorFrwID
1.3.6.1.2.1.25.3.3.1.2 hrProcessorLoad | CPU-Last je Kern (letzte Minute) | | %
1.3.6.1.2.1.25.4.2.1.2 hrSWRunName | Prozessname
# UPS-MIB
1.3.6.1.2.1.33 upsMIB | USV (RFC 1628)
1.3.6.1.2.1.33.1.1.1 upsIdentManufacturer
1.3.6.1.2.1.33.1.1.2 upsIdentModel
1.3.6.1.2.1.33.1.2.1 upsBatteryStatus | Zustand der Batterie | 1=unknown,2=batteryNormal,3=batteryLow,4=batteryDepleted
1.3.6.1.2.1.33.1.2.2 upsSecondsOnBattery | Sekunden im Batteriebetrieb | | s
1.3.6.1.2.1.33.1.2.3 upsEstimatedMinutesRemaining | Restlaufzeit | | min
1.3.6.1.2.1.33.1.2.4 upsEstimatedChargeRemaining | Ladung | | %
1.3.6.1.2.1.33.1.2.5 upsBatteryVoltage | Batteriespannung | | 0,1 V
1.3.6.1.2.1.33.1.2.7 upsBatteryTemperature | Batterietemperatur | | °C
1.3.6.1.2.1.33.1.4.1 upsOutputSource | Quelle des Ausgangs | 1=other,2=none,3=normal,4=bypass,5=battery,6=booster,7=reducer
1.3.6.1.2.1.33.1.4.4.1.5 upsOutputPercentLoad | Last | | %
# ENTITY-MIB
1.3.6.1.2.1.47 entityMIB | Hardware-Bestandteile
1.3.6.1.2.1.47.1.1.1.1.2 entPhysicalDescr | Beschreibung des Bauteils
1.3.6.1.2.1.47.1.1.1.1.3 entPhysicalVendorType
1.3.6.1.2.1.47.1.1.1.1.4 entPhysicalContainedIn | übergeordnetes Bauteil (Index)
1.3.6.1.2.1.47.1.1.1.1.5 entPhysicalClass | Art des Bauteils | 1=other,2=unknown,3=chassis,4=backplane,5=container,6=powerSupply,7=fan,8=sensor,9=module,10=port,11=stack,12=cpu,13=energyObject,14=battery,15=storageDrive
1.3.6.1.2.1.47.1.1.1.1.6 entPhysicalParentRelPos
1.3.6.1.2.1.47.1.1.1.1.7 entPhysicalName | Name des Bauteils
1.3.6.1.2.1.47.1.1.1.1.8 entPhysicalHardwareRev | Hardware-Stand
1.3.6.1.2.1.47.1.1.1.1.9 entPhysicalFirmwareRev | Firmware
1.3.6.1.2.1.47.1.1.1.1.10 entPhysicalSoftwareRev | Software
1.3.6.1.2.1.47.1.1.1.1.11 entPhysicalSerialNum | Seriennummer
1.3.6.1.2.1.47.1.1.1.1.12 entPhysicalMfgName | Hersteller
1.3.6.1.2.1.47.1.1.1.1.13 entPhysicalModelName | Modell
1.3.6.1.2.1.47.1.1.1.1.14 entPhysicalAlias
1.3.6.1.2.1.47.1.1.1.1.15 entPhysicalAssetID
1.3.6.1.2.1.47.1.1.1.1.16 entPhysicalIsFRU | austauschbar | 1=true,2=false
# ENTITY-SENSOR-MIB
1.3.6.1.2.1.99 entitySensorMIB | Sensoren (RFC 3433)
1.3.6.1.2.1.99.1.1.1.1 entPhySensorType | Art des Sensors | 1=other,2=unknown,3=voltsAC,4=voltsDC,5=amperes,6=watts,7=hertz,8=celsius,9=percentRH,10=rpm,11=cmm,12=truthvalue
1.3.6.1.2.1.99.1.1.1.2 entPhySensorScale | Zehnerpotenz des Werts | 1=yocto,2=zepto,3=atto,4=femto,5=pico,6=nano,7=micro,8=milli,9=units,10=kilo,11=mega,12=giga,13=tera,14=exa,15=peta,16=zetta,17=yotta
1.3.6.1.2.1.99.1.1.1.3 entPhySensorPrecision | Nachkommastellen des Werts
1.3.6.1.2.1.99.1.1.1.4 entPhySensorValue | Messwert (Art, Skala und Nachkommastellen in den Spalten daneben)
1.3.6.1.2.1.99.1.1.1.5 entPhySensorOperStatus | Zustand des Sensors | 1=ok,2=unavailable,3=nonoperational
1.3.6.1.2.1.99.1.1.1.6 entPhySensorUnitsDisplay | Einheit als Text
1.3.6.1.2.1.99.1.1.1.7 entPhySensorValueTimeStamp
1.3.6.1.2.1.99.1.1.1.8 entPhySensorValueUpdateRate | | | ms
# POWER-ETHERNET-MIB
1.3.6.1.2.1.105 powerEthernetMIB | PoE (RFC 3621)
1.3.6.1.2.1.105.1.1.1.3 pethPsePortAdminEnable | PoE am Port eingeschaltet | 1=true,2=false
1.3.6.1.2.1.105.1.1.1.4 pethPsePortPowerPairsControlAbility | | 1=true,2=false
1.3.6.1.2.1.105.1.1.1.5 pethPsePortPowerPairs | | 1=signal,2=spare
1.3.6.1.2.1.105.1.1.1.6 pethPsePortDetectionStatus | PoE-Zustand des Ports | 1=disabled,2=searching,3=deliveringPower,4=fault,5=test,6=otherFault
1.3.6.1.2.1.105.1.1.1.7 pethPsePortPowerPriority | Priorität | 1=critical,2=high,3=low
1.3.6.1.2.1.105.1.1.1.8 pethPsePortMPSAbsentCounter
1.3.6.1.2.1.105.1.1.1.9 pethPsePortType
1.3.6.1.2.1.105.1.1.1.10 pethPsePortPowerClassifications | PoE-Klasse | 1=class0,2=class1,3=class2,4=class3,5=class4
1.3.6.1.2.1.105.1.1.1.11 pethPsePortInvalidSignatureCounter
1.3.6.1.2.1.105.1.1.1.12 pethPsePortPowerDeniedCounter | verweigerte Versorgung
1.3.6.1.2.1.105.1.1.1.13 pethPsePortOverLoadCounter | Überlast
1.3.6.1.2.1.105.1.1.1.14 pethPsePortShortCounter | Kurzschluss
1.3.6.1.2.1.105.1.3.1.1.2 pethMainPsePower | PoE-Budget | | W
1.3.6.1.2.1.105.1.3.1.1.3 pethMainPseOperStatus | Zustand der PoE-Versorgung | 1=on,2=off,3=faulty
1.3.6.1.2.1.105.1.3.1.1.4 pethMainPseConsumptionPower | PoE-Verbrauch | | W
1.3.6.1.2.1.105.1.3.1.1.5 pethMainPseUsageThreshold | Warnschwelle | | %
# LLDP-MIB
1.0.8802.1.1.2 lldpMIB | Nachbarn (LLDP)
1.0.8802.1.1.2.1.3.3 lldpLocSysName | eigener Name in LLDP
1.0.8802.1.1.2.1.3.7.1.3 lldpLocPortId
1.0.8802.1.1.2.1.3.7.1.4 lldpLocPortDesc
1.0.8802.1.1.2.1.4.1.1.4 lldpRemChassisIdSubtype
1.0.8802.1.1.2.1.4.1.1.5 lldpRemChassisId | Kennung des Nachbarn
1.0.8802.1.1.2.1.4.1.1.6 lldpRemPortIdSubtype
1.0.8802.1.1.2.1.4.1.1.7 lldpRemPortId | Port des Nachbarn
1.0.8802.1.1.2.1.4.1.1.8 lldpRemPortDesc | Beschreibung des Nachbar-Ports
1.0.8802.1.1.2.1.4.1.1.9 lldpRemSysName | Name des Nachbarn
1.0.8802.1.1.2.1.4.1.1.10 lldpRemSysDesc | Beschreibung des Nachbarn
# BRIDGE-MIB
1.3.6.1.2.1.17 dot1dBridge | Switching (Bridge)
1.3.6.1.2.1.17.1.1 dot1dBaseBridgeAddress | MAC-Adresse der Bridge
1.3.6.1.2.1.17.1.2 dot1dBaseNumPorts | Anzahl Ports
1.3.6.1.2.1.17.1.4.1.2 dot1dBasePortIfIndex | Schnittstelle des Bridge-Ports
1.3.6.1.2.1.17.4.3.1.1 dot1dTpFdbAddress | gelernte MAC-Adresse
1.3.6.1.2.1.17.4.3.1.2 dot1dTpFdbPort | Port der MAC-Adresse
1.3.6.1.2.1.17.7 qBridgeMIB | VLANs
1.3.6.1.2.1.17.7.1.4.3.1.1 dot1qVlanStaticName | Name des VLANs
# UCD-SNMP-MIB (Net-SNMP)
1.3.6.1.4.1.2021.4.3 memTotalSwap | Auslagerung gesamt | | KByte
1.3.6.1.4.1.2021.4.4 memAvailSwap | Auslagerung frei | | KByte
1.3.6.1.4.1.2021.4.5 memTotalReal | RAM gesamt | | KByte
1.3.6.1.4.1.2021.4.6 memAvailReal | RAM frei | | KByte
1.3.6.1.4.1.2021.10.1.2 laNames | Last-Mittel (1, 5, 15 Minuten)
1.3.6.1.4.1.2021.10.1.3 laLoad | Systemlast
1.3.6.1.4.1.2021.11.9 ssCpuUser | CPU Benutzer | | %
1.3.6.1.4.1.2021.11.10 ssCpuSystem | CPU System | | %
1.3.6.1.4.1.2021.11.11 ssCpuIdle | CPU frei | | %
# Herstellernummern (IANA)
1.3.6.1.4.1.9 cisco | Cisco
1.3.6.1.4.1.11 hp | Hewlett-Packard (ProCurve, Drucker)
1.3.6.1.4.1.43 a3Com | 3Com
1.3.6.1.4.1.171 dlink | D-Link
1.3.6.1.4.1.232 compaq | HPE (Compaq, iLO)
1.3.6.1.4.1.311 microsoft | Microsoft
1.3.6.1.4.1.318 apc | APC / Schneider Electric
1.3.6.1.4.1.674 dell | Dell
1.3.6.1.4.1.789 netapp | NetApp
1.3.6.1.4.1.1916 extremenetworks | Extreme Networks
1.3.6.1.4.1.2011 huawei | Huawei
1.3.6.1.4.1.2021 ucdavis | Net-SNMP (UCD-SNMP-MIB)
1.3.6.1.4.1.2356 lancom | LANCOM Systems
1.3.6.1.4.1.2636 juniper | Juniper
1.3.6.1.4.1.3375 f5 | F5
1.3.6.1.4.1.4526 netgear | Netgear
1.3.6.1.4.1.5951 netscaler | Citrix NetScaler
1.3.6.1.4.1.6574 synology | Synology
1.3.6.1.4.1.6876 vmware | VMware
1.3.6.1.4.1.8072 netSnmp | Net-SNMP
1.3.6.1.4.1.11863 tplink | TP-Link
1.3.6.1.4.1.12356 fortinet | Fortinet
1.3.6.1.4.1.14823 aruba | Aruba
1.3.6.1.4.1.14988 mikrotik | MikroTik
1.3.6.1.4.1.24681 qnap | QNAP
1.3.6.1.4.1.25461 paloalto | Palo Alto Networks
1.3.6.1.4.1.30065 arista | Arista
1.3.6.1.4.1.41112 ubiquiti | Ubiquiti
`
