package core

import (
	"maps"
	"slices"
	"strings"
)

func set(names ...string) map[string]bool {
	m := map[string]bool{}
	for _, n := range names {
		m[n] = true
	}
	return m
}

var (
	excluded = set(
		"afterboot.exe", "afterboot-ui.exe", "taskmgr.exe", "msiexec.exe", "consent.exe",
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

// AlwaysExcluded lists the programs that are never recorded, for display.
func AlwaysExcluded() []string { return slices.Sorted(maps.Keys(excluded)) }

// Rule is what the user chose for an app. Without one, Afterboot decides.
type Rule string

const (
	RuleLaunch     Rule = "launch"     // always launch, with its original arguments
	RuleReposition Rule = "reposition" // never launch, but move it if it opens by itself
	RuleNever      Rule = "never"      // leave it alone
)

// Rules maps an app, as named by RuleKey, to the user's choice.
type Rules map[string]Rule

// RuleKey names a window's app in the settings: "chrome.exe", "microsoft.paint",
// or "explorer.exe" for folders.
func RuleKey(w Window) string {
	if w.Kind == KindPackaged {
		name, _, _ := strings.Cut(w.AppID, "_")
		return strings.ToLower(name)
	}
	return ExeName(w.Exe)
}

func (r Rules) For(w Window) Rule { return r[RuleKey(w)] }

// RestoresItself reports whether the app brings back its own windows.
func RestoresItself(w Window) bool { return selfRestoring[ExeName(w.Exe)] }

// browserProfileArgs keeps the arguments that choose a browser profile and drops
// the rest, which may include links that were opened long ago.
func browserProfileArgs(args string) string {
	var keep []string
	for _, a := range splitArgs(args) {
		bare := strings.Trim(a, `"`)
		if strings.HasPrefix(bare, "--profile-directory=") || strings.HasPrefix(bare, "--user-data-dir=") {
			keep = append(keep, a)
		}
	}
	return strings.Join(keep, " ")
}

// splitArgs splits at spaces outside quotes and keeps the quotes.
func splitArgs(args string) []string {
	quoted := false
	return strings.FieldsFunc(args, func(r rune) bool {
		if r == '"' {
			quoted = !quoted
		}
		return r == ' ' && !quoted
	})
}

// IsShell reports whether a program is a command prompt such as cmd or PowerShell.
func IsShell(exe string) bool { return shells[ExeName(exe)] }
