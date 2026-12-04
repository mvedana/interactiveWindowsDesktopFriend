//go:build windows

package pet

import (
	"syscall"
	"unsafe"
)

const (
	gwlExStyle     = ^uintptr(19) // -20
	wsExNoActivate = 0x08000000
	dwmFrameBounds = 9
	dwmCloaked     = 14
)

var (
	procSetCapture            = user32.NewProc("SetCapture")
	procGetCapture            = user32.NewProc("GetCapture")
	procReleaseCapture        = user32.NewProc("ReleaseCapture")
	procEnumWindows           = user32.NewProc("EnumWindows")
	procIsWindowVisible       = user32.NewProc("IsWindowVisible")
	procIsIconic              = user32.NewProc("IsIconic")
	procGetWindowLongPtrW     = user32.NewProc("GetWindowLongPtrW")
	procGetClassNameW         = user32.NewProc("GetClassNameW")
	procGetWindowRect         = user32.NewProc("GetWindowRect")
	procDwmGetWindowAttribute = syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
)

func desktopWindowBounds(hwnd uintptr) (rect, bool) {
	if hwnd == 0 {
		return rect{}, false
	}
	visible, _, _ := procIsWindowVisible.Call(hwnd)
	iconic, _, _ := procIsIconic.Call(hwnd)
	if visible == 0 || iconic != 0 {
		return rect{}, false
	}
	style, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlExStyle)
	if style&(wsExToolWin|wsExNoActivate) != 0 {
		return rect{}, false
	}
	var class [64]uint16
	procGetClassNameW.Call(hwnd, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
	switch syscall.UTF16ToString(class[:]) {
	case "", "Progman", "WorkerW", "Shell_TrayWnd", "Shell_SecondaryTrayWnd", "#32768":
		return rect{}, false
	}
	var cloak uint32
	result, _, _ := procDwmGetWindowAttribute.Call(hwnd, dwmCloaked, uintptr(unsafe.Pointer(&cloak)), unsafe.Sizeof(cloak))
	if int32(result) >= 0 && cloak != 0 {
		return rect{}, false
	}
	var bounds rect
	result, _, _ = procDwmGetWindowAttribute.Call(hwnd, dwmFrameBounds, uintptr(unsafe.Pointer(&bounds)), unsafe.Sizeof(bounds))
	if int32(result) < 0 {
		if ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&bounds))); ok == 0 {
			return rect{}, false
		}
	}
	return bounds, bounds.Right-bounds.Left >= 48 && bounds.Bottom-bounds.Top >= 32
}

// Enumeration and collection both run synchronously on the app's window thread.
var enumeratedWindows []windowSurface
var enumerateWindow = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
	if bounds, ok := desktopWindowBounds(hwnd); ok {
		enumeratedWindows = append(enumeratedWindows, windowSurface{hwnd: hwnd, bounds: bounds})
	}
	return 1
})

func visibleWindowSurfaces() []windowSurface {
	enumeratedWindows = nil
	procEnumWindows.Call(enumerateWindow, 0)
	surfaces := enumeratedWindows
	enumeratedWindows = nil
	return surfaces
}
