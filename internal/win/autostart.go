package win

import (
	"errors"

	"golang.org/x/sys/windows/registry"

	"afterboot/internal/instance"
)

const (
	runKey      = `Software\Microsoft\Windows\CurrentVersion\Run`
	approvedKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`
	runValue    = "Afterboot"
)

// WindowsRestartsApps reports whether "Automatically save my restartable apps and
// restart them when I sign back in" is on in Windows Settings.
func WindowsRestartsApps() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows NT\CurrentVersion\Winlogon`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	on, _, err := k.GetIntegerValue("RestartApps")
	return err == nil && on == 1
}

func autoStartCommand() (string, error) {
	exe, err := instance.Sibling(instance.TrayExe) // the settings window calls this too
	return `"` + exe + `" --autostart`, err
}

// AutoStartEnabled reports whether this copy of Afterboot starts at sign-in.
func AutoStartEnabled() bool {
	want, err := autoStartCommand()
	if err != nil {
		return false
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	if got, _, err := k.GetStringValue(runValue); err != nil || got != want {
		return false
	}
	// Task Manager's "Disable" leaves the entry and records the choice here.
	a, err := registry.OpenKey(registry.CURRENT_USER, approvedKey, registry.QUERY_VALUE)
	if err != nil {
		return true
	}
	defer a.Close()
	flag, _, err := a.GetBinaryValue(runValue)
	return err != nil || len(flag) == 0 || flag[0]&1 == 0
}

func SetAutoStart(on bool) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if !on {
		if err := k.DeleteValue(runValue); !errors.Is(err, registry.ErrNotExist) {
			return err
		}
		return nil
	}
	cmd, err := autoStartCommand()
	if err != nil {
		return err
	}
	if a, err := registry.OpenKey(registry.CURRENT_USER, approvedKey, registry.SET_VALUE); err == nil {
		a.DeleteValue(runValue) // the user is turning it back on
		a.Close()
	}
	return k.SetStringValue(runValue, cmd)
}
