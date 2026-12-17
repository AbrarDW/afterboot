// Package tray shows the notification-area icon and its menu.
package tray

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	pShutdownParams = kernel32.NewProc("SetProcessShutdownParameters")
	pGetModule      = kernel32.NewProc("GetModuleHandleW")
	pGetMetrics     = user32.NewProc("GetSystemMetrics")
	pLoadImage      = user32.NewProc("LoadImageW")

	pRegisterClass   = user32.NewProc("RegisterClassExW")
	pRegisterMessage = user32.NewProc("RegisterWindowMessageW")
	pCreateWindow    = user32.NewProc("CreateWindowExW")
	pDestroyWindow   = user32.NewProc("DestroyWindow")
	pDefWindowProc   = user32.NewProc("DefWindowProcW")
	pGetMessage      = user32.NewProc("GetMessageW")
	pDispatch        = user32.NewProc("DispatchMessageW")
	pPostMessage     = user32.NewProc("PostMessageW")
	pPostQuit        = user32.NewProc("PostQuitMessage")
	pLoadIcon        = user32.NewProc("LoadIconW")
	pCreateMenu      = user32.NewProc("CreatePopupMenu")
	pAppendMenu      = user32.NewProc("AppendMenuW")
	pTrackMenu       = user32.NewProc("TrackPopupMenu")
	pDestroyMenu     = user32.NewProc("DestroyMenu")
	pGetCursorPos    = user32.NewProc("GetCursorPos")
	pSetForeground   = user32.NewProc("SetForegroundWindow")
	pNotifyIcon      = shell32.NewProc("Shell_NotifyIconW")
)

const (
	ClassName = "AfterbootTray"

	wmDestroy      = 0x02
	wmClose        = 0x10
	wmQueryEnd     = 0x11
	wmEnd          = 0x16
	endCloseApp    = 0x1 // an installer wants this app closed; nobody is signing out
	wmCommand      = 0x111
	wmLButtonUp    = 0x202
	wmRButtonUp    = 0x205
	balloonClicked = 0x405
	wmTray         = 0x8001 // WM_APP + 1

	nimAdd, nimModify, nimDelete = 0, 1, 2
	nifMessage, nifIcon, nifTip  = 1, 2, 4
	nifInfo                      = 0x10
	firstCommand                 = 100
)

type Item struct {
	Label   string // empty for a separator line
	Run     func()
	Checked func() bool // optional tick mark
}

type notifyData struct {
	size             uint32
	hwnd             uintptr
	id, flags, msg   uint32
	icon             uintptr
	tip              [128]uint16
	state, stateMask uint32
	info             [256]uint16
	version          uint32
	infoTitle        [64]uint16
	infoFlags        uint32
	guid             windows.GUID
	balloonIcon      uintptr
}

type Tray struct {
	Tip            string
	Items          []Item
	OnBalloonClick func()
	// OnShutdown runs when Windows is about to restart, shut down or sign out,
	// while other apps are still open. It must return quickly.
	OnShutdown func()
	// OnShutdownCancelled runs if that didn't happen after all.
	OnShutdownCancelled func()

	hwnd           uintptr
	taskbarCreated uintptr
}

// Run shows the icon and blocks until Quit. Menu actions run on this thread,
// so slow ones should start a goroutine.
func (t *Tray) Run(ready func()) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	name, _ := windows.UTF16PtrFromString(ClassName)
	created, _ := windows.UTF16PtrFromString("TaskbarCreated")
	t.taskbarCreated, _, _ = pRegisterMessage.Call(uintptr(unsafe.Pointer(created)))

	type wndClass struct {
		size, style            uint32
		proc                   uintptr
		clsExtra, wndExtra     int32
		inst, icon, cursor, bg uintptr
		menu, name             *uint16
		iconSmall              uintptr
	}
	wc := wndClass{proc: syscall.NewCallback(t.handle), name: name}
	wc.size = uint32(unsafe.Sizeof(wc))
	if r, _, err := pRegisterClass.Call(uintptr(unsafe.Pointer(&wc))); r == 0 {
		return fmt.Errorf("register window: %w", err)
	}
	// Hidden, but a real top-level window: message-only windows miss shutdown messages.
	h, _, err := pCreateWindow.Call(0, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(name)), 0, 0, 0, 0, 0, 0, 0, 0, 0)
	if h == 0 {
		return fmt.Errorf("create window: %w", err)
	}
	t.hwnd = h
	// Be told about a shutdown before ordinary apps are, so they're still open.
	pShutdownParams.Call(0x3FF, 0)
	// If the taskbar isn't ready yet, TaskbarCreated adds the icon later.
	t.addIcon()
	if ready != nil {
		ready()
	}
	var msg [64]byte
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0)
		switch int32(r) {
		case 0:
			return nil
		case -1:
			return errors.New("message loop failed")
		}
		pDispatch.Call(uintptr(unsafe.Pointer(&msg[0])))
	}
}

// Quit may be called from any goroutine.
func (t *Tray) Quit() { pPostMessage.Call(t.hwnd, wmClose, 0, 0) }

// Notify shows a notification. It may be called from any goroutine.
func (t *Tray) Notify(title, text string) {
	d := t.data(nifInfo)
	copyText(d.infoTitle[:], title)
	copyText(d.info[:], text)
	pNotifyIcon.Call(nimModify, uintptr(unsafe.Pointer(&d)))
}

// SetTip changes the hover text. Call it from a menu action.
func (t *Tray) SetTip(tip string) {
	t.Tip = tip
	d := t.data(nifTip)
	copyText(d.tip[:], tip)
	pNotifyIcon.Call(nimModify, uintptr(unsafe.Pointer(&d)))
}

func (t *Tray) data(flags uint32) notifyData {
	d := notifyData{hwnd: t.hwnd, id: 1, flags: flags, msg: wmTray}
	d.size = uint32(unsafe.Sizeof(d))
	return d
}

func (t *Tray) addIcon() {
	d := t.data(nifMessage | nifIcon | nifTip)
	d.icon = loadIcon()
	copyText(d.tip[:], t.Tip)
	pNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&d)))
}

func loadIcon() uintptr {
	const ownIcon, standardIcon = 3, 32512 // ownIcon is set in winres.json
	const imageIcon, smallWidth, smallHeight = 1, 49, 50
	module, _, _ := pGetModule.Call(0)
	w, _, _ := pGetMetrics.Call(smallWidth)
	h, _, _ := pGetMetrics.Call(smallHeight)
	if icon, _, _ := pLoadImage.Call(module, ownIcon, imageIcon, w, h, 0); icon != 0 {
		return icon
	}
	icon, _, _ := pLoadIcon.Call(0, standardIcon)
	return icon
}

func copyText(dst []uint16, s string) {
	src, err := windows.UTF16FromString(s)
	if err != nil {
		return
	}
	copy(dst[:len(dst)-1], src)
}

func (t *Tray) handle(hwnd, msg, wp, lp uintptr) uintptr {
	switch msg {
	case wmTray:
		switch lp & 0xFFFF {
		case wmLButtonUp, wmRButtonUp:
			t.showMenu()
		case balloonClicked:
			if t.OnBalloonClick != nil {
				t.OnBalloonClick()
			}
		}
		return 0
	case wmCommand:
		if i := int(wp&0xFFFF) - firstCommand; i >= 0 && i < len(t.Items) && t.Items[i].Run != nil {
			t.Items[i].Run()
		}
		return 0
	case wmQueryEnd:
		if lp&endCloseApp == 0 && t.OnShutdown != nil {
			t.OnShutdown()
		}
		return 1 // never block a shutdown
	case wmEnd:
		switch {
		case wp == 0 && lp&endCloseApp == 0 && t.OnShutdownCancelled != nil:
			t.OnShutdownCancelled()
		case wp != 0 && lp&endCloseApp != 0:
			pDestroyWindow.Call(hwnd)
		}
		return 0
	case wmClose:
		pDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		d := t.data(0)
		pNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&d)))
		pPostQuit.Call(0)
		return 0
	}
	if msg == t.taskbarCreated && msg != 0 {
		t.addIcon() // Explorer restarted
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, msg, wp, lp)
	return r
}

func (t *Tray) showMenu() {
	menu, _, _ := pCreateMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	for i, item := range t.Items {
		if item.Label == "" {
			pAppendMenu.Call(menu, 0x800, 0, 0) // separator
			continue
		}
		label, _ := windows.UTF16PtrFromString(item.Label)
		var flags uintptr
		if item.Checked != nil && item.Checked() {
			flags = 0x8 // MF_CHECKED
		}
		pAppendMenu.Call(menu, flags, uintptr(firstCommand+i), uintptr(unsafe.Pointer(label)))
	}
	var pt struct{ x, y int32 }
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForeground.Call(t.hwnd) // so the menu closes when you click elsewhere
	pTrackMenu.Call(menu, 0x2, uintptr(pt.x), uintptr(pt.y), 0, t.hwnd, 0)
	pPostMessage.Call(t.hwnd, 0, 0, 0)
}
