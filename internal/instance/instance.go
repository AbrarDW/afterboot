// Package instance connects the tray app and its settings window, which are
// separate programs.
package instance

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// File names of the two programs, which live in the same folder.
const (
	TrayExe = "afterboot.exe"
	UIExe   = "afterboot-ui.exe"
)

// Sibling returns the full path of another program in this one's folder.
func Sibling(name string) (string, error) {
	self, err := os.Executable()
	return filepath.Join(filepath.Dir(self), name), err
}

// Name identifies one running Afterboot. Each test data folder gets its own.
func Name(dataFlag string) string {
	name := `Local\AfterbootTray`
	if dataFlag != "" {
		name += "-" + strings.ToLower(strings.NewReplacer(`\`, "-", "/", "-", ":", "-").Replace(dataFlag))
	}
	return name
}

func eventName(name string) (*uint16, error) { return windows.UTF16PtrFromString(name + "-settings") }

// WatchSettings calls changed whenever the settings window saves something.
// Nothing runs while it waits.
func WatchSettings(name string, changed func()) error {
	n, err := eventName(name)
	if err != nil {
		return err
	}
	event, err := windows.CreateEvent(nil, 0, 0, n)
	if event == 0 {
		return err
	}
	go func() {
		for {
			if r, err := windows.WaitForSingleObject(event, windows.INFINITE); err != nil || r != windows.WAIT_OBJECT_0 {
				return
			}
			changed()
		}
	}()
	return nil
}

// SettingsChanged tells the tray app, if it is running, to read the settings again.
func SettingsChanged(name string) {
	n, err := eventName(name)
	if err != nil {
		return
	}
	event, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, n)
	if err != nil {
		return // not running; it reads the file when it starts
	}
	defer windows.CloseHandle(event)
	windows.SetEvent(event)
}
