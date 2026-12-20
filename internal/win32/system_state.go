package win32

import (
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

var (
	procSHQueryUserNotificationState = shell32.NewProc("SHQueryUserNotificationState")
	procGetForegroundWindow          = user32.NewProc("GetForegroundWindow")
	procGetClassNameW                = user32.NewProc("GetClassNameW")
)

const personalizeKeyPath = `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`

func IsSystemLightTheme() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, personalizeKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	val, _, err := k.GetIntegerValue("AppsUseLightTheme")
	if err != nil {
		return false
	}
	return val != 0
}

func IsForegroundFullscreen(selfHWND uintptr) bool {
	var state uint32
	if r, _, _ := procSHQueryUserNotificationState.Call(uintptr(unsafe.Pointer(&state))); r == 0 {
		if state == 2 || state == 3 || state == 4 {
			return true
		}
	}
	fg, _, _ := procGetForegroundWindow.Call()
	if fg == 0 || fg == selfHWND {
		return false
	}
	var clsBuf [64]uint16
	n, _, _ := procGetClassNameW.Call(fg, uintptr(unsafe.Pointer(&clsBuf[0])), uintptr(len(clsBuf)))
	if n > 0 {
		cls := utf16ToString(clsBuf[:n])
		if cls == "Progman" || cls == "WorkerW" || cls == "Shell_TrayWnd" {
			return false
		}
	}
	var rect RECT
	if r, _, _ := procGetWindowRect.Call(fg, uintptr(unsafe.Pointer(&rect))); r == 0 {
		return false
	}
	for _, m := range EnumMonitors() {
		if rect.Left <= m.Full.Left && rect.Top <= m.Full.Top && rect.Right >= m.Full.Right && rect.Bottom >= m.Full.Bottom {
			return true
		}
	}
	return false
}

func utf16ToString(u []uint16) string {
	for i, v := range u {
		if v == 0 {
			u = u[:i]
			break
		}
	}
	if len(u) == 0 {
		return ""
	}
	runes := make([]rune, len(u))
	for i, v := range u {
		runes[i] = rune(v)
	}
	return string(runes)
}
