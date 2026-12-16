package win

import (
	"errors"
	"runtime"
	"strings"
	"sync"
	"time"

	ole "github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"

	"afterboot/internal/core"
)

// Explorer may hang, or already be closing during a shutdown, so it gets a time
// limit and we fall back to the last answer it gave.
const explorerTimeout = 1500 * time.Millisecond

var (
	foldersMu   sync.Mutex
	lastFolders map[uintptr][]core.Folder
)

// explorerFolders returns the folders open in each File Explorer window.
func explorerFolders() map[uintptr][]core.Folder {
	type answer struct {
		folders map[uintptr][]core.Folder
		err     error
	}
	ch := make(chan answer, 1)
	go func() {
		// A separate thread also avoids COM refusing calls made while Windows
		// is waiting for our window to answer a shutdown message.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err == nil {
			defer ole.CoUninitialize()
		}
		f, err := readExplorer()
		ch <- answer{f, err}
	}()

	foldersMu.Lock()
	defer foldersMu.Unlock()
	select {
	case a := <-ch:
		if a.err == nil {
			lastFolders = a.folders
		}
	case <-time.After(explorerTimeout):
	}
	return lastFolders
}

func readExplorer() (map[uintptr][]core.Folder, error) {
	unknown, err := oleutil.CreateObject("Shell.Application")
	if err != nil {
		return nil, err
	}
	defer unknown.Release()
	shell, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return nil, err
	}
	defer shell.Release()
	v, err := oleutil.CallMethod(shell, "Windows")
	if err != nil {
		return nil, err
	}
	list := v.ToIDispatch()
	if list == nil {
		return nil, errors.New("no window list")
	}
	defer list.Release()
	count, err := oleutil.GetProperty(list, "Count")
	if err != nil {
		return nil, err
	}
	out := map[uintptr][]core.Folder{}
	for i := range int32(count.Val) {
		v, err := oleutil.CallMethod(list, "Item", i)
		if err != nil {
			continue
		}
		tab := v.ToIDispatch()
		if tab == nil { // closed meanwhile
			continue
		}
		hwnd, err := oleutil.GetProperty(tab, "HWND")
		path := folderPath(tab)
		if err == nil && path != "" {
			f := core.Folder{Path: path, Name: path}
			if name, err := oleutil.GetProperty(tab, "LocationName"); err == nil && name.ToString() != "" {
				f.Name = name.ToString()
			}
			out[uintptr(hwnd.Val)] = append(out[uintptr(hwnd.Val)], f)
		}
		tab.Release()
	}
	return out, nil
}

func folderPath(tab *ole.IDispatch) string {
	at := tab
	for _, name := range []string{"Document", "Folder", "Self"} {
		v, err := oleutil.GetProperty(at, name)
		if err != nil {
			return ""
		}
		next := v.ToIDispatch()
		if next == nil {
			return ""
		}
		defer next.Release()
		at = next
	}
	v, err := oleutil.GetProperty(at, "Path")
	if err != nil {
		return ""
	}
	return v.ToString()
}

// visibleFirst puts the tab that is showing first. The window's title starts with its name.
func visibleFirst(folders []core.Folder, title string) []core.Folder {
	best := 0
	for i, f := range folders {
		if strings.HasPrefix(title, f.Name) && (!strings.HasPrefix(title, folders[best].Name) || len(f.Name) > len(folders[best].Name)) {
			best = i
		}
	}
	if best == 0 {
		return folders
	}
	out := []core.Folder{folders[best]}
	out = append(out, folders[:best]...)
	return append(out, folders[best+1:]...)
}
