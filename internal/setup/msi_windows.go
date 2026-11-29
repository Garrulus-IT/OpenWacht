// SPDX-License-Identifier: AGPL-3.0-only

package setup

// Windows Installer im eigenen Prozess (msi.dll), ohne msiexec.exe: Keine
// Eingabe steht in einer Befehlszeile. Die Oberfläche des Installers ist
// aus; Fortschritt und Meldungen kommen über MsiSetExternalUIW.

import (
	"fmt"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	msi                      = windows.NewLazySystemDLL("msi.dll")
	pMsiSetInternalUI        = msi.NewProc("MsiSetInternalUI")
	pMsiSetExternalUIW       = msi.NewProc("MsiSetExternalUIW")
	pMsiEnableLogW           = msi.NewProc("MsiEnableLogW")
	pMsiInstallProductW      = msi.NewProc("MsiInstallProductW")
	pMsiConfigureProductExW  = msi.NewProc("MsiConfigureProductExW")
	pMsiEnumRelatedProductsW = msi.NewProc("MsiEnumRelatedProductsW")
	pMsiGetProductInfoW      = msi.NewProc("MsiGetProductInfoW")
)

const (
	installUILevelNone = 2
	installStateAbsent = 2
	msgFatalExit       = 0x00000000
	msgError           = 0x01000000
	msgWarning         = 0x02000000
	msgActionStart     = 0x08000000
	msgProgress        = 0x0A000000
	logFatal           = 1 << 0
	logError           = 1 << 1
	logWarning         = 1 << 2
	logUser            = 1 << 3
	logInfo            = 1 << 4
	logActionStart     = 1 << 8
	logOutOfDisk       = 1 << 7
	logProgress        = 1 << 10
	idCancelMsi        = 2
)

// MSI-Fehlercodes, die das Setup unterscheidet.
const (
	MSIAbgebrochen       = 1602
	MSIAndereInstall     = 1618
	MSIAndereVersion     = 1638
	MSINeustartNoetig    = 3010
	MSINeustartEingeleit = 1641
)

// MSIFehler: Rückgabe des Windows Installers.
type MSIFehler struct{ Code uint32 }

func (e *MSIFehler) Error() string {
	switch e.Code {
	case MSIAbgebrochen:
		return "Installation abgebrochen (1602)"
	case MSIAndereInstall:
		return "eine andere Installation läuft gerade (1618); bitte warten und erneut versuchen"
	case MSIAndereVersion:
		return "eine andere Fassung dieser Version ist installiert (1638)"
	}
	return fmt.Sprintf("Windows Installer meldet Fehler %d", e.Code)
}

// MSIProdukte: Produktcodes der installierten Produkte mit diesem UpgradeCode.
func MSIProdukte(upgradeCode string) []string {
	var out []string
	uc, _ := windows.UTF16PtrFromString(upgradeCode)
	for i := uint32(0); ; i++ {
		buf := make([]uint16, 39)
		r, _, _ := pMsiEnumRelatedProductsW.Call(uintptr(unsafe.Pointer(uc)), 0, uintptr(i), uintptr(unsafe.Pointer(&buf[0])))
		if r != 0 {
			return out
		}
		out = append(out, windows.UTF16ToString(buf))
	}
}

// MSIVersion: VersionString eines installierten Produkts.
func MSIVersion(produkt string) Version {
	p, _ := windows.UTF16PtrFromString(produkt)
	prop, _ := windows.UTF16PtrFromString("VersionString")
	buf := make([]uint16, 64)
	n := uint32(len(buf))
	if r, _, _ := pMsiGetProductInfoW.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(prop)), uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&n))); r != 0 {
		return Version{}
	}
	v, _ := ParseVersion(windows.UTF16ToString(buf))
	return v
}

var (
	msiMu       sync.Mutex
	msiAktuell  *msiLauf
	msiCallback = syscall.NewCallback(msiUI)
)

func msiUI(ctx uintptr, typ uint32, text *uint16) uintptr {
	l := msiAktuell
	if l == nil {
		return 0
	}
	if l.r.Abbruch != nil && l.r.Abbruch() {
		return idCancelMsi
	}
	s := ""
	if text != nil {
		s = windows.UTF16PtrToString(text)
	}
	switch typ & 0xFF000000 {
	case msgProgress:
		l.fortschritt(s)
	case msgActionStart:
		if l.r.Aktion != nil {
			l.r.Aktion(OhneGeheimnis(s))
		}
	case msgError, msgWarning, msgFatalExit:
		if l.r.Meldung != nil && s != "" {
			l.r.Meldung(OhneGeheimnis(s))
		}
	}
	return 0
}

func msiStart(log string, r MSIRueckmeldung) func() {
	msiMu.Lock()
	msiAktuell = &msiLauf{r: r, vorwaerts: true}
	pMsiSetInternalUI.Call(installUILevelNone, 0)
	pMsiSetExternalUIW.Call(msiCallback, logProgress|logActionStart|logError|logWarning|logFatal|logUser, 0)
	if log != "" {
		p, _ := windows.UTF16PtrFromString(log)
		pMsiEnableLogW.Call(logFatal|logError|logWarning|logUser|logInfo|logActionStart|logOutOfDisk, uintptr(unsafe.Pointer(p)), 1|2)
	}
	return func() {
		pMsiSetExternalUIW.Call(0, 0, 0)
		msiAktuell = nil
		msiMu.Unlock()
	}
}

func msiErgebnis(r uintptr) (neustart bool, err error) {
	switch uint32(r) {
	case 0:
		return false, nil
	case MSINeustartNoetig, MSINeustartEingeleit:
		return true, nil
	}
	return false, &MSIFehler{uint32(r)}
}

// MSIInstallieren installiert paket mit den Eigenschaften eig (feste Werte,
// keine Eingaben). log: Protokolldatei des Installers im geschützten Ordner.
func MSIInstallieren(paket, eig, log string, r MSIRueckmeldung) (neustart bool, err error) {
	ende := msiStart(log, r)
	defer ende()
	p, _ := windows.UTF16PtrFromString(paket)
	e, _ := windows.UTF16PtrFromString(eig)
	rc, _, _ := pMsiInstallProductW.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(e)))
	return msiErgebnis(rc)
}

// MSIEntfernen deinstalliert das Produkt mit dem Produktcode produkt.
func MSIEntfernen(produkt, eig, log string, r MSIRueckmeldung) (neustart bool, err error) {
	ende := msiStart(log, r)
	defer ende()
	p, _ := windows.UTF16PtrFromString(produkt)
	e, _ := windows.UTF16PtrFromString(eig)
	rc, _, _ := pMsiConfigureProductExW.Call(uintptr(unsafe.Pointer(p)), 0, installStateAbsent, uintptr(unsafe.Pointer(e)))
	return msiErgebnis(rc)
}
