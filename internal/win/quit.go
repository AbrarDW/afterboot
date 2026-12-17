package win

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var pPostMessage = user32.NewProc("PostMessageW")

// CloseSiblings closes the named programs if they are running from this program's
// own folder. Copies elsewhere are left alone.
func CloseSiblings(names ...string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	wanted := map[string]bool{}
	for _, n := range names {
		wanted[strings.ToLower(filepath.Join(filepath.Dir(self), n))] = true
	}
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(snapshot)
	var failed error
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		pid := entry.ProcessID
		if pid == windows.GetCurrentProcessId() || !wanted[strings.ToLower(readProcess(pid).exe)] {
			continue
		}
		failed = errors.Join(failed, closeProcess(pid))
	}
	return failed
}

func closeProcess(pid uint32) error {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_TERMINATE, false, pid)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	for _, hwnd := range topLevel() {
		var owner uint32
		windows.GetWindowThreadProcessId(windows.HWND(hwnd), &owner)
		if owner != pid {
			continue
		}
		visible, _, _ := pIsVisible.Call(hwnd)
		if visible != 0 || readText(pGetClass, hwnd) == "AfterbootTray" {
			const wmClose = 0x10
			pPostMessage.Call(hwnd, wmClose, 0, 0)
		}
	}
	const wait = 5 * time.Second
	if r, _ := windows.WaitForSingleObject(h, uint32(wait.Milliseconds())); r == windows.WAIT_OBJECT_0 {
		return nil
	}
	return windows.TerminateProcess(h, 1)
}
