package win

import (
	"unsafe"

	"golang.org/x/sys/windows"

	"afterboot/internal/core"
)

var (
	wtsapi32    = windows.NewLazySystemDLL("wtsapi32.dll")
	pWTSQuery   = wtsapi32.NewProc("WTSQuerySessionInformationW")
	pWTSFreeMem = wtsapi32.NewProc("WTSFreeMemory")
)

// wtsInfo matches the Windows WTSINFOW structure.
type wtsInfo struct {
	state                                                          int32
	sessionID                                                      uint32
	counters                                                       [6]uint32
	station                                                        [32]uint16
	domain                                                         [17]uint16
	user                                                           [21]uint16
	connectTime, disconnectTime, lastInput, logonTime, currentTime int64
}

// CurrentSession identifies this sign-in, or returns 0 if Windows won't say.
// Uptime would be wrong here: with Fast Startup it survives a shutdown.
func CurrentSession() core.Session {
	const currentSession, infoClassSessionInfo = ^uintptr(0) & 0xFFFFFFFF, 24
	var info *wtsInfo
	var size uint32
	r, _, _ := pWTSQuery.Call(0, currentSession, infoClassSessionInfo, uintptr(unsafe.Pointer(&info)), uintptr(unsafe.Pointer(&size)))
	if r == 0 || info == nil {
		return 0
	}
	defer pWTSFreeMem.Call(uintptr(unsafe.Pointer(info)))
	if uintptr(size) < unsafe.Sizeof(*info) || info.logonTime <= 0 {
		return 0
	}
	ft := windows.Filetime{LowDateTime: uint32(info.logonTime), HighDateTime: uint32(info.logonTime >> 32)}
	return core.Session(ft.Nanoseconds())
}
