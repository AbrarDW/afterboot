package win

import (
	"errors"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"afterboot/internal/core"
)

var (
	pEnumMonitors      = user32.NewProc("EnumDisplayMonitors")
	pGetMonitorInfo    = user32.NewProc("GetMonitorInfoW")
	pEnumDevices       = user32.NewProc("EnumDisplayDevicesW")
	pMonitorFromWindow = user32.NewProc("MonitorFromWindow")
	pMonitorFromRect   = user32.NewProc("MonitorFromRect")
	pGetPlacement      = user32.NewProc("GetWindowPlacement")
	pSetPlacement      = user32.NewProc("SetWindowPlacement")
	pGetWindowRect     = user32.NewProc("GetWindowRect")
	pSetWindowPos      = user32.NewProc("SetWindowPos")
)

const (
	swMinimized         = 2
	swMaximized         = 3
	swShowNoActivate    = 4
	swShowMinNoActivate = 7

	wpfRestoreToMaximized = 0x2
	wpfAsync              = 0x4 // don't wait for an app that has hung

	swpNoZOrder   = 0x4
	swpNoActivate = 0x10
	swpAsync      = 0x4000

	wsThickFrame = 0x40000 // the window can be resized
)

// windowPlacement matches the Windows WINDOWPLACEMENT structure.
type windowPlacement struct {
	length, flags, show uint32
	minPos, maxPos      [2]int32
	normal              core.Rect
}

type monitor struct {
	core.Monitor
	handle uintptr
}

var (
	monitorOut  []uintptr // guarded by enumMu
	monitorProc = syscall.NewCallback(func(h, _, _, _ uintptr) uintptr {
		monitorOut = append(monitorOut, h)
		return 1
	})
)

func listMonitors() []monitor {
	enumMu.Lock()
	monitorOut = nil
	pEnumMonitors.Call(0, 0, monitorProc, 0)
	handles := monitorOut
	enumMu.Unlock()

	var out []monitor
	for _, h := range handles {
		info := struct {
			size         uint32
			bounds, work core.Rect
			flags        uint32
			device       [32]uint16
		}{}
		info.size = uint32(unsafe.Sizeof(info))
		if r, _, _ := pGetMonitorInfo.Call(h, uintptr(unsafe.Pointer(&info))); r == 0 {
			continue
		}
		m := monitor{handle: h}
		m.Work, m.Primary = info.work, info.flags&1 != 0
		// Names like DISPLAY5 can change between restarts; the hardware path doesn't.
		dev := struct {
			size  uint32
			name  [32]uint16
			text  [128]uint16
			state uint32
			id    [128]uint16
			key   [128]uint16
		}{}
		dev.size = uint32(unsafe.Sizeof(dev))
		const wantInterfaceName = 1
		if r, _, _ := pEnumDevices.Call(uintptr(unsafe.Pointer(&info.device[0])), 0, uintptr(unsafe.Pointer(&dev)), wantInterfaceName); r != 0 {
			m.ID = windows.UTF16ToString(dev.id[:])
		}
		out = append(out, m)
	}
	return out
}

func readPlacement(hwnd uintptr, monitors []monitor) *core.Placement {
	wp := windowPlacement{}
	wp.length = uint32(unsafe.Sizeof(wp))
	if r, _, _ := pGetPlacement.Call(hwnd, uintptr(unsafe.Pointer(&wp))); r == 0 {
		return nil
	}
	p := &core.Placement{State: core.StateNormal, Rect: wp.normal}
	const nearest = 2
	var at uintptr
	switch wp.show {
	case swMinimized:
		p.State = core.StateMinimized
		p.RestoreMaximized = wp.flags&wpfRestoreToMaximized != 0
		at, _, _ = pMonitorFromRect.Call(uintptr(unsafe.Pointer(&wp.normal)), nearest)
	case swMaximized:
		p.State = core.StateMaximized
		at, _, _ = pMonitorFromWindow.Call(hwnd, nearest)
	default:
		// For a snapped window wp.normal is where it was before snapping.
		if r, _, _ := pGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&p.Rect))); r == 0 {
			return nil
		}
		at, _, _ = pMonitorFromWindow.Call(hwnd, nearest)
	}
	for _, m := range monitors {
		if m.handle == at {
			p.MonitorID, p.MonitorWork = m.ID, m.Work
		}
	}
	return p
}

// Place puts a window back where it was. It does nothing if the window is already there.
func Place(hwnd uintptr, saved core.Placement) error {
	monitors := listMonitors()
	current := readPlacement(hwnd, monitors)
	if current == nil {
		return errors.New("the window has gone")
	}
	plain := make([]core.Monitor, len(monitors))
	for i, m := range monitors {
		plain[i] = m.Monitor
	}
	want := core.Fit(saved, plain)

	style, _, _ := pGetWindowLong.Call(hwnd, ^uintptr(15)) // GWL_STYLE = -16
	if style&wsThickFrame == 0 {
		// Fixed-size windows get their position back but choose their own size.
		c := current.Rect
		want.Rect.Right = want.Rect.Left + c.Right - c.Left
		want.Rect.Bottom = want.Rect.Top + c.Bottom - c.Top
	}
	if *current == want {
		return nil
	}

	switch want.State {
	case core.StateMinimized:
		var flags uint32
		if want.RestoreMaximized {
			flags = wpfRestoreToMaximized
		}
		return setPlacement(hwnd, want.Rect, swShowMinNoActivate, flags)
	case core.StateMaximized:
		if current.State == core.StateMaximized {
			// A maximized window won't change screens until it is un-maximized.
			if err := setPlacement(hwnd, want.Rect, swShowNoActivate, 0); err != nil {
				return err
			}
		}
		return setPlacement(hwnd, want.Rect, swMaximized, 0)
	}
	if current.State != core.StateNormal {
		if err := setPlacement(hwnd, want.Rect, swShowNoActivate, 0); err != nil {
			return err
		}
	}
	r := want.Rect
	ok, _, err := pSetWindowPos.Call(hwnd, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top),
		swpNoZOrder|swpNoActivate|swpAsync)
	if ok == 0 {
		return err
	}
	return nil
}

func setPlacement(hwnd uintptr, normal core.Rect, show, flags uint32) error {
	wp := windowPlacement{show: show, flags: flags | wpfAsync, minPos: [2]int32{-1, -1}, maxPos: [2]int32{-1, -1}, normal: normal}
	wp.length = uint32(unsafe.Sizeof(wp))
	if r, _, err := pSetPlacement.Call(hwnd, uintptr(unsafe.Pointer(&wp))); r == 0 {
		return err
	}
	return nil
}
