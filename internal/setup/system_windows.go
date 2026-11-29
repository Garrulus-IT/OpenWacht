// SPDX-License-Identifier: AGPL-3.0-only

package setup

// Systemaufrufe der Setup-Programme. DLLs nur aus dem Systemordner
// (windows.NewLazySystemDLL); Systempfade über Known Folders, nie aus
// Umgebungsvariablen oder dem Arbeitsverzeichnis (das Setup liegt oft im
// Ordner Downloads).

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	user32   = windows.NewLazySystemDLL("user32.dll")
	advapi32 = windows.NewLazySystemDLL("advapi32.dll")
	version  = windows.NewLazySystemDLL("version.dll")
	wtsapi32 = windows.NewLazySystemDLL("wtsapi32.dll")

	pGetUserDefaultUILanguage    = kernel32.NewProc("GetUserDefaultUILanguage")
	pGetFileVersionInfoSizeW     = version.NewProc("GetFileVersionInfoSizeW")
	pGetFileVersionInfoW         = version.NewProc("GetFileVersionInfoW")
	pVerQueryValueW              = version.NewProc("VerQueryValueW")
	pWTSQuerySessionInformationW = wtsapi32.NewProc("WTSQuerySessionInformationW")
	pWTSFreeMemory               = wtsapi32.NewProc("WTSFreeMemory")
	pCreateProcessWithTokenW     = advapi32.NewProc("CreateProcessWithTokenW")
)

// NurSystemDLLs: Ab hier sucht Windows nachgeladene DLLs nur noch im
// Systemordner (LOAD_LIBRARY_SEARCH_SYSTEM32), nie neben der exe oder im
// Arbeitsverzeichnis. Als erste Zeile in main aufrufen.
func NurSystemDLLs() {
	windows.SetDefaultDllDirectories(windows.LOAD_LIBRARY_SEARCH_SYSTEM32)
}

// UISprache: Sprache der Windows-Oberfläche des Benutzers.
func UISprache() Sprache {
	id, _, _ := pGetUserDefaultUILanguage.Call()
	return SpracheAus(uint16(id))
}

// EinmalStarten: systemweiter Mutex (Global\…, auch über Sitzungen hinweg).
// false: Das Setup läuft schon. Der Mutex bleibt bis zum Prozessende.
func EinmalStarten(name string) bool {
	h, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(`Global\`+name))
	if h == 0 {
		return false
	}
	return !errors.Is(err, windows.ERROR_ALREADY_EXISTS)
}

// Ordner: Known Folder (ProgramFiles, ProgramData, CommonPrograms, PublicDesktop).
func Ordner(id *windows.KNOWNFOLDERID) (string, error) {
	return windows.KnownFolderPath(id, 0)
}

// ProgrammOrdner: C:\Program Files (für die Architektur des Setups).
func ProgrammOrdner() (string, error) { return Ordner(windows.FOLDERID_ProgramFiles) }

// WindowsArch: Architektur von Windows ("amd64", "arm64"), leer wenn unbekannt.
// Ein amd64-Setup läuft auf ARM64 emuliert; IsWow64Process2 nennt dann den
// echten Prozessor.
func WindowsArch() string {
	var proc, native uint16
	if err := windows.IsWow64Process2(windows.CurrentProcess(), &proc, &native); err != nil {
		return ""
	}
	return maschine(native)
}

func maschine(m uint16) string {
	switch m {
	case 0x8664:
		return "amd64"
	case 0xAA64:
		return "arm64"
	case 0x014c:
		return "386"
	}
	return ""
}

// WindowsZuAlt: älter als Windows 10 bzw. Server 2016.
func WindowsZuAlt() bool {
	return windows.RtlGetVersion().MajorVersion < 10
}

// Dateiversion: Version aus der VERSIONINFO einer exe; Null, wenn es die
// Datei oder die Angabe nicht gibt.
func Dateiversion(pfad string) Version {
	p, err := windows.UTF16PtrFromString(pfad)
	if err != nil {
		return Version{}
	}
	n, _, _ := pGetFileVersionInfoSizeW.Call(uintptr(unsafe.Pointer(p)), 0)
	if n == 0 {
		return Version{}
	}
	buf := make([]byte, n)
	if r, _, _ := pGetFileVersionInfoW.Call(uintptr(unsafe.Pointer(p)), 0, n, uintptr(unsafe.Pointer(&buf[0]))); r == 0 {
		return Version{}
	}
	var fi *struct {
		Signature, StrucVersion, FileVersionMS, FileVersionLS uint32
	}
	var l uint32
	wurzel, _ := windows.UTF16PtrFromString(`\`)
	if r, _, _ := pVerQueryValueW.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(wurzel)),
		uintptr(unsafe.Pointer(&fi)), uintptr(unsafe.Pointer(&l))); r == 0 || fi == nil || fi.Signature != 0xFEEF04BD {
		return Version{}
	}
	return Version{int(fi.FileVersionMS >> 16), int(fi.FileVersionMS & 0xffff), int(fi.FileVersionLS >> 16)}
}

// PEArch: Architektur einer exe aus dem PE-Kopf ("amd64", "arm64"), leer
// bei Fehler.
func PEArch(pfad string) string {
	f, err := os.Open(pfad)
	if err != nil {
		return ""
	}
	defer f.Close()
	return peArch(f)
}

// Nutzlast: eingebettete Daten (RCDATA mit der Nummer id) aus der eigenen exe.
func Nutzlast(id int) ([]byte, error) {
	mod := windows.Handle(0)
	if err := windows.GetModuleHandleEx(0, nil, &mod); err != nil {
		return nil, err
	}
	res, err := windows.FindResource(mod, windows.ResourceID(id), windows.RT_RCDATA)
	if err != nil {
		return nil, fmt.Errorf("Ressource %d fehlt: %w", id, err)
	}
	return windows.LoadResourceData(mod, res)
}

// GeschuetzterOrdner legt unter ProgramData einen neuen Ordner mit
// Zufallsnamen an, in einem Schritt samt Rechteliste (nur SYSTEM und
// Administratoren, ohne Vererbung). Weil der Name zufällig ist und der Ordner
// neu sein muss (CreateDirectory scheitert an einem vorhandenen), kann ihn
// niemand vorher anlegen oder durch eine Verknüpfung ersetzen.
func GeschuetzterOrdner(praefix string) (string, error) {
	basis, err := Ordner(windows.FOLDERID_ProgramData)
	if err != nil {
		return "", err
	}
	z := make([]byte, 12)
	if _, err := rand.Read(z); err != nil {
		return "", err
	}
	dir := filepath.Join(basis, praefix+"-"+hex.EncodeToString(z))
	if err := OrdnerMitRechten(dir); err != nil {
		return "", err
	}
	return dir, nil
}

// SDDLNurAdmins: Eigentümer Administratoren, Vollzugriff für SYSTEM und
// Administratoren, geschützt (keine Vererbung von oben).
const SDDLNurAdmins = "O:BAD:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)"

// OrdnerMitRechten legt dir neu an (CreateDirectory mit SDDLNurAdmins);
// gibt es dir schon, ist das ein Fehler.
func OrdnerMitRechten(dir string) error {
	sd, err := windows.SecurityDescriptorFromString(SDDLNurAdmins)
	if err != nil {
		return err
	}
	p, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}
	sa := windows.SecurityAttributes{SecurityDescriptor: sd}
	sa.Length = uint32(unsafe.Sizeof(sa))
	if err := windows.CreateDirectory(p, &sa); err != nil {
		return fmt.Errorf("Ordner %s anlegen: %w", dir, err)
	}
	return nil
}

// Verknuepfung: Ist pfad ein Reparse Point (Junction, symbolische
// Verknüpfung)? Nicht vorhanden gilt als nein.
func Verknuepfung(pfad string) bool {
	fi, err := os.Lstat(pfad)
	if err != nil {
		return false
	}
	if a, ok := fi.Sys().(*syscall.Win32FileAttributeData); ok {
		return a.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
	}
	return fi.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0
}

// GepruefteDatei: geschriebene Datei, geprüft und danach nur lesend, ohne
// Schreib- und Löschfreigabe offen gehalten, bis Schliessen. Solange kann sie niemand
// ändern, ersetzen oder löschen; andere dürfen sie nur lesen (z. B. der
// Windows Installer).
type GepruefteDatei struct {
	Pfad string
	h    windows.Handle
}

// SchreibenUndPruefen legt pfad neu an (vorhandene Datei: Fehler), schreibt
// daten, liest sie über dasselbe Handle zurück und vergleicht die SHA-256
// mit sum. Die eingebettete Prüfsumme schützt gegen Tausch nach dem
// Schreiben; die Echtheit der Daten selbst kommt von der Signatur des Setups.
func SchreibenUndPruefen(pfad string, daten []byte, sum [32]byte) (*GepruefteDatei, error) {
	if got := sha256.Sum256(daten); subtle.ConstantTimeCompare(got[:], sum[:]) != 1 {
		return nil, errors.New("eingebettete Daten passen nicht zur Prüfsumme")
	}
	p, err := windows.UTF16PtrFromString(pfad)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(p, windows.GENERIC_READ|windows.GENERIC_WRITE, windows.FILE_SHARE_READ, nil,
		windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, fmt.Errorf("%s anlegen: %w", pfad, err)
	}
	d := &GepruefteDatei{Pfad: pfad, h: h}
	f := os.NewFile(uintptr(h), pfad)
	fehler := func(err error) (*GepruefteDatei, error) {
		d.Schliessen(true)
		return nil, err
	}
	if _, err := f.Write(daten); err != nil {
		return fehler(err)
	}
	if err := windows.FlushFileBuffers(h); err != nil {
		return fehler(err)
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return fehler(err)
	}
	hs := sha256.New()
	if _, err := io.Copy(hs, f); err != nil {
		return fehler(err)
	}
	if subtle.ConstantTimeCompare(hs.Sum(nil), sum[:]) != 1 {
		return fehler(errors.New("geschriebene Datei passt nicht zur Prüfsumme"))
	}
	// Das Schreibrecht abgeben: Solange dieses Handle schreiben darf, kann
	// niemand die Datei mit Schreibsperre öffnen, und genau so öffnet der
	// Windows Installer sein Paket (sonst Fehler 1619). Nur lesend neu
	// öffnen, ohne Schreib- und Löschfreigabe, und noch einmal prüfen.
	windows.CloseHandle(h)
	d.h = 0
	h, err = windows.CreateFile(p, windows.GENERIC_READ, windows.FILE_SHARE_READ, nil,
		windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		os.Remove(pfad)
		return nil, fmt.Errorf("%s lesend öffnen: %w", pfad, err)
	}
	d.h = h
	f = os.NewFile(uintptr(h), pfad)
	hs.Reset()
	if _, err := io.Copy(hs, f); err != nil {
		return fehler(err)
	}
	if subtle.ConstantTimeCompare(hs.Sum(nil), sum[:]) != 1 {
		return fehler(errors.New("Datei hat sich nach dem Schreiben geändert"))
	}
	return d, nil
}

// Schliessen gibt das Handle frei und löscht die Datei, wenn loeschen.
func (d *GepruefteDatei) Schliessen(loeschen bool) {
	if d == nil || d.h == 0 {
		return
	}
	windows.CloseHandle(d.h)
	d.h = 0
	if loeschen {
		os.Remove(d.Pfad)
	}
}

// LoeschenBeimNeustart: Windows löscht pfad beim nächsten Start (für eine
// laufende exe oder einen Ordner, der noch nicht leer ist).
func LoeschenBeimNeustart(pfad string) error {
	p, err := windows.UTF16PtrFromString(pfad)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(p, nil, windows.MOVEFILE_DELAY_UNTIL_REBOOT)
}

// Beiseite benennt eine Datei, die gerade läuft, in einen zufälligen Namen
// im selben Ordner um und lässt sie beim nächsten Start löschen. So ist der
// ursprüngliche Name sofort frei, und eine spätere Installation desselben
// Namens wird beim Neustart nicht mitgelöscht.
func Beiseite(pfad string) error {
	z := make([]byte, 6)
	rand.Read(z)
	neu := pfad + "." + hex.EncodeToString(z) + ".alt"
	if err := os.Rename(pfad, neu); err != nil {
		return err
	}
	return LoeschenBeimNeustart(neu)
}

// Prozess: ein laufendes Programm.
type Prozess struct {
	PID, Sitzung uint32
	Benutzer     string
}

// Prozesse: alle Prozesse aller Sitzungen, deren Programmdatei pfad ist.
func Prozesse(pfad string) []Prozess {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil
	}
	defer windows.CloseHandle(snap)
	var e windows.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	name := strings.ToLower(filepath.Base(pfad))
	var l []Prozess
	for err := windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if strings.ToLower(windows.UTF16ToString(e.ExeFile[:])) != name {
			continue
		}
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, e.ProcessID)
		if err != nil {
			continue
		}
		buf := make([]uint16, windows.MAX_LONG_PATH)
		n := uint32(len(buf))
		err = windows.QueryFullProcessImageName(h, 0, &buf[0], &n)
		windows.CloseHandle(h)
		if err != nil || !strings.EqualFold(windows.UTF16ToString(buf[:n]), pfad) {
			continue
		}
		p := Prozess{PID: e.ProcessID}
		windows.ProcessIdToSessionId(e.ProcessID, &p.Sitzung)
		p.Benutzer = sitzungsBenutzer(p.Sitzung)
		l = append(l, p)
	}
	return l
}

func sitzungsBenutzer(s uint32) string {
	var p *uint16
	var n uint32
	if r, _, _ := pWTSQuerySessionInformationW.Call(0, uintptr(s), 5 /* WTSUserName */, uintptr(unsafe.Pointer(&p)), uintptr(unsafe.Pointer(&n))); r == 0 || p == nil {
		return ""
	}
	defer pWTSFreeMemory.Call(uintptr(unsafe.Pointer(p)))
	return windows.UTF16PtrToString(p)
}

// AlsBenutzerStarten startet exe ohne Administratorrechte als der Benutzer,
// dem die Shell (Explorer) gehört: Token der Shell kopieren und damit
// CreateProcessWithTokenW. So läuft das Programm wie vom Startmenü aus,
// auch wenn bei der UAC-Abfrage ein anderes Administratorkonto eingegeben
// wurde. Gibt es keine Shell oder scheitert ein Schritt, startet nichts.
func AlsBenutzerStarten(exe string) error {
	privileg("SeIncreaseQuotaPrivilege") // laut Windows-Beispiel nötig; fehlt es, versucht es der Aufruf trotzdem
	shell := windows.GetShellWindow()
	if shell == 0 {
		return errors.New("keine Shell (Explorer) gefunden")
	}
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(shell, &pid); err != nil || pid == 0 {
		return errors.New("Prozess der Shell nicht gefunden")
	}
	ph, err := windows.OpenProcess(windows.PROCESS_QUERY_INFORMATION, false, pid)
	if err != nil {
		return fmt.Errorf("Shell öffnen: %w", err)
	}
	defer windows.CloseHandle(ph)
	var st windows.Token
	if err := windows.OpenProcessToken(ph, windows.TOKEN_DUPLICATE, &st); err != nil {
		return fmt.Errorf("Token der Shell: %w", err)
	}
	defer st.Close()
	var t windows.Token
	if err := windows.DuplicateTokenEx(st, windows.TOKEN_QUERY|windows.TOKEN_ASSIGN_PRIMARY|windows.TOKEN_DUPLICATE|
		windows.TOKEN_ADJUST_DEFAULT|windows.TOKEN_ADJUST_SESSIONID, nil, windows.SecurityImpersonation, windows.TokenPrimary, &t); err != nil {
		return fmt.Errorf("Token kopieren: %w", err)
	}
	defer t.Close()
	if t.IsElevated() {
		return errors.New("die Shell läuft mit Administratorrechten")
	}
	app, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	cmd, _ := windows.UTF16FromString(`"` + exe + `"`)
	dir, _ := windows.UTF16PtrFromString(filepath.Dir(exe))
	var si windows.StartupInfo
	si.Cb = uint32(unsafe.Sizeof(si))
	var pi windows.ProcessInformation
	r, _, err := pCreateProcessWithTokenW.Call(uintptr(t), 0, uintptr(unsafe.Pointer(app)), uintptr(unsafe.Pointer(&cmd[0])),
		0, 0, uintptr(unsafe.Pointer(dir)), uintptr(unsafe.Pointer(&si)), uintptr(unsafe.Pointer(&pi)))
	if r == 0 {
		return fmt.Errorf("Start als Benutzer: %w", err)
	}
	windows.CloseHandle(pi.Thread)
	windows.CloseHandle(pi.Process)
	return nil
}

func privileg(name string) {
	var t windows.Token
	if windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES|windows.TOKEN_QUERY, &t) != nil {
		return
	}
	defer t.Close()
	var luid windows.LUID
	if windows.LookupPrivilegeValue(nil, windows.StringToUTF16Ptr(name), &luid) != nil {
		return
	}
	tp := windows.Tokenprivileges{PrivilegeCount: 1}
	tp.Privileges[0] = windows.LUIDAndAttributes{Luid: luid, Attributes: windows.SE_PRIVILEGE_ENABLED}
	windows.AdjustTokenPrivileges(t, false, &tp, 0, nil, nil)
}

// Ereignis schreibt eine Fehlermeldung in das Ereignisprotokoll
// „Anwendung“ mit der Quelle quelle.
func Ereignis(quelle, text string) {
	h, err := windows.RegisterEventSource(nil, windows.StringToUTF16Ptr(quelle))
	if err != nil {
		return
	}
	defer windows.DeregisterEventSource(h)
	s := []*uint16{windows.StringToUTF16Ptr(text)}
	windows.ReportEvent(h, windows.EVENTLOG_ERROR_TYPE, 0, 1, 0, 1, 0, &s[0], nil)
}

func geschuetzterProtokollOrdner(praefix string) (string, error) { return GeschuetzterOrdner(praefix) }

// Meldung zeigt einen einfachen Hinweis von Windows (vor dem Fenster).
func Meldung(titel, text string) {
	windows.MessageBox(0, windows.StringToUTF16Ptr(text), windows.StringToUTF16Ptr(titel), windows.MB_OK|windows.MB_ICONWARNING)
}
