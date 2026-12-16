package core

import "strings"

func set(names ...string) map[string]bool {
	m := map[string]bool{}
	for _, n := range names {
		m[n] = true
	}
	return m
}

var (
	excluded = set(
		"afterboot.exe", "taskmgr.exe", "msiexec.exe", "consent.exe",
		"credentialuibroker.exe", "logonui.exe", "lockapp.exe", "werfault.exe",
		"rundll32.exe", "dllhost.exe", "textinputhost.exe", "searchhost.exe",
		"shellexperiencehost.exe", "startmenuexperiencehost.exe",
	)
	selfRestoring = set(
		"chrome.exe", "msedge.exe", "firefox.exe", "brave.exe", "opera.exe",
		"vivaldi.exe", "code.exe",
	)
	shells = set("cmd.exe", "powershell.exe", "pwsh.exe")
)

// Excluded reports whether a window should never be recorded.
func Excluded(w Window) bool {
	name := ExeName(w.Exe)
	if excluded[name] {
		return true
	}
	stem := strings.TrimSuffix(name, ".exe")
	for _, word := range []string{"setup", "install", "installer", "uninstall", "uninstaller"} {
		if strings.HasPrefix(stem, word) || strings.HasSuffix(stem, word) {
			return true
		}
	}
	return strings.HasPrefix(stem, "unins0")
}

// IsShell reports whether a program is a command prompt such as cmd or PowerShell.
func IsShell(exe string) bool { return shells[ExeName(exe)] }
