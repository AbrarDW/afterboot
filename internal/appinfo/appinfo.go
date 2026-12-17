// Package appinfo finds an app's icon and full name. Only the settings window
// uses it, so the tray app stays small.
package appinfo

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/png"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	ole "github.com/go-ole/go-ole"
	"golang.org/x/sys/windows"
)

var (
	shell32     = windows.NewLazySystemDLL("shell32.dll")
	gdi32       = windows.NewLazySystemDLL("gdi32.dll")
	user32      = windows.NewLazySystemDLL("user32.dll")
	pCreateItem = shell32.NewProc("SHCreateItemFromParsingName")
	pGetDIBits  = gdi32.NewProc("GetDIBits")
	pDeleteObj  = gdi32.NewProc("DeleteObject")
	pGetDC      = user32.NewProc("GetDC")
	pReleaseDC  = user32.NewProc("ReleaseDC")

	iidImageFactory = ole.NewGUID("{BCC18B79-BA16-442F-80C4-8A59C30C463B}")
)

// StoreApp is the shell path of a Store app, for Icon.
func StoreApp(appID string) string { return `shell:AppsFolder\` + appID }

// Icon returns the icon of a program or Store app as a data URL.
func Icon(path string) (string, error) {
	const size = 64 // shown at up to 42, so it stays sharp on high-DPI screens
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err == nil {
		defer ole.CoUninitialize()
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return "", err
	}
	var factory *ole.IUnknown
	hr, _, _ := pCreateItem.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(iidImageFactory)), uintptr(unsafe.Pointer(&factory)))
	if hr != 0 || factory == nil {
		return "", ole.NewError(hr)
	}
	defer factory.Release()
	// IShellItemImageFactory has one method after the three of IUnknown.
	getImage := (*[4]uintptr)(unsafe.Pointer(factory.RawVTable))[3]
	const iconOnly = 4
	var bitmap uintptr
	hr, _, _ = syscall.SyscallN(getImage, uintptr(unsafe.Pointer(factory)), uintptr(size|size<<32), iconOnly, uintptr(unsafe.Pointer(&bitmap)))
	if hr != 0 || bitmap == 0 {
		return "", ole.NewError(hr)
	}
	defer pDeleteObj.Call(bitmap)
	img, err := readBitmap(bitmap, size)
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(out.Bytes()), nil
}

func readBitmap(bitmap uintptr, size int) (image.Image, error) {
	header := struct {
		Size                     uint32
		Width, Height            int32
		Planes, BitCount         uint16
		Compression, SizeImage   uint32
		XPerMeter, YPerMeter     int32
		ColorsUsed, ColorsNeeded uint32
		_                        [4]uint32 // room for a colour table
	}{Size: 40, Width: int32(size), Height: int32(-size), Planes: 1, BitCount: 32} // negative means top row first
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	dc, _, _ := pGetDC.Call(0)
	defer pReleaseDC.Call(0, dc)
	lines, _, _ := pGetDIBits.Call(dc, bitmap, 0, uintptr(size), uintptr(unsafe.Pointer(&img.Pix[0])), uintptr(unsafe.Pointer(&header)), 0)
	if int(lines) != size {
		return nil, errors.New("couldn't read the icon")
	}
	solid := true
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+2] = img.Pix[i+2], img.Pix[i] // Windows stores blue first
		solid = solid && img.Pix[i+3] == 0
	}
	if solid { // an old icon without transparency information
		for i := 3; i < len(img.Pix); i += 4 {
			img.Pix[i] = 255
		}
	}
	return img, nil
}

// Name returns the name a program gives itself, such as "Google Chrome", or ""
// if it has none.
func Name(exe string) string {
	var unused windows.Handle
	size, err := windows.GetFileVersionInfoSize(exe, &unused)
	if err != nil || size == 0 {
		return ""
	}
	info := make([]byte, size)
	if windows.GetFileVersionInfo(exe, 0, size, unsafe.Pointer(&info[0])) != nil {
		return ""
	}
	var langs *[2]uint16
	var n uint32
	if windows.VerQueryValue(unsafe.Pointer(&info[0]), `\VarFileInfo\Translation`, unsafe.Pointer(&langs), &n) != nil || n < 4 {
		return ""
	}
	var text *uint16
	key := fmt.Sprintf(`\StringFileInfo\%04x%04x\FileDescription`, langs[0], langs[1])
	if windows.VerQueryValue(unsafe.Pointer(&info[0]), key, unsafe.Pointer(&text), &n) != nil || n == 0 {
		return ""
	}
	name := strings.TrimSpace(windows.UTF16PtrToString(text))
	runtime.KeepAlive(info)
	return name
}
