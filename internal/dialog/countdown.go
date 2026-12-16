// Package dialog shows Afterboot's small native dialogs.
package dialog

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	comctl32    = windows.NewLazySystemDLL("comctl32.dll")
	user32      = windows.NewLazySystemDLL("user32.dll")
	pTaskDialog = comctl32.NewProc("TaskDialogIndirect")
	pSend       = user32.NewProc("SendMessageW")
	pSetPos     = user32.NewProc("SetWindowPos")
)

const (
	restoreButton = 100

	tdfAllowCancel   = 0x8
	tdfProgressBar   = 0x200
	tdfCallbackTimer = 0x800
	tdcbfCancel      = 0x8

	tdnTimer       = 4
	tdnConstructed = 7

	tdmClickButton = 0x400 + 102
	tdmSetProgress = 0x400 + 106
	tdmUpdateText  = 0x400 + 114
	tdeHeading     = 3
)

// Only one countdown can be open at a time.
var (
	mu      sync.Mutex
	apps    int
	total   int // milliseconds
	shown   int // seconds currently displayed
	onEvent = syscall.NewCallback(handle)
)

func heading(apps, seconds int) string {
	noun, unit := "apps", "seconds"
	if apps == 1 {
		noun = "app"
	}
	if seconds == 1 {
		unit = "second"
	}
	return fmt.Sprintf("Reopening %d %s in %d %s", apps, noun, seconds, unit)
}

func handle(hwnd, event, wp, lp, data uintptr) uintptr {
	switch event {
	case tdnConstructed:
		const topmost, noSizeNoMove = ^uintptr(0), 0x1 | 0x2
		pSetPos.Call(hwnd, topmost, 0, 0, 0, 0, noSizeNoMove)
	case tdnTimer:
		elapsed := int(uint32(wp))
		if elapsed >= total {
			pSend.Call(hwnd, tdmClickButton, restoreButton, 0)
			return 0
		}
		pSend.Call(hwnd, tdmSetProgress, uintptr(elapsed*100/total), 0)
		if left := (total - elapsed + 999) / 1000; left != shown {
			shown = left
			text, _ := windows.UTF16PtrFromString(heading(apps, left))
			pSend.Call(hwnd, tdmUpdateText, tdeHeading, uintptr(unsafe.Pointer(text)))
		}
	}
	return 0
}

// Countdown asks whether to go ahead, and goes ahead by itself after some seconds.
func Countdown(appCount, seconds int) (restore bool, err error) {
	mu.Lock()
	defer mu.Unlock()
	if err := pTaskDialog.Find(); err != nil {
		return false, err // the .exe was built without its manifest
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	apps, total, shown = appCount, seconds*1000, seconds

	var keep []*uint16
	str := func(s string) uint64 {
		p, _ := windows.UTF16PtrFromString(s)
		keep = append(keep, p)
		return uint64(uintptr(unsafe.Pointer(p)))
	}
	le := binary.LittleEndian
	button := make([]byte, 12) // TASKDIALOG_BUTTON, packed
	le.PutUint32(button[0:], restoreButton)
	le.PutUint64(button[4:], str("Restore now"))

	// TASKDIALOGCONFIG has no padding, which a Go struct can't express.
	cfg := make([]byte, 160)
	le.PutUint32(cfg[0:], uint32(len(cfg)))
	le.PutUint32(cfg[20:], tdfAllowCancel|tdfProgressBar|tdfCallbackTimer)
	le.PutUint32(cfg[24:], tdcbfCancel)
	le.PutUint64(cfg[28:], str("Afterboot"))
	le.PutUint64(cfg[44:], str(heading(appCount, seconds)))
	le.PutUint64(cfg[52:], str("These apps were open when you last signed out."))
	le.PutUint32(cfg[60:], 1)
	le.PutUint64(cfg[64:], uint64(uintptr(unsafe.Pointer(&button[0]))))
	le.PutUint32(cfg[72:], restoreButton)
	le.PutUint64(cfg[140:], uint64(onEvent))

	var pressed int32
	hr, _, _ := pTaskDialog.Call(uintptr(unsafe.Pointer(&cfg[0])), uintptr(unsafe.Pointer(&pressed)), 0, 0)
	runtime.KeepAlive(keep)
	runtime.KeepAlive(button)
	if int32(hr) < 0 {
		return false, fmt.Errorf("countdown window failed: 0x%08x", uint32(hr))
	}
	return pressed == restoreButton, nil
}
