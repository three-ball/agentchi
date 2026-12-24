//go:build windows

package focus

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// On Windows a window's class is its program name (claude, chatgpt, windowsterminal, ...).
func init() {
	desktops = []string{"claude", "chatgpt"}
	terminals = []string{
		"windowsterminal", "cmd", "powershell", "pwsh", "mintty", "wezterm", "alacritty",
		"code", "cursor", "windsurf", "zed", "idea64", "pycharm64", "goland64", "webstorm64",
	}
}

var (
	user32               = windows.NewLazySystemDLL("user32.dll")
	pIsWindowVisible     = user32.NewProc("IsWindowVisible")
	pGetWindowTextW      = user32.NewProc("GetWindowTextW")
	pIsIconic            = user32.NewProc("IsIconic")
	pShowWindow          = user32.NewProc("ShowWindow")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pKeybdEvent          = user32.NewProc("keybd_event")
)

type win32 struct{}

func dialDesktop() (backend, error) { return win32{}, nil }

func (win32) close() {}

// NewCallback slots are never freed, so there is one callback; it appends to the slice passed as lparam.
var enumCallback = syscall.NewCallback(func(hwnd, lparam uintptr) uintptr {
	out := (*[]Window)(*(*unsafe.Pointer)(unsafe.Pointer(&lparam)))
	if v, _, _ := pIsWindowVisible.Call(hwnd); v == 0 {
		return 1
	}
	var title [512]uint16
	n, _, _ := pGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&title[0])), uintptr(len(title)))
	if n == 0 {
		return 1
	}
	exe := program(windows.HWND(hwnd))
	*out = append(*out, Window{ID: uint32(hwnd), Class: exe, Inst: exe, Title: windows.UTF16ToString(title[:n])})
	return 1
})

func (win32) windows() []Window {
	var out []Window
	_ = windows.EnumWindows(enumCallback, unsafe.Pointer(&out))
	return out
}

// program is the lower-case file name, without .exe, of the process that owns hwnd ("" when it cannot be read).
func program(hwnd windows.HWND) string {
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err != nil {
		return ""
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	var buf [windows.MAX_PATH]uint16
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) != nil {
		return ""
	}
	return strings.TrimSuffix(strings.ToLower(filepath.Base(windows.UTF16ToString(buf[:n]))), ".exe")
}

func (win32) raise(id uint32) error {
	hwnd := uintptr(id)
	if min, _, _ := pIsIconic.Call(hwnd); min != 0 {
		pShowWindow.Call(hwnd, 9) // SW_RESTORE
	}
	if ok, _, _ := pSetForegroundWindow.Call(hwnd); ok != 0 {
		return nil
	}
	// Windows refuses focus changes from a program in the background; a tap of Alt lifts that for the next call.
	pKeybdEvent.Call(0x12, 0, 0, 0)
	pKeybdEvent.Call(0x12, 0, 2, 0) // KEYEVENTF_KEYUP
	if ok, _, err := pSetForegroundWindow.Call(hwnd); ok == 0 {
		return err
	}
	return nil
}

// desktopDirs are the folders Claude Desktop may keep its session records in: %APPDATA%, or one of the places the
// packaged (MSIX) app uses under %LOCALAPPDATA%.
func desktopDirs() []string {
	dirs := []string{desktopDir()}
	if local := os.Getenv("LOCALAPPDATA"); local != "" {
		pkg, _ := filepath.Glob(filepath.Join(local, "Packages", "Claude_*", "LocalCache", "Roaming", "Claude", "claude-code-sessions"))
		dirs = append(dirs, pkg...)
		// Where the MSIX app of late 2026 keeps them (seen on a Windows 11 PC).
		data, _ := filepath.Glob(filepath.Join(local, "Claude-Data", "*", "claude-code-sessions"))
		dirs = append(dirs, data...)
	}
	return dirs
}
