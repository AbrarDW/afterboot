package win

import (
	"encoding/hex"
	"unsafe"

	"golang.org/x/sys/windows"
)

var pBCryptHash = windows.NewLazySystemDLL("bcrypt.dll").NewProc("BCryptHash")

// titleID turns a window title into a short fingerprint that can be compared but
// not read. It uses Windows' SHA-256 because linking Go's adds 32 MB of memory.
func titleID(title string) string {
	const sha256 = 0x41 // BCRYPT_SHA256_ALG_HANDLE
	in := append([]byte(title), 0)
	var sum [32]byte
	if status, _, _ := pBCryptHash.Call(sha256, 0, 0, uintptr(unsafe.Pointer(&in[0])), uintptr(len(title)),
		uintptr(unsafe.Pointer(&sum[0])), uintptr(len(sum))); status != 0 {
		return "" // matching then relies on the app and window type
	}
	return hex.EncodeToString(sum[:8])
}
