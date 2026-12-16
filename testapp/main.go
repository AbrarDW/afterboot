// Testapp pretends to be an awkward program, for testing restores by hand.
package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32      = windows.NewLazySystemDLL("user32.dll")
	registerCls = user32.NewProc("RegisterClassExW")
	create      = user32.NewProc("CreateWindowExW")
	destroy     = user32.NewProc("DestroyWindow")
	defProc     = user32.NewProc("DefWindowProcW")
	getMessage  = user32.NewProc("GetMessageW")
	dispatch    = user32.NewProc("DispatchMessageW")
	setPos      = user32.NewProc("SetWindowPos")
	setTimer    = user32.NewProc("SetTimer")
	killTimer   = user32.NewProc("KillTimer")
)

func window(class, title string, w, h int32) uintptr {
	c, _ := windows.UTF16PtrFromString(class)
	t, _ := windows.UTF16PtrFromString(title)
	const overlappedVisible, useDefault = 0x10CF0000, 0x80000000
	hwnd, _, _ := create.Call(0, uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)), overlappedVisible,
		useDefault, useDefault, uintptr(w), uintptr(h), 0, 0, 0, 0)
	return hwnd
}

func register(class string, proc uintptr) {
	c, _ := windows.UTF16PtrFromString(class)
	wc := struct {
		size, style            uint32
		proc                   uintptr
		extra                  [2]int32
		inst, icon, cursor, bg uintptr
		menu, name             *uint16
		small                  uintptr
	}{proc: proc, bg: 6, name: c}
	wc.size = uint32(unsafe.Sizeof(wc))
	registerCls.Call(uintptr(unsafe.Pointer(&wc)))
}

func main() {
	title := flag.String("title", "Testapp", "window title")
	count := flag.Int("windows", 1, "how many windows to open")
	delay := flag.Duration("delay", 0, "wait before showing anything")
	splash := flag.Duration("splash", 0, "show a splash screen first")
	drift := flag.Bool("drift", false, "move to the corner shortly after opening")
	random := flag.Bool("randomclass", false, "use a new window type on every run")
	flag.Parse()
	runtime.LockOSThread()

	proc := syscall.NewCallback(func(h, msg, wp, lp uintptr) uintptr {
		switch msg {
		case 0x10: // WM_CLOSE
			os.Exit(0)
		case 0x113: // WM_TIMER
			killTimer.Call(h, 1)
			setPos.Call(h, 0, 0, 0, 300, 200, 0x14)
			return 0
		}
		r, _, _ := defProc.Call(h, msg, wp, lp)
		return r
	})
	class := "TestappMain"
	if *random {
		class += fmt.Sprint(os.Getpid())
	}
	register(class, proc)
	register("TestappSplash", proc)

	time.Sleep(*delay)
	if *splash > 0 {
		h := window("TestappSplash", "Loading", 400, 200)
		time.Sleep(*splash)
		destroy.Call(h)
	}
	for i := range *count {
		name := *title
		if *count > 1 {
			name = fmt.Sprintf("%s %d", *title, i+1)
		}
		h := window(class, name, 500, 350)
		if *drift {
			setTimer.Call(h, 1, 800, 0)
		}
	}
	var msg [64]byte
	for {
		if r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg[0])), 0, 0, 0); int32(r) <= 0 {
			return
		}
		dispatch.Call(uintptr(unsafe.Pointer(&msg[0])))
	}
}
