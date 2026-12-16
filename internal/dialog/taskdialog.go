package dialog

import (
	"encoding/binary"
	"fmt"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var pTaskDialog = windows.NewLazySystemDLL("comctl32.dll").NewProc("TaskDialogIndirect")

type button struct {
	id    uint32
	label string
}

type options struct {
	heading, text string
	flags, common uint32
	buttons       []button
	initial       uint32 // the button Enter presses
	onEvent       uintptr
}

// show opens a Windows task dialog and waits for it. The caller must hold mu.
func show(o options) (pressed uint32, err error) {
	if err := pTaskDialog.Find(); err != nil {
		return 0, err // the .exe was built without its manifest
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	var keep []*uint16
	str := func(s string) uint64 {
		p, err := windows.UTF16PtrFromString(s)
		if err != nil {
			return 0
		}
		keep = append(keep, p)
		return uint64(uintptr(unsafe.Pointer(p)))
	}
	// These structures have no padding, which a Go struct can't express.
	le := binary.LittleEndian
	buttons := make([]byte, 12*len(o.buttons)+1) // TASKDIALOG_BUTTON
	for i, b := range o.buttons {
		le.PutUint32(buttons[12*i:], b.id)
		le.PutUint64(buttons[12*i+4:], str(b.label))
	}
	cfg := make([]byte, 160) // TASKDIALOGCONFIG
	le.PutUint32(cfg[0:], uint32(len(cfg)))
	le.PutUint32(cfg[20:], o.flags)
	le.PutUint32(cfg[24:], o.common)
	le.PutUint64(cfg[28:], str("Afterboot"))
	le.PutUint64(cfg[44:], str(o.heading))
	le.PutUint64(cfg[52:], str(o.text))
	if len(o.buttons) > 0 {
		le.PutUint32(cfg[60:], uint32(len(o.buttons)))
		le.PutUint64(cfg[64:], uint64(uintptr(unsafe.Pointer(&buttons[0]))))
	}
	le.PutUint32(cfg[72:], o.initial)
	le.PutUint64(cfg[140:], uint64(o.onEvent))

	var result int32
	hr, _, _ := pTaskDialog.Call(uintptr(unsafe.Pointer(&cfg[0])), uintptr(unsafe.Pointer(&result)), 0, 0)
	runtime.KeepAlive(keep)
	runtime.KeepAlive(buttons)
	if int32(hr) < 0 {
		return 0, fmt.Errorf("couldn't show a window: 0x%08x", uint32(hr))
	}
	return uint32(result), nil
}
