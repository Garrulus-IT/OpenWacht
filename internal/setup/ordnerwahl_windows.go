// SPDX-License-Identifier: AGPL-3.0-only

package setup

// Ordnerauswahl über den Windows-Dialog (IFileOpenDialog im Ordnermodus),
// ohne weitere Abhängigkeit. Läuft im Fenster-Thread des Assistenten.

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	clsidFileOpenDialog = windows.GUID{Data1: 0xDC1C5A9C, Data2: 0xE88A, Data3: 0x4DDE, Data4: [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	iidIFileOpenDialog  = windows.GUID{Data1: 0xD57C7288, Data2: 0xD4AD, Data3: 0x4768, Data4: [8]byte{0xBE, 0x02, 0x9D, 0x96, 0x95, 0x32, 0xD9, 0x60}}
	pCoTaskMemFree      = ole32.NewProc("CoTaskMemFree")
)

const (
	fosPickFolders      = 0x20
	fosForceFileSystem  = 0x40
	fosPathMustExist    = 0x800
	sigdnFileSysPath    = 0x80058000
	hresultAbgebrochen  = 0x800704C7 // HRESULT_FROM_WIN32(ERROR_CANCELLED)
	vtShow              = 3          // IModalWindow::Show
	vtSetOptions        = 9          // IFileDialog::SetOptions
	vtGetOptions        = 10         // IFileDialog::GetOptions
	vtSetTitle          = 17         // IFileDialog::SetTitle
	vtGetResult         = 20         // IFileDialog::GetResult
	vtShellGetDisplayNm = 5          // IShellItem::GetDisplayName
)

// OrdnerWaehlen zeigt den Windows-Dialog zur Ordnerauswahl über dem Fenster
// des Assistenten. Ergebnis: vollständiger Pfad; leer, wenn abgebrochen.
func (a *Assistent) OrdnerWaehlen(titel string) (string, error) {
	if err := COMStart(); err != nil {
		return "", err
	}
	defer COMEnde()
	var d *comObjekt
	r, _, _ := pCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidFileOpenDialog)), 0, 1, /* CLSCTX_INPROC_SERVER */
		uintptr(unsafe.Pointer(&iidIFileOpenDialog)), uintptr(unsafe.Pointer(&d)))
	if int32(r) < 0 || d == nil {
		return "", fmt.Errorf("Ordnerauswahl nicht verfügbar (%#x)", uint32(r))
	}
	defer d.frei()
	var opt uint32
	if err := d.ruf(vtGetOptions, uintptr(unsafe.Pointer(&opt))); err != nil {
		return "", err
	}
	if err := d.ruf(vtSetOptions, uintptr(opt|fosPickFolders|fosForceFileSystem|fosPathMustExist)); err != nil {
		return "", err
	}
	if titel != "" {
		d.ruf(vtSetTitle, uintptr(unsafe.Pointer(utf16p(titel))))
	}
	hr, _, _ := syscall.SyscallN(d.vtbl[vtShow], uintptr(unsafe.Pointer(d)), uintptr(a.hwnd))
	if uint32(hr) == hresultAbgebrochen {
		return "", nil
	}
	if int32(hr) < 0 {
		return "", fmt.Errorf("Ordnerauswahl: HRESULT %#x", uint32(hr))
	}
	var item *comObjekt
	if err := d.ruf(vtGetResult, uintptr(unsafe.Pointer(&item))); err != nil || item == nil {
		return "", fmt.Errorf("Ordnerauswahl: kein Ergebnis (%v)", err)
	}
	defer item.frei()
	var p *uint16
	if err := item.ruf(vtShellGetDisplayNm, sigdnFileSysPath, uintptr(unsafe.Pointer(&p))); err != nil || p == nil {
		return "", fmt.Errorf("Ordnerauswahl: Pfad nicht lesbar (%v)", err)
	}
	defer pCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	return windows.UTF16PtrToString(p), nil
}
