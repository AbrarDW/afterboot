// Package win holds Afterboot's Windows API calls.
package win

import (
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"afterboot/internal/core"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	dwmapi   = windows.NewLazySystemDLL("dwmapi.dll")
	ole32    = windows.NewLazySystemDLL("ole32.dll")

	pEnumWindows   = user32.NewProc("EnumWindows")
	pIsVisible     = user32.NewProc("IsWindowVisible")
	pGetWindow     = user32.NewProc("GetWindow")
	pGetText       = user32.NewProc("GetWindowTextW")
	pGetClass      = user32.NewProc("GetClassNameW")
	pGetWindowLong = user32.NewProc("GetWindowLongPtrW")
	pDwmGet        = dwmapi.NewProc("DwmGetWindowAttribute")
	pGetAppID      = kernel32.NewProc("GetApplicationUserModelId")
	pPropStore     = shell32.NewProc("SHGetPropertyStoreForWindow")
	pPropClear     = ole32.NewProc("PropVariantClear")
	pCoCreate      = ole32.NewProc("CoCreateInstance")
)

const (
	gwOwner         = 4
	wsExToolWindow  = 0x80
	dwmwaCloaked    = 14
	cloakedByShell  = 2
	classFrame      = "ApplicationFrameWindow"
	classCoreWindow = "Windows.UI.Core.CoreWindow"
)

var (
	enumMu   sync.Mutex
	enumOut  []uintptr
	enumProc = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		enumOut = append(enumOut, hwnd)
		return 1
	})
)

func topLevel() []uintptr {
	enumMu.Lock()
	defer enumMu.Unlock()
	enumOut = nil
	pEnumWindows.Call(enumProc, 0)
	return enumOut
}

// OpenWindows lists the real application windows that are open now.
func OpenWindows() []core.Window {
	// Reading a window's app ID needs COM on this thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED) == nil {
		defer windows.CoUninitialize()
	}

	monitors := listMonitors()
	cache := map[uint32]process{}
	var folders map[uintptr][]core.Folder // read only if Explorer is open
	var out []core.Window
	for _, hwnd := range topLevel() {
		// Skip our own windows before reading any title. Reading one waits for
		// its thread, which during shutdown is waiting for us.
		var pid uint32
		windows.GetWindowThreadProcessId(windows.HWND(hwnd), &pid)
		if pid == windows.GetCurrentProcessId() {
			continue
		}
		class := readText(pGetClass, hwnd)
		if !isAppWindow(hwnd, class) {
			continue
		}
		title := readText(pGetText, hwnd)
		if title == "" {
			continue
		}
		p, ok := cache[pid]
		if !ok {
			p = readProcess(pid)
			cache[pid] = p
		}
		w := core.Window{TitleID: titleID(title), Class: class, Kind: core.KindDesktop,
			Exe: p.exe, Args: p.args, AppID: p.appID, Elevated: p.elevated}
		switch {
		case class == classFrame:
			w.Kind, w.Exe, w.Args, w.AppID = core.KindPackaged, "", "", windowAppID(hwnd)
		case core.ExeName(p.exe) == "explorer.exe":
			if class != "CabinetWClass" { // desktop, taskbar and so on
				continue
			}
			if folders == nil {
				if folders = explorerFolders(); folders == nil {
					folders = map[uintptr][]core.Folder{}
				}
			}
			w.Kind, w.Args = core.KindExplorer, ""
			w.Folders = visibleFirst(folders[hwnd], title)
		case p.appID != "":
			w.Kind = core.KindPackaged
		case class == "ConsoleWindowClass":
			w.Kind = core.KindConsole
		}
		if (w.Exe == "" && w.AppID == "") || core.Excluded(w) {
			continue
		}
		w.Handle, w.Placement = hwnd, readPlacement(hwnd, monitors)
		out = append(out, w)
	}
	return out
}

func isAppWindow(hwnd uintptr, class string) bool {
	if v, _, _ := pIsVisible.Call(hwnd); v == 0 {
		return false
	}
	if owner, _, _ := pGetWindow.Call(hwnd, gwOwner); owner != 0 {
		return false
	}
	style, _, _ := pGetWindowLong.Call(hwnd, ^uintptr(19)) // GWL_EXSTYLE = -20
	if style&wsExToolWindow != 0 {
		return false
	}
	var cloaked uint32
	pDwmGet.Call(hwnd, dwmwaCloaked, uintptr(unsafe.Pointer(&cloaked)), 4)
	if cloaked == 0 {
		return true
	}
	// The shell hides windows on other virtual desktops, which we want, and
	// suspended Store apps, which we don't.
	return cloaked == cloakedByShell && class != classFrame && class != classCoreWindow
}

func readText(p *windows.LazyProc, hwnd uintptr) string {
	buf := make([]uint16, 512)
	p.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return windows.UTF16ToString(buf)
}

type process struct {
	exe, args, appID string
	elevated         bool
}

func readProcess(pid uint32) process {
	var p process
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return p
	}
	defer windows.CloseHandle(h)

	buf := make([]uint16, 32768)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) == nil {
		p.exe = windows.UTF16ToString(buf[:n])
	}
	p.args = core.ArgsOf(commandLine(h), p.exe)

	var token windows.Token
	if windows.OpenProcessToken(h, windows.TOKEN_QUERY, &token) == nil {
		p.elevated = token.IsElevated()
		token.Close()
	} else {
		p.elevated = true // Windows refuses this for administrator processes
	}

	id := make([]uint16, 256)
	n = uint32(len(id))
	if r, _, _ := pGetAppID.Call(uintptr(h), uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&id[0]))); r == 0 {
		p.appID = windows.UTF16ToString(id)
	}
	return p
}

// commandLine uses a call Microsoft doesn't fully document, so failure means "unknown".
func commandLine(h windows.Handle) string {
	var size uint32
	windows.NtQueryInformationProcess(h, windows.ProcessCommandLineInformation, nil, 0, &size)
	if size < uint32(unsafe.Sizeof(windows.NTUnicodeString{})) || size > 1<<17 {
		return ""
	}
	buf := make([]uint64, size/8+1) // uint64 keeps the struct aligned
	if windows.NtQueryInformationProcess(h, windows.ProcessCommandLineInformation, unsafe.Pointer(&buf[0]), size, &size) != nil {
		return ""
	}
	s := (*windows.NTUnicodeString)(unsafe.Pointer(&buf[0])).String()
	runtime.KeepAlive(buf)
	return s
}

// windowAppID reads the Store app ID attached to a window.
func windowAppID(hwnd uintptr) string {
	iid := windows.GUID{Data1: 0x886D8EEB, Data2: 0x8CF2, Data3: 0x4446, Data4: [8]byte{0x8D, 0x02, 0xCD, 0xBA, 0x1D, 0xBD, 0xCF, 0x99}}
	type propStore struct{ vtbl *[8]uintptr }
	var ps *propStore
	if hr, _, _ := pPropStore.Call(hwnd, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&ps))); hr != 0 || ps == nil {
		return ""
	}
	defer syscall.SyscallN(ps.vtbl[2], uintptr(unsafe.Pointer(ps))) // Release
	key := struct {
		id  windows.GUID
		pid uint32
	}{windows.GUID{Data1: 0x9F4C2855, Data2: 0x9F79, Data3: 0x4B39, Data4: [8]byte{0xA8, 0xD0, 0xE1, 0xD4, 0x2D, 0xE1, 0xD5, 0xF3}}, 5}
	var value struct {
		vt  uint16
		_   [3]uint16
		str *uint16
		_   uintptr
	}
	syscall.SyscallN(ps.vtbl[5], uintptr(unsafe.Pointer(ps)), uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&value))) // GetValue
	defer pPropClear.Call(uintptr(unsafe.Pointer(&value)))
	if value.vt != 31 || value.str == nil { // VT_LPWSTR
		return ""
	}
	return windows.UTF16PtrToString(value.str)
}
