package win

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"afterboot/internal/core"
)

// Launch carries out one step of a restore plan.
func Launch(s core.Step) error {
	switch s.Window.Kind {
	case core.KindExplorer:
		return openFolder(s.Window.Folders[0].Path)
	case core.KindPackaged:
		return openStoreApp(s.Window.AppID)
	}
	return openProgram(s.Window.Exe, s.Args)
}

// LaunchAsAdmin opens an app that was running as administrator. Windows asks the
// user to approve it, so only call this when they clicked to open it.
func LaunchAsAdmin(s core.Step) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED) == nil {
		defer windows.CoUninitialize()
	}
	target, args, dir := s.Window.Exe, s.Args, filepath.Dir(s.Window.Exe)
	if s.Window.Kind == core.KindPackaged {
		target, args, dir = `shell:AppsFolder\`+s.Window.AppID, "", ""
	}
	var ptrs [4]*uint16
	for i, text := range []string{"runas", target, args, dir} {
		if text == "" {
			continue
		}
		p, err := windows.UTF16PtrFromString(text)
		if err != nil {
			return err
		}
		ptrs[i] = p
	}
	return windows.ShellExecute(0, ptrs[0], ptrs[1], ptrs[2], ptrs[3], windows.SW_SHOWNORMAL)
}

func openProgram(exe, args string) error {
	if _, err := os.Stat(exe); errors.Is(err, os.ErrNotExist) {
		return errors.New("the program is no longer at " + exe)
	}
	if core.IsShell(exe) {
		// Windows may open a bare shell inside Windows Terminal. Only classic
		// console windows are recorded as shells, so ask for one explicitly.
		system, err := windows.GetSystemDirectory()
		if err != nil {
			return err
		}
		args = strings.TrimSpace(`"` + exe + `" ` + args)
		exe = filepath.Join(system, "conhost.exe")
	}
	return createProcess(exe, args)
}

func openFolder(path string) error {
	if filepath.IsAbs(path) && folderGone(path) {
		return errors.New("the folder is no longer at " + path)
	}
	win, err := windows.GetWindowsDirectory()
	if err != nil {
		return err
	}
	return createProcess(filepath.Join(win, "explorer.exe"), folderArgument(path))
}

func folderArgument(path string) string {
	switch {
	case strings.HasPrefix(path, "::"): // This PC, Recycle Bin and so on
		return "shell:" + path
	case strings.HasSuffix(path, `\`): // a drive such as C:\, where \" would be misread
		return path
	}
	return `"` + path + `"`
}

// folderGone gives up after a few seconds, since a network folder can take much
// longer to fail. Explorer then shows its own message if there is a problem.
func folderGone(path string) bool {
	gone := make(chan bool, 1)
	go func() {
		_, err := os.Stat(path)
		gone <- errors.Is(err, os.ErrNotExist)
	}()
	select {
	case g := <-gone:
		return g
	case <-time.After(3 * time.Second):
		return false
	}
}

func openStoreApp(appID string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED) == nil {
		defer windows.CoUninitialize()
	}
	id, err := windows.UTF16PtrFromString(appID)
	if err != nil {
		return err
	}
	// ApplicationActivationManager and its interface
	clsid := windows.GUID{Data1: 0x45BA127D, Data2: 0x10A8, Data3: 0x46EA, Data4: [8]byte{0x8A, 0xB7, 0x56, 0xEA, 0x90, 0x78, 0x94, 0x3C}}
	iid := windows.GUID{Data1: 0x2E941141, Data2: 0x7F97, Data3: 0x4756, Data4: [8]byte{0xBA, 0x1D, 0x9D, 0xEC, 0xDE, 0x89, 0x4A, 0x3D}}
	type manager struct{ vtbl *[4]uintptr }
	var m *manager
	const localServer = 4
	if hr, _, _ := pCoCreate.Call(uintptr(unsafe.Pointer(&clsid)), 0, localServer, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&m))); int32(hr) < 0 || m == nil {
		return fmt.Errorf("Windows couldn't start Store apps (0x%08x)", uint32(hr))
	}
	defer syscall.SyscallN(m.vtbl[2], uintptr(unsafe.Pointer(m))) // Release
	const noErrorUI = 2
	var pid uint32
	hr, _, _ := syscall.SyscallN(m.vtbl[3], uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(id)), 0, noErrorUI, uintptr(unsafe.Pointer(&pid)))
	if int32(hr) < 0 {
		return fmt.Errorf("it may have been uninstalled (0x%08x)", uint32(hr))
	}
	return nil
}

// createProcess passes the arguments on exactly as written. os/exec would also
// replace a console program's input and output, which makes cmd.exe exit at once.
func createProcess(exe, args string) error {
	app, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	line := `"` + exe + `"`
	if args != "" {
		line += " " + args
	}
	cmd, err := windows.UTF16PtrFromString(line)
	if err != nil {
		return err
	}
	dir, err := windows.UTF16PtrFromString(filepath.Dir(exe))
	if err != nil {
		return err
	}
	si := windows.StartupInfo{}
	si.Cb = uint32(unsafe.Sizeof(si))
	var pi windows.ProcessInformation
	err = windows.CreateProcess(app, cmd, nil, nil, false, windows.CREATE_NEW_CONSOLE, nil, dir, &si, &pi)
	switch {
	case errors.Is(err, windows.ERROR_ELEVATION_REQUIRED):
		return errors.New("needs administrator rights; open it yourself")
	case err != nil:
		return err
	}
	windows.CloseHandle(pi.Thread)
	windows.CloseHandle(pi.Process)
	return nil
}
