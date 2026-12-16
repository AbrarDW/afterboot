// Package dialog shows Afterboot's small native dialogs.
package dialog

import (
	"fmt"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32  = windows.NewLazySystemDLL("user32.dll")
	pSend   = user32.NewProc("SendMessageW")
	pSetPos = user32.NewProc("SetWindowPos")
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

// mu allows one dialog at a time and guards the state its callback uses.
var mu sync.Mutex

var (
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
	apps, total, shown = appCount, seconds*1000, seconds

	pressed, err := show(options{
		heading: heading(appCount, seconds),
		text:    "These apps were open when you last signed out.",
		flags:   tdfAllowCancel | tdfProgressBar | tdfCallbackTimer,
		common:  tdcbfCancel,
		buttons: []button{{restoreButton, "Restore now"}},
		initial: restoreButton,
		onEvent: onEvent,
	})
	return pressed == restoreButton, err
}
