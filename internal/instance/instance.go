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

// What the settings window can tell the tray app.
const (
	SettingsChanged = "settings"
	SaveNow         = "save"
	RestoreNow      = "restore"
)

// Watch calls run each time the settings window sends message. Nothing runs
// while it waits.
func Watch(name, message string, run func()) error {
	n, err := windows.UTF16PtrFromString(name + "-" + message)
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
			run()
		}
	}()
	return nil
}

// Send passes message to the tray app. It reports false if that isn't running.
func Send(name, message string) bool {
	n, err := windows.UTF16PtrFromString(name + "-" + message)
	if err != nil {
		return false
	}
	event, err := windows.OpenEvent(windows.EVENT_MODIFY_STATE, false, n)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(event)
	return windows.SetEvent(event) == nil
}
