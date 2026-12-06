// SPDX-License-Identifier: AGPL-3.0-only

package winui

import "golang.org/x/sys/windows"

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	advapi32 = windows.NewLazySystemDLL("advapi32.dll")
	uxtheme  = windows.NewLazySystemDLL("uxtheme.dll")
	msimg32  = windows.NewLazySystemDLL("msimg32.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")

	pDefWindowProcW         = user32.NewProc("DefWindowProcW")
	pSendMessageW           = user32.NewProc("SendMessageW")
	pGetClientRect          = user32.NewProc("GetClientRect")
	pGetWindowTextLengthW   = user32.NewProc("GetWindowTextLengthW")
	pGetDpiForWindow        = user32.NewProc("GetDpiForWindow")
	pGetDpiForSystem        = user32.NewProc("GetDpiForSystem")
	pGetFocus               = user32.NewProc("GetFocus")
	pInvalidateRect         = user32.NewProc("InvalidateRect")
	pBeginPaint             = user32.NewProc("BeginPaint")
	pEndPaint               = user32.NewProc("EndPaint")
	pFillRect               = user32.NewProc("FillRect")
	pDrawTextW              = user32.NewProc("DrawTextW")
	pGetDC                  = user32.NewProc("GetDC")
	pReleaseDC              = user32.NewProc("ReleaseDC")
	pTrackMouseEvent        = user32.NewProc("TrackMouseEvent")
	pLoadImageW             = user32.NewProc("LoadImageW")
	pSetWindowLongPtrW      = user32.NewProc("SetWindowLongPtrW")
	pCallWindowProcW        = user32.NewProc("CallWindowProcW")
	pGetModuleHandleW       = kernel32.NewProc("GetModuleHandleW")
	pGetProcAddress         = kernel32.NewProc("GetProcAddress")
	pRegGetValueW           = advapi32.NewProc("RegGetValueW")
	pSetWindowTheme         = uxtheme.NewProc("SetWindowTheme")
	pAlphaBlend             = msimg32.NewProc("AlphaBlend")
	pDwmSetWindowAttribute  = dwmapi.NewProc("DwmSetWindowAttribute")
	pAddFontMemResourceEx   = gdi32.NewProc("AddFontMemResourceEx")
	pCreateDIBSection       = gdi32.NewProc("CreateDIBSection")
	pCreatePen              = gdi32.NewProc("CreatePen")
	pMoveToEx               = gdi32.NewProc("MoveToEx")
	pLineTo                 = gdi32.NewProc("LineTo")
	pCreateFontW            = gdi32.NewProc("CreateFontW")
	pDeleteObject           = gdi32.NewProc("DeleteObject")
	pCreateSolidBrush       = gdi32.NewProc("CreateSolidBrush")
	pSelectObject           = gdi32.NewProc("SelectObject")
	pSetTextColor           = gdi32.NewProc("SetTextColor")
	pSetBkMode              = gdi32.NewProc("SetBkMode")
	pRoundRect              = gdi32.NewProc("RoundRect")
	pGetStockObject         = gdi32.NewProc("GetStockObject")
	pEllipse                = gdi32.NewProc("Ellipse")
	pGetSysColor            = user32.NewProc("GetSysColor")
	pSystemParametersInfoW  = user32.NewProc("SystemParametersInfoW")
	pCreateCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	pCreateCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	pBitBlt                 = gdi32.NewProc("BitBlt")
	pDeleteDC               = gdi32.NewProc("DeleteDC")
	pGetTextExtentPoint32W  = gdi32.NewProc("GetTextExtentPoint32W")
)

const (
	hkeyCurrentUser = 0x80000001
	rrfRtDword      = 0x00000010
	fwNormal        = 400
	fwBold          = 700
	nullPen         = 8
	nullBrush       = 5
	transparent     = 1
	srcCopy         = 0x00CC0020
	psSolid         = 0
	psDash          = 1
	acSrcAlpha      = 1
	biRGB           = 0
	dibRGBColors    = 0
	imageIcon       = 1
	tmeLeave        = 0x00000002
	dwmwaDarkMode   = 20          // DWMWA_USE_IMMERSIVE_DARK_MODE
	gwlpWndProc     = ^uintptr(3) // -4

	wmSetFocus  = 0x0007
	wmKillFocus = 0x0008
	wmPaint     = 0x000F
	wmGetFont   = 0x0031
	wmNcDestroy = 0x0082

	// DrawText
	DtCenter      = 0x0001
	DtRight       = 0x0002
	DtVCenter     = 0x0004
	DtWordBreak   = 0x0010
	DtSingleLine  = 0x0020
	DtCalcRect    = 0x0400
	DtNoPrefix    = 0x0800
	DtEndEllipsis = 0x8000
)
