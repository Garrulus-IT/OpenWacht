// SPDX-License-Identifier: AGPL-3.0-only

package setup

// Verknüpfungen (.lnk) über IShellLinkW und IPersistFile, ohne weitere
// Abhängigkeit. COM wird im aufrufenden Thread eingerichtet; der Thread muss
// mit runtime.LockOSThread festliegen.

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	ole32             = windows.NewLazySystemDLL("ole32.dll")
	pCoInitializeEx   = ole32.NewProc("CoInitializeEx")
	pCoUninitialize   = ole32.NewProc("CoUninitialize")
	pCoCreateInstance = ole32.NewProc("CoCreateInstance")
	clsidShellLink    = windows.GUID{Data1: 0x00021401, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidIShellLinkW    = windows.GUID{Data1: 0x000214F9, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidIPersistFile   = windows.GUID{Data1: 0x0000010b, Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	errVerknuepfung   = errors.New("Verknüpfung")
)

type comObjekt struct{ vtbl *[32]uintptr }

func (o *comObjekt) ruf(i int, args ...uintptr) error {
	r, _, _ := syscall.SyscallN(o.vtbl[i], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	if int32(r) < 0 {
		return fmt.Errorf("%w: HRESULT %#x", errVerknuepfung, uint32(r))
	}
	return nil
}

func (o *comObjekt) frei() { syscall.SyscallN(o.vtbl[2], uintptr(unsafe.Pointer(o))) }

// COMStart richtet COM im aktuellen Thread ein (Apartment); Ende mit COMEnde.
func COMStart() error {
	r, _, _ := pCoInitializeEx.Call(0, 0x2 /* COINIT_APARTMENTTHREADED */)
	if int32(r) < 0 {
		return fmt.Errorf("COM: HRESULT %#x", uint32(r))
	}
	return nil
}

// COMEnde beendet COM im aktuellen Thread.
func COMEnde() { pCoUninitialize.Call() }

// Verknuepfung legt die Verknüpfung lnk auf ziel an (Beschreibung und
// Symbol aus ziel), vorhandene wird ersetzt.
func VerknuepfungAnlegen(lnk, ziel, beschreibung string) error {
	var sl *comObjekt
	r, _, _ := pCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidShellLink)), 0, 1, /* CLSCTX_INPROC_SERVER */
		uintptr(unsafe.Pointer(&iidIShellLinkW)), uintptr(unsafe.Pointer(&sl)))
	if int32(r) < 0 || sl == nil {
		return fmt.Errorf("%w: ShellLink nicht verfügbar (%#x)", errVerknuepfung, uint32(r))
	}
	defer sl.frei()
	z, d, b := utf16p(ziel), utf16p(dirVon(ziel)), utf16p(beschreibung)
	if err := sl.ruf(20, uintptr(unsafe.Pointer(z))); err != nil { // SetPath
		return err
	}
	if err := sl.ruf(9, uintptr(unsafe.Pointer(d))); err != nil { // SetWorkingDirectory
		return err
	}
	if err := sl.ruf(7, uintptr(unsafe.Pointer(b))); err != nil { // SetDescription
		return err
	}
	if err := sl.ruf(17, uintptr(unsafe.Pointer(z)), 0); err != nil { // SetIconLocation
		return err
	}
	var pf *comObjekt
	if err := sl.ruf(0, uintptr(unsafe.Pointer(&iidIPersistFile)), uintptr(unsafe.Pointer(&pf))); err != nil || pf == nil {
		return fmt.Errorf("%w: IPersistFile: %v", errVerknuepfung, err)
	}
	defer pf.frei()
	return pf.ruf(6, uintptr(unsafe.Pointer(utf16p(lnk))), 1) // Save
}

func utf16p(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(BisNullText(s))
	return p
}

func dirVon(p string) string {
	for i := len(p) - 1; i >= 0; i-- {
		if p[i] == '\\' || p[i] == '/' {
			return p[:i]
		}
	}
	return p
}
